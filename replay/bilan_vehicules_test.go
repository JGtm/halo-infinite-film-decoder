package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Axe des tests de ce fichier : 20 000 frames de 0,1 s ; le Ghost (7,5 tirs/s) tire 0,75 coup par frame.
const (
	framesDesVehicules = 20_000
	pasDesVehicules    = 100_000
	tagGhost           = 0x00015435
	tagTourelleWarthog = 0x0c6fd911
)

func instantDesVehicules(t int) uint64 { return origineDesActions + uint64(t)*pasDesVehicules + 5 }

// rafaleDeTest est une rafale de l'arme de vehicule `tag` du joueur A (piste 512), des frames t0 a t1, a la cadence `cadence`.
func rafaleDeTest(tag uint32, t0, t1 int, cadence float64) FireBurst {
	v := uint32(700)
	return FireBurst{T0: t0, T1: t1, Slot: 512, Weapon: VehicleWeaponKey(tag), Vehicle: &v, Rate: cadence}
}

// tirsDuGhost : le joueur A tire au MA40 (tirs ecrits) et au Ghost (aucun tir ecrit). Le Ghost tire 300 coups (400 frames) entre le 1er et
// le 2e tir ecrit, le compteur de l'API est ecrit ensuite (302), puis 300 coups entre le 2e et le 3e tir ecrit, enfin 30 coups (40 frames)
// apres le dernier tir ecrit, et une rafale apres la fin du match. Chaque trou perd un tour de 256 : la numerotation saute de 45.
func tirsDuGhost(tag uint32) ([]grammar.FireEvent, []FireBurst) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDesVehicules(10), armeMA40),
		tirDeTest(0, 46, instantDesVehicules(800), armeMA40),  // 1 + 300 coups + 1 = 302 : numero 46 (302 - 256)
		tirDeTest(0, 91, instantDesVehicules(1500), armeMA40), // 302 + 300 + 1 = 603 : numero 91 (603 - 512)
	}
	rafales := []FireBurst{
		rafaleDeTest(tag, 20, 419, 7.5), rafaleDeTest(tag, 1000, 1399, 7.5), rafaleDeTest(tag, 1600, 1639, 7.5),
		rafaleDeTest(tag, 19_950, 19_999, 7.5), // apres la fin du match (frame 19 924)
	}
	return fire, rafales
}

// TestLesToursDuGhostSeLisentSurLeCompteurPuisALaCadence : sur le Ghost, le tour perdu avant la derniere ecriture du compteur de tirs se lit
// sur le compteur (302 ecrits pour une numerotation de 46 : un tour, exact) ; le tour perdu apres se retrouve a la cadence (300 coups pour un
// saut de 44 : un tour, approximatif) ; la queue apres le dernier tir ecrit compte cadence x duree (30, approximatif), jusqu'a la fin du match
// seulement. Les tirs vont a la ligne du Ghost ; le MA40 garde les sauts de la numerotation. Sans compteur, les deux tours sont estimes. Une
// tourelle du Warthog, hors de la regle, ne change rien.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire le compteur sans le comparer a la numerotation ; estimer le premier tour quand le compteur
// l'a lu ; oublier la queue ou la compter apres la fin du match ; ranger ces tirs sous le MA40 ; marquer le tour lu approximatif ;
// appliquer la regle a la tourelle du Warthog.
func TestLesToursDuGhostSeLisentSurLeCompteurPuisALaCadence(t *testing.T) {
	ghost := uint64(tagGhost) << 32
	fire, rafales := tirsDuGhost(tagGhost)
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(900), Shots: 302}}}
	armes, _ := lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, ghost); n != 256+256+30 || ap != 256+30 {
		t.Errorf("Ghost avec compteur : %d tirs (%d approximatifs), attendu 542 (286)", n, ap)
	}
	if n, ap := tirsDeLArme(armes, xuidA, armeMA40); n != 1+45+45 || ap != 0 {
		t.Errorf("MA40 : %d tirs (%d approximatifs), attendu 91 (0) : la numerotation reste a l'arme qui la revele", n, ap)
	}
	armes, _ = lesTirsDeTest(fire, HitInput{Bursts: rafales}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, ghost); n != 542 || ap != 542 {
		t.Errorf("Ghost sans compteur : %d tirs (%d approximatifs), attendu 542 (542)", n, ap)
	}
	fire, rafales = tirsDuGhost(tagTourelleWarthog)
	armes, _ = lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, _ := tirsDeLArme(armes, xuidA, uint64(tagTourelleWarthog)<<32); n != 0 {
		t.Errorf("tourelle du Warthog : %d tirs, attendu 0 (hors de la regle)", n)
	}
}

// TestUnCompteurEcritAvantLaRafaleNeLitAucunTour : une ecriture du compteur faite avant qu'aucun trou a rafale ne se ferme ne lit aucun tour ;
// les trous qui suivent se comptent a la cadence. Un ecart d'arrondi negatif ne retire rien.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : appliquer les tours lus sans trou a rafale avant l'ecriture ; retirer un tour.
func TestUnCompteurEcritAvantLaRafaleNeLitAucunTour(t *testing.T) {
	ghost := uint64(tagGhost) << 32
	fire, rafales := tirsDuGhost(tagGhost)
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(15), Shots: 900}}}
	armes, _ := lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, ghost); n != 542 || ap != 542 {
		t.Errorf("Ghost : %d tirs (%d approximatifs), attendu 542 (542) : le compteur precede toute rafale", n, ap)
	}
	compteur = map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(900), Shots: 20}}}
	armes, _ = lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, ghost); n != 256+30 || ap != 256+30 {
		t.Errorf("Ghost, compteur sous la numerotation : %d tirs (%d approximatifs), attendu 286 (286)", n, ap)
	}
}
