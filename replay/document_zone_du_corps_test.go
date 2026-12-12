package replay

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/killsource"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// avecZone pose la zone du corps et, quand `os` est donne, l'index d'os d'un message de test.
func avecZone(d grammar.DegatLu, zone uint8, os *uint16) grammar.DegatLu {
	d.Zone = zone
	if os != nil {
		d.Os, d.AOs = *os, true
	}
	return d
}

func unOs(v uint16) *uint16 { return &v }

// TestLaZoneEtLOsSePublientSurLaLigneEtSurLaTouche : la zone du corps du message sort sous son nom sur sa ligne `damage[]` et sur sa
// touche `hits[]`, l'os sous son nom de la table ; une zone a 0 ou hors de la table ne sort pas, un os hors de la table ou sans porte
// ouverte non plus. La ligne garde l'os d'un message sans zone ; la touche, qui se nomme par sa zone, ne porte l'os que d'un message dont
// la zone est nommee.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne poser la zone que sur l'un des deux ; confondre deux zones (bras gauche et droit, jambes) ;
// publier une zone a 0 ; publier un os sans nom ; lire l'os quand sa porte est fermee.
func TestLaZoneEtLOsSePublientSurLaLigneEtSurLaTouche(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	roster := rosterDesActions()
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	cas := []struct {
		nom        string
		zone       uint8
		os         *uint16
		zoneAttend string
		osAttend   string
		osLigne    string // l'os de la ligne `damage[]`, qui ne depend pas de la zone
	}{
		{"tete et casque", 3, unOs(61), "head", "b_helmet", "b_helmet"},
		{"torse sans os", 2, nil, "chest", "", ""},
		{"bassin", 1, unOs(3), "pelvis", "b_pelvis", "b_pelvis"},
		{"bras gauche", 5, nil, "leftArm", "", ""},
		{"bras droit", 9, nil, "rightArm", "", ""},
		{"jambe gauche", 7, nil, "leftLeg", "", ""},
		{"jambe droite", 11, nil, "rightLeg", "", ""},
		{"zone 0 : aucune zone, l'os reste sur la ligne seulement", 0, unOs(61), "", "", "b_helmet"},
		{"zone hors de la table", 4, unOs(61), "", "", "b_helmet"},
		{"os hors de la table", 3, unOs(900), "head", "", ""},
	}
	for _, c := range cas {
		msg := avecZone(degatDeTest(instantDeLaFrame(3), effetArme, 0, 5), c.zone, c.os)
		hits, lignes, _, _, _ := buildHits(HitInput{Read: true, Messages: []grammar.DegatLu{msg}, Points: []PointsDeDegat{{Bouclier: 100}},
			Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}}, nil, roster, pistes, axe)
		if len(hits) != 1 || len(lignes) != 1 {
			t.Fatalf("%s : %d touche(s) et %d ligne(s), attendu 1 et 1", c.nom, len(hits), len(lignes))
		}
		if hits[0].Zone != c.zoneAttend || hits[0].Bone != c.osAttend {
			t.Errorf("%s : touche zone %q os %q, attendu %q et %q", c.nom, hits[0].Zone, hits[0].Bone, c.zoneAttend, c.osAttend)
		}
		if lignes[0].Zone != c.zoneAttend || lignes[0].Bone != c.osLigne {
			t.Errorf("%s : ligne zone %q os %q, attendu %q et %q", c.nom, lignes[0].Zone, lignes[0].Bone, c.zoneAttend, c.osLigne)
		}
	}
}

// TestLaTouchePrendLaPremiereZoneNonNulleDeSonGroupe : plusieurs messages du meme auteur sur la meme victime au meme instant forment UNE
// touche. Sa zone est celle du premier message dont la zone est nommee, dans l'ordre du film, et son os celui de ce message ; les lignes
// `damage[]` gardent chacune la leur.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : la zone du premier message seul ; la derniere au lieu de la premiere ; l'os d'un autre message
// que celui de la zone.
func TestLaTouchePrendLaPremiereZoneNonNulleDeSonGroupe(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	roster := rosterDesActions()
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	type zo struct {
		zone uint8
		os   *uint16
	}
	cas := []struct {
		nom        string
		messages   []zo
		zone, bone string
	}{
		{"sans puis tete", []zo{{0, unOs(19)}, {3, unOs(61)}}, "head", "b_helmet"},
		{"tete puis sans", []zo{{3, unOs(61)}, {0, unOs(19)}}, "head", "b_helmet"},
		{"deux zones, la premiere gagne", []zo{{2, unOs(26)}, {3, unOs(61)}}, "chest", "b_torso"},
		{"la premiere zone sans os", []zo{{2, nil}, {3, unOs(61)}}, "chest", ""},
		{"aucune zone", []zo{{0, nil}, {0, unOs(19)}}, "", ""},
	}
	for _, c := range cas {
		var messages []grammar.DegatLu
		var points []PointsDeDegat
		for _, m := range c.messages {
			messages = append(messages, avecZone(degatDeTest(instantDeLaFrame(3), effetArme, 0, 5), m.zone, m.os))
			points = append(points, PointsDeDegat{Bouclier: 100})
		}
		hits, lignes, _, _, _ := buildHits(HitInput{Read: true, Messages: messages, Points: points, Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}},
			nil, roster, pistes, axe)
		if len(hits) != 1 || len(lignes) != len(messages) {
			t.Fatalf("%s : %d touche(s) et %d ligne(s), attendu 1 et %d", c.nom, len(hits), len(lignes), len(messages))
		}
		if hits[0].Zone != c.zone || hits[0].Bone != c.bone {
			t.Errorf("%s : touche zone %q os %q, attendu %q et %q", c.nom, hits[0].Zone, hits[0].Bone, c.zone, c.bone)
		}
	}
}

// TestLesZonesDUneArmeSommentSesTouches : `shotStats[].weapons[].zones` et `zoneUnknown` partagent `hits` : chaque touche comptee ajoute
// son poids a la zone de son message, ou a `zoneUnknown` sans zone ; la somme vaut `hits`.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter une touche sans zone nulle part ; la compter deux fois ; ranger une touche dans la zone
// d'un autre message ; publier `zones` vide.
func TestLesZonesDUneArmeSommentSesTouches(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	roster := rosterDesActions()
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	var messages []grammar.DegatLu
	var points []PointsDeDegat
	for i, zone := range []uint8{3, 3, 2, 0, 11, 4} { // la zone 4 n'est dans aucune table : sans zone
		messages = append(messages, avecZone(degatDeTest(instantDeLaFrame(3+i), effetArme, 0, 5), zone, nil))
		points = append(points, PointsDeDegat{Bouclier: 100})
	}
	_, _, stats, _, _ := buildHits(HitInput{Read: true, Messages: messages, Points: points, Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}},
		nil, roster, pistes, axe)
	var joueur *ShotStat
	for i := range stats {
		if stats[i].XUID == xuidA {
			joueur = &stats[i]
		}
	}
	if joueur == nil || len(joueur.Weapons) == 0 {
		t.Fatalf("bilan de l'auteur absent : %+v", stats)
	}
	var hits, somme, sansZone float64
	zones := map[string]float64{}
	for _, w := range joueur.Weapons {
		hits += w.Hits
		sansZone += w.ZoneUnknown
		somme += w.ZoneUnknown
		for z, v := range w.Zones {
			zones[z] += v
			somme += v
		}
	}
	if hits != 6 || math.Abs(somme-hits) > 1e-9 {
		t.Errorf("touches %v, somme des zones et de zoneUnknown %v : attendu 6 et 6", hits, somme)
	}
	if zones["head"] != 2 || zones["chest"] != 1 || zones["rightLeg"] != 1 || len(zones) != 3 || sansZone != 2 {
		t.Errorf("zones %v, sans zone %v : attendu head 2, chest 1, rightLeg 1 et 2 sans zone", zones, sansZone)
	}
}

// TestUnMessageDeMultiplicateurDeTeteSeMesure : un coup de la categorie `HeadshotMultiplier` sur un effet a montant fixe se mesure sur la
// vie lue autour de lui au lieu de se calculer sur le montant du corps de la table : sur un bouclier qui tient, le multiplicateur de tete
// retire plus que ce que la table dit. Le meme coup sans categorie se calcule.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ignorer la categorie ; mesurer tout coup d'une autre categorie.
func TestUnMessageDeMultiplicateurDeTeteSeMesure(t *testing.T) {
	vie := vitalesDeTest(1, 1, 1, 80.0/140) // le bouclier perd 60 points
	calcule := coupDeTest(effetDe12, 15)
	tete := calcule
	tete.Categorie = uint8(killsource.CategoryHeadshotMultiplier)
	autre := calcule
	autre.Categorie = uint8(killsource.CategoryHeadshot)
	got := calculerLesPointsDeDegats([]grammar.DegatLu{calcule, tete, autre}, vie)
	if got[0].Mesure || got[2].Mesure {
		t.Errorf("un coup sans categorie ou d'une autre categorie se mesure : %+v", got)
	}
	if !got[1].Mesure {
		t.Errorf("le multiplicateur de tete se calcule au lieu de se mesurer : %+v", got[1])
	}
}

// TestLaTouchePrendLaZoneDuMessageDeSaCategorie : quand le message qui donne sa categorie a une zone nommee, la touche prend la zone et l'os de CE
// message, meme si un message plus ancien du groupe a une autre zone ; sans zone nommee sur ce message, la touche garde la premiere zone nommee
// du groupe.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : la premiere zone nommee seule (regle d'avant : torse au lieu de tete) ; la zone du dernier message ; l'os
// du premier message avec la zone du message de la categorie.
func TestLaTouchePrendLaZoneDuMessageDeSaCategorie(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	roster := rosterDesActions()
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	type msg struct {
		zone      uint8
		os        *uint16
		categorie uint8
	}
	tete := uint8(killsource.CategoryHeadshot)
	cas := []struct {
		nom        string
		messages   []msg
		zone, bone string
	}{
		{"la zone du message de la categorie l'emporte", []msg{{2, unOs(26), 0}, {3, unOs(61), tete}}, "head", "b_helmet"},
		{"la zone d'un message apres la categorie ne la remplace pas", []msg{{3, unOs(61), tete}, {2, unOs(26), 0}}, "head", "b_helmet"},
		{"categorie sans zone nommee : la premiere zone nommee", []msg{{2, unOs(26), 0}, {0, nil, tete}, {3, unOs(61), 0}}, "chest", "b_torso"},
		{"pas de categorie : la premiere zone nommee", []msg{{2, unOs(26), 0}, {3, unOs(61), 0}}, "chest", "b_torso"},
	}
	for _, c := range cas {
		var messages []grammar.DegatLu
		var points []PointsDeDegat
		for _, m := range c.messages {
			d := avecZone(degatDeTest(instantDeLaFrame(3), effetArme, 0, 5), m.zone, m.os)
			d.Categorie = m.categorie
			messages = append(messages, d)
			points = append(points, PointsDeDegat{Bouclier: 100})
		}
		hits, _, _, _, _ := buildHits(HitInput{Read: true, Messages: messages, Points: points, Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}},
			nil, roster, pistes, axe)
		if len(hits) != 1 || hits[0].Zone != c.zone || hits[0].Bone != c.bone {
			t.Errorf("%s : touches %+v, attendu zone %q os %q", c.nom, hits, c.zone, c.bone)
		}
	}
}

// TestUnBotGardeLaZoneQueLeFilmEcrit : le film ecrit des zones sur les corps de Spartan des bots ; un bot cible (sa piste n'a pas de xuid) ou un bot
// tireur garde la zone de ses touches, publiee sur la touche et rangee dans `zones` de son bilan, jamais dans `zoneUnknown`.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : forcer `zoneUnknown` pour un bot ; ne pas poser la zone sur la touche d'un bot cible.
func TestUnBotGardeLaZoneQueLeFilmEcrit(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	entree := func(zone uint8, tireur int8, piste Track, roster []RosterEntry) ([]Hit, []ShotStat) {
		d := avecZone(degatDeTest(instantDeLaFrame(3), effetArme, tireur, 5), zone, nil)
		hits, _, stats, _, _ := buildHits(HitInput{Read: true, Messages: []grammar.DegatLu{d}, Points: []PointsDeDegat{{Bouclier: 100}},
			Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}}, nil, roster, []Track{piste}, axe)
		return hits, stats
	}
	// Un bot cible : la piste de l'unite 5 n'a pas de xuid.
	hits, stats := entree(3, 0, pisteDeLaTouche(5, "", 0, finDesActions-1), rosterDesActions())
	if len(hits) != 1 || hits[0].Victim != "" || hits[0].VictimSlot == 0 || hits[0].Zone != "head" {
		t.Errorf("bot cible : touches %+v, attendu une touche sur le bot avec la zone head", hits)
	}
	for _, s := range stats {
		for _, w := range s.Weapons {
			if w.ZoneUnknown != 0 || w.Zones["head"] != 1 {
				t.Errorf("bot cible : bilan %+v, attendu head 1 et aucune zone inconnue", w)
			}
		}
	}
	// Un bot tireur : l'index 3 du roster est un bot.
	roster := append(rosterDesActions(), RosterEntry{FilmIndex: 3, Bot: true, Bid: "bid(7.0)", Presence: presenceDesActions(0, finDesActions-1)})
	hits, stats = entree(2, 3, pisteDeLaTouche(5, xuidB, 0, finDesActions-1), roster)
	var trouve bool
	for _, s := range stats {
		if !s.Bot {
			continue
		}
		for _, w := range s.Weapons {
			trouve = true
			if w.ZoneUnknown != 0 || w.Zones["chest"] != 1 {
				t.Errorf("bot tireur : bilan %+v, attendu chest 1 et aucune zone inconnue", w)
			}
		}
	}
	if !trouve {
		t.Errorf("bot tireur : aucune fiche de bot avec une arme ; touches %+v, bilan %+v", hits, stats)
	}
}
