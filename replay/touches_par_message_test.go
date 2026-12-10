package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Effets et armes de la regle par message (precisionrules/data/regles.tsv, damageeffects/data/effects.tsv, filmshell/catalogue.go).
const (
	effetDisrupteurImpact = 0x5f4f28f1
	effetDisrupteurVar    = 0x7fe3cedc
	effetDisrupteurDeto   = 0xeea85c26
	effetSurcombinaison   = 0xd1e01803 // partage entre le Disrupteur et le Fusil electrique
	effetArcElectrique    = 0xffebe84e // partage entre le Disrupteur et le Fusil electrique
	effetFusilElectrique  = 0x7ff0849c
	effetRavageurImpact   = 0x62ea636f
	effetRavageurDeto     = 0x3584ae71

	armeDisrupteur       = 0x84bd29ed42c9679f // catalogue : « Disruptor »
	armeFusilElectrique  = 0x9387a8b942c9679f // catalogue : « Shock Rifle »
	armeFusilClasse      = 0x1a22fee642c9679f // catalogue : « Shock Rifle (Ranked) », variante du Fusil electrique
	armeRavageur         = 0xc30d87c742c9679f // catalogue : « Ravager »
	effetSansEntreeTable = 0x0000563f         // arme de vehicule : aucune entree de groupe, aucun nom d'arme
)

// touchesDuTireur compte les touches du joueur A (index 0) sur le film de touchesPour, avec les tirs `fire` ; l'unite 5 est un joueur, la 6 un
// bot, la 40 et la 41 des vehicules, toute autre un objet.
func touchesDuTireur(t *testing.T, fire []grammar.FireEvent, degats []grammar.DegatLu, fiesta bool) (hits, approx float64) {
	t.Helper()
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	pistes := []Track{pisteDeLaTouche(5, xuidD, 0, finDesActions-1), pisteDeLaTouche(6, "", 0, finDesActions-1), pisteDeLaTouche(8, xuidA, 0, finDesActions-1)}
	in := HitInput{Read: true, Messages: degats, Stats: grammar.StatsDegats{Trames: 1000, Terminees: 1000}, RandomStarts: fiesta,
		Vehicles: []VehicleTrack{{Slot: 40 + 512, Gen: 0, T0: 0, T1Max: finDesActions}, {Slot: 41 + 512, Gen: 0, T0: 0, T1Max: finDesActions}}}
	_, _, stats, _, _ := buildHits(in, fire, rosterDesActions(), pistes, axe)
	for _, s := range stats {
		if s.XUID == xuidA {
			return touches(s)
		}
	}
	return 0, 0
}

// TestRegleParMessageSurUnBipede : pour le Disrupteur, le Fusil electrique et le Ravageur (l'arme creditee a la touche, quel que soit l'effet),
// chaque message de degat sur un bipede est une touche : aucune deduplication, pas meme pour deux messages identiques d'un meme instant ni
// pour une zone ; coefficient 1 dans tous les modes, jamais approximatif ; le degat continu ne compte jamais.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : dedupliquer par instant, par effet ou par victime ; reprendre le coefficient 1,25 du Fusil
// electrique ou 1,4 et 0,7 du Disrupteur ; marquer la touche approximative ; compter le degat continu ; ne pas couvrir la variante classee
// du Fusil electrique ; appliquer la regle a une autre arme.
func TestRegleParMessageSurUnBipede(t *testing.T) {
	f := instantDeLaFrame
	d := func(ts uint64, tag uint32, victime uint16) grammar.DegatLu { return degatDeTest(ts, tag, 0, victime) }
	tir := func(arme uint64) []grammar.FireEvent { return []grammar.FireEvent{tirDeTest(0, 1, f(9), arme)} }
	cas := []struct {
		nom    string
		fire   []grammar.FireEvent
		degats []grammar.DegatLu
		want   float64
	}{
		{"deux messages identiques au meme instant (Fusil electrique)", tir(armeFusilElectrique),
			[]grammar.DegatLu{d(f(10), effetFusilElectrique, 5), d(f(10), effetFusilElectrique, 5)}, 2},
		{"deux messages identiques au meme instant (Disrupteur)", tir(armeDisrupteur),
			[]grammar.DegatLu{d(f(10), effetDisrupteurImpact, 5), d(f(10), effetDisrupteurImpact, 5)}, 2},
		{"impact et detonation au meme instant", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDisrupteurVar, 5), d(f(10), effetDisrupteurDeto, 5)}, 2},
		{"une zone ecrite deux fois", tir(armeRavageur), []grammar.DegatLu{d(f(10), effetRavageurDeto, 5), d(f(10), effetRavageurDeto, 5)}, 2},
		{"surcombinaison creditee au Fusil electrique", tir(armeFusilElectrique), []grammar.DegatLu{d(f(10), effetSurcombinaison, 5)}, 1},
		{"surcombinaison et arc creditees au Disrupteur", tir(armeDisrupteur),
			[]grammar.DegatLu{d(f(10), effetSurcombinaison, 5), d(f(10), effetArcElectrique, 5)}, 2},
		{"surcombinaison creditee a la variante classee du Fusil electrique", tir(armeFusilClasse), []grammar.DegatLu{d(f(10), effetSurcombinaison, 5)}, 1},
		{"un effet d'arme inconnu credite au Ravageur", tir(armeRavageur), []grammar.DegatLu{d(f(10), effetSansEntreeTable, 5)}, 1},
		{"deux victimes, un bot", tir(armeRavageur), []grammar.DegatLu{d(f(10), effetRavageurImpact, 5), d(f(10), effetRavageurImpact, 6)}, 2},
		{"le degat continu ne compte pas", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDOT, 5), d(f(11), effetDOT, 5)}, 0},
		{"un degat sur soi", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDisrupteurImpact, 8)}, 0},
	}
	for _, fiesta := range []bool{false, true} {
		for _, c := range cas {
			if h, ap := touchesDuTireur(t, c.fire, c.degats, fiesta); !egal(h, c.want) || ap != 0 {
				t.Errorf("Fiesta %v, %s : %v touche(s) dont %v approximative(s), attendu %v et 0", fiesta, c.nom, h, ap, c.want)
			}
		}
	}
}

// TestRegleParMessageSelonLArmeCreditee : la regle suit l'arme creditee, pas l'effet : la surcombinaison creditee a une autre arme reste un coup
// direct ordinaire ; une autre arme garde sa regle (MA40 : une touche par message, dedupliquee comme avant sur ses effets de zone).
func TestRegleParMessageSelonLArmeCreditee(t *testing.T) {
	f := instantDeLaFrame
	d := func(ts uint64, tag uint32, victime uint16) grammar.DegatLu { return degatDeTest(ts, tag, 0, victime) }
	tir := []grammar.FireEvent{tirDeTest(0, 1, f(9), armeMA40)}
	if h, ap := touchesDuTireur(t, tir, []grammar.DegatLu{d(f(10), effetMA40, 5), d(f(10), effetMA40, 5), d(f(10), effetMA40, 40)}, false); !egal(h, 2.9) || !egal(ap, 0.9) {
		t.Errorf("MA40 : %v touche(s) dont %v approximative(s), attendu 2,9 (deux sur un joueur, 0,9 sur un vehicule) et 0,9", h, ap)
	}
	// zone du Cremateur ecrite deux fois : une seule touche, comme avant (la regle par message ne couvre pas cette arme)
	if h, _ := touchesDuTireur(t, nil, []grammar.DegatLu{d(f(10), effetZoneCrem, 5), d(f(10), effetZoneCrem, 5)}, false); !egal(h, 1) {
		t.Errorf("zone du Cremateur : %v, attendu 1", h)
	}
}

// TestRegleParMessageSurVehiculeEtObjet : sur un vehicule, une touche par (auteur, horodatage exact, unite touchee), zones comprises,
// coefficient 1, jamais approximative ; sur un autre objet, aucune ; le degat continu ne compte pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter chaque message sur un vehicule ; cle sur la frame ; ignorer la zone ; compter un objet ;
// confondre deux vehicules.
func TestRegleParMessageSurVehiculeEtObjet(t *testing.T) {
	f := instantDeLaFrame
	d := func(ts uint64, tag uint32, victime uint16) grammar.DegatLu { return degatDeTest(ts, tag, 0, victime) }
	tir := func(arme uint64) []grammar.FireEvent { return []grammar.FireEvent{tirDeTest(0, 1, f(9), arme)} }
	cas := []struct {
		nom    string
		fire   []grammar.FireEvent
		degats []grammar.DegatLu
		want   float64
	}{
		{"deux messages au meme horodatage", tir(armeFusilElectrique), []grammar.DegatLu{d(f(10), effetFusilElectrique, 40), d(f(10), effetFusilElectrique, 40)}, 1},
		{"impact et detonation au meme horodatage", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDisrupteurVar, 40), d(f(10), effetDisrupteurDeto, 40)}, 1},
		{"deux horodatages d'une meme frame", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDisrupteurVar, 40), d(f(10)+1, effetDisrupteurVar, 40)}, 2},
		{"deux horodatages de deux frames", tir(armeRavageur), []grammar.DegatLu{d(f(10), effetRavageurImpact, 40), d(f(12), effetRavageurDeto, 40)}, 2},
		{"deux vehicules", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDisrupteurVar, 40), d(f(10), effetDisrupteurVar, 41)}, 2},
		{"la detonation seule", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDisrupteurDeto, 40)}, 1},
		{"le degat continu", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDOT, 40)}, 0},
		{"un objet", tir(armeDisrupteur), []grammar.DegatLu{d(f(10), effetDisrupteurImpact, 90), d(f(10), effetDisrupteurDeto, 90)}, 0},
		{"un objet (Ravageur)", tir(armeRavageur), []grammar.DegatLu{d(f(10), effetRavageurImpact, 90)}, 0},
	}
	for _, fiesta := range []bool{false, true} {
		for _, c := range cas {
			if h, ap := touchesDuTireur(t, c.fire, c.degats, fiesta); !egal(h, c.want) || ap != 0 {
				t.Errorf("Fiesta %v, %s : %v touche(s) dont %v approximative(s), attendu %v et 0", fiesta, c.nom, h, ap, c.want)
			}
		}
	}
}
