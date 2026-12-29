package grammar

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
)

// degats_de_joueur_test.go — le message `damage_aftermath` (genre 0) de la vue A se range avec son effet, l'index
// de joueur de son auteur et son échelle ; le canal les rend avec l'horodatage de leur trame.

// ecrireDegatDeJoueur écrit un `damage_aftermath` : en-tête à gardes de référence fermées, effet (R(1) puis R(32)),
// index de joueur (R(1) à zéro puis R(5), ou R(1) à un), direction R(19), le reste de la charge à zéro.
func (w *bitWriter) ecrireDegatDeJoueur(tag *uint64, joueur *uint64, echelle uint64) {
	w.ecrireDegatAvecModificateur(tag, joueur, echelle, 0)
}

// ecrireDegatAvecModificateur est [ecrireDegatDeJoueur] avec le modificateur de rapport de degat (les quatre bits de
// `FUN_1406d310c(10)`) a la valeur `modificateur`.
func (w *bitWriter) ecrireDegatAvecModificateur(tag *uint64, joueur *uint64, echelle, modificateur uint64) {
	w.ecrireDegatComplet(tag, joueur, echelle, modificateur, 0, nil)
}

// ecrireDegatComplet est [ecrireDegatAvecModificateur] avec la zone du corps (le R(4) de `FUN_1407f1f24`) et l'index d'os
// (la porte a zero de `FUN_1407f1e4c` puis R(10), ou la porte a un quand `os` est nil).
func (w *bitWriter) ecrireDegatComplet(tag *uint64, joueur *uint64, echelle, modificateur, zone uint64, os *uint64) {
	w.ecrireDegatAvecMontants(tag, joueur, echelle, modificateur, zone, os, montantsEcrits{})
}

// montantsEcrits sont les deux montants du message et leur signe commun, tels que l ecrivain les pose.
type montantsEcrits struct {
	sante, bouclier uint64
	signe           uint64
}

// ecrireDegatAvecMontants est [ecrireDegatComplet] avec les deux montants (`FUN_1424cd17c`, `FUN_1424cd150`) et le bit de signe.
func (w *bitWriter) ecrireDegatAvecMontants(tag *uint64, joueur *uint64, echelle, modificateur, zone uint64, os *uint64,
	montants montantsEcrits) {
	w.ecrireEnTeteDeMessage(GenreDegatsApres)
	if tag == nil {
		w.bit(0)
	} else {
		w.bit(1)
		w.bits(*tag, 32)
	}
	if joueur == nil {
		w.bit(1) // FUN_1407f2058 : porte à un, aucun index
	} else {
		w.bit(0)
		w.bits(*joueur, 5)
	}
	w.bits(0, largeurDirection)
	w.bit(0) // [+0x20]
	w.bits(echelle, 5)
	w.bits(0, 5+6)
	w.bit(0)       // consumeGateR(5)
	w.bits(0, 15)  // les quinze drapeaux
	w.bits(0, 1+3) // R(1), R(3)
	w.bits(montants.sante, 5)
	w.bits(montants.bouclier, 5)
	w.bit(montants.signe)
	w.bits(zone, 4)
	if os == nil {
		w.bit(1) // consumeGate0R(10) : porte à un, rien
	} else {
		w.bit(0)
		w.bits(*os, 10)
	}
	w.bits(0, 4)            // [+0x58]
	w.bit(0)                // consumeGateR(32)
	w.bits(modificateur, 4) // bitLen(10)
	w.bit(0)                // la dernière garde
}

func valeur(v uint64) *uint64 { return &v }

// TestToutDegatDeJoueurSeRangeTelQuIlEstLu : l'effet, l'index de joueur ([lecture.RefAbsente] quand la porte est
// fermée), l'échelle et les drapeaux des gardes.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire l'index avec la polarité inverse de la porte ; ignorer la porte de
// l'effet ; lire l'échelle dans un autre champ ; consommer un bit de trop (le message suivant se décalerait).
func TestToutDegatDeJoueurSeRangeTelQuIlEstLu(t *testing.T) {
	cas := []struct {
		nom     string
		tag     *uint64
		joueur  *uint64
		echelle uint64
		attendu lecture.DegatDeJoueur
	}{
		{"effet, joueur et échelle pleine", valeur(0x0000563f), valeur(7), 15,
			lecture.DegatDeJoueur{Tag: 0x563f, Joueur: 7, Echelle: 15, Drapeaux: lecture.DegatTag}},
		{"sans effet, joueur 0", nil, valeur(0), 3,
			lecture.DegatDeJoueur{Joueur: 0, Echelle: 3}},
		{"effet sans joueur (une chute)", valeur(0xffffffff), nil, 0,
			lecture.DegatDeJoueur{Tag: 0xffffffff, Joueur: lecture.RefAbsente, Drapeaux: lecture.DegatTag}},
		{"joueur 31, échelle 31", valeur(1), valeur(31), 31,
			lecture.DegatDeJoueur{Tag: 1, Joueur: 31, Echelle: 31, Drapeaux: lecture.DegatTag}},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			var w bitWriter
			w.bit(1)
			w.ecrireDegatDeJoueur(c.tag, c.joueur, c.echelle)
			w.bit(0) // terminateur
			w.bits(0, 16)
			a := lireSous(w.buf, grammaireRecente())
			c.attendu.Debut = 1
			if !a.Porte || len(a.Degats) != 1 || a.Degats[0] != c.attendu {
				t.Fatalf("vue A %+v, dégât attendu %+v", a, c.attendu)
			}
			var p lecture.Paquet
			rangerLaVueA(&p, &a)
			if len(p.VueA.Degats) != 1 || p.VueA.Degats[0] != c.attendu {
				t.Errorf("dégât rangé %+v, attendu %+v", p.VueA.Degats, c.attendu)
			}
		})
	}
}

// TestLeModificateurDeRapportDeDegatSeGarde : les quatre bits de `FUN_1406d310c(10)` sont gardes quand ils tombent dans
// l'enum a dix valeurs (1 a 9 ; 0 est `None`, qui ne se publie pas) ; une valeur hors enum n'est pas gardee. Dans tous les
// cas la lecture consomme les memes bits : le terminateur qui suit se lit.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne pas garder le modificateur ; garder une valeur hors enum ; lire le modificateur
// sur un autre nombre de bits (le terminateur se decalerait).
func TestLeModificateurDeRapportDeDegatSeGarde(t *testing.T) {
	for _, c := range []struct {
		valeur  uint64
		attendu uint8
	}{{0, 0}, {1, 1}, {4, 4}, {9, 9}, {10, 0}, {15, 0}} {
		var w bitWriter
		w.bit(1)
		w.ecrireDegatAvecModificateur(valeur(7), valeur(3), 15, c.valeur)
		w.bit(0) // terminateur
		w.bits(0, 16)
		a := lireSous(w.buf, grammaireRecente())
		if !a.Porte || len(a.Degats) != 1 {
			t.Fatalf("modificateur %d : vue A %+v", c.valeur, a)
		}
		if got := modificateurDuDegat(a.Degats[0]); got != c.attendu {
			t.Errorf("modificateur ecrit %d : garde %d, attendu %d", c.valeur, got, c.attendu)
		}
		if a.Degats[0].Tag != 7 || a.Degats[0].Joueur != 3 || a.Degats[0].Echelle != 15 {
			t.Errorf("modificateur ecrit %d : les autres champs ont bouge : %+v", c.valeur, a.Degats[0])
		}
	}
}

// TestLeCanalDesDegatsLesRendAvecLHorodatageDeLaTrame : chaque message de la vue A d'une trame sort avec son
// horodatage et ses drapeaux ; les trames et les messages sont comptés.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : perdre l'horodatage ; perdre un drapeau de garde ; ne pas compter les
// trames sans message.
func TestLeCanalDesDegatsLesRendAvecLHorodatageDeLaTrame(t *testing.T) {
	k := nouveauCanalDesDegats()
	var vide lecture.Paquet
	vide.TS = 5
	vide.VueA.Etat = lecture.VueArretee
	k.Tete(&vide)
	var p lecture.Paquet
	p.TS = 1_000
	p.VueA.Etat = lecture.VueTerminee
	tete := lecture.DegatDeJoueur{Tag: 0x563f, Joueur: 4, Echelle: 15, Victime: 9, Responsable: 2, Drapeaux: lecture.DegatTag | lecture.DegatVictime | lecture.DegatResponsable}
	poserModificateurDuDegat(&tete, 1)
	p.VueA.Degats = []lecture.DegatDeJoueur{tete, {Joueur: lecture.RefAbsente}}
	k.Tete(&p)
	want := []DegatLu{
		{TS: 1_000, Tag: 0x563f, Victime: 9, Responsable: 2, Joueur: 4, Echelle: 15, Categorie: 1, ATag: true, AVictime: true, AResponsable: true},
		{TS: 1_000, Joueur: lecture.RefAbsente},
	}
	if len(k.lus) != len(want) || k.lus[0] != want[0] || k.lus[1] != want[1] {
		t.Errorf("dégâts rendus %+v, attendu %+v", k.lus, want)
	}
	if k.stats != (StatsDegats{Trames: 2, Terminees: 1, Arretees: 1, Messages: 2}) {
		t.Errorf("comptes %+v, attendu 2 trames (une terminee, une arretee) et 2 messages", k.stats)
	}
}

// TestLaZoneEtLOsDuDegatSeGardent : le R(4) de `FUN_1407f1f24` est la zone du corps touchee et le R(10) de la porte de
// `FUN_1407f1e4c` l'index d'os du modele ; la porte a un ne porte pas d'os. Dans tous les cas les bits consommes sont les
// memes : le terminateur qui suit se lit, et le canal rend zone et os.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne pas garder la zone ; lire l'os avec la polarite inverse de la porte ; lire la
// zone ou l'os sur une autre largeur (le terminateur se decalerait).
func TestLaZoneEtLOsDuDegatSeGardent(t *testing.T) {
	for _, c := range []struct {
		zone    uint64
		os      *uint64
		attendu lecture.DegatDeJoueur
	}{
		{0, nil, lecture.DegatDeJoueur{}},
		{3, valeur(61), lecture.DegatDeJoueur{Zone: 3, Os: 61, Drapeaux: lecture.DegatOs}},
		{15, valeur(1023), lecture.DegatDeJoueur{Zone: 15, Os: 1023, Drapeaux: lecture.DegatOs}},
		{11, nil, lecture.DegatDeJoueur{Zone: 11}},
		{0, valeur(0), lecture.DegatDeJoueur{Os: 0, Drapeaux: lecture.DegatOs}},
	} {
		var w bitWriter
		w.bit(1)
		w.ecrireDegatComplet(valeur(7), valeur(3), 15, 4, c.zone, c.os)
		w.bit(0) // terminateur
		w.bits(0, 16)
		a := lireSous(w.buf, grammaireRecente())
		if !a.Porte || len(a.Degats) != 1 {
			t.Fatalf("zone %d : vue A %+v", c.zone, a)
		}
		d := a.Degats[0]
		if d.Zone != c.attendu.Zone || d.Os != c.attendu.Os || d.Drapeaux&lecture.DegatOs != c.attendu.Drapeaux {
			t.Errorf("zone %d os %v : garde zone %d os %d drapeaux %#x", c.zone, c.os, d.Zone, d.Os, d.Drapeaux)
		}
		if modificateurDuDegat(d) != 4 || d.Tag != 7 || d.Joueur != 3 || d.Echelle != 15 {
			t.Errorf("zone %d : les autres champs ont bouge : %+v", c.zone, d)
		}
	}
}
