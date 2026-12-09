package replay

import (
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Axe des tests de ce fichier : 20 000 frames de 0,1 s ; le Ghost (7,5 tirs/s) tire 0,75 coup par frame.
const (
	framesDesVehicules = 20_000
	pasDesVehicules    = 100_000
	tagGhost           = 0x00015435
	tagBanshee         = 0x0000aa68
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
		tirDeTest(0, 0, instantDesVehicules(10), armeMA40),    // le premier tir du match porte le numero 0
		tirDeTest(0, 45, instantDesVehicules(800), armeMA40),  // 302e tir (1 + 300 coups + 1) : numero 301 - 256
		tirDeTest(0, 90, instantDesVehicules(1500), armeMA40), // 603e tir : numero 602 - 512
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
// seulement. Les tirs vont a la ligne du Ghost ; le MA40 garde les sauts de la numerotation. Sans compteur, les deux tours sont estimes.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire le compteur sans le comparer a la numerotation ; estimer le premier tour quand le compteur
// l'a lu ; oublier la queue ou la compter apres la fin du match ; ranger ces tirs sous le MA40 ; marquer le tour lu approximatif.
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

// TestLesToursLusSeComparentAuBilanDesAutresArmes : la reference des tours lus est le bilan a l'instant de l'ecriture, regles des autres
// armes comprises. Le joueur A tire 30 fois au Calcineur (6 projectiles par tir : 180 tirs au bilan, 30 numeros) puis 300 coups au Ghost ;
// le compteur de l'API (482 = 1 + 180 + 300 + 1) moins le bilan (1 + 180 + 45) donne un tour, la ou la numerotation seule (76) en donnerait deux.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : comparer le compteur a la seule numerotation ; dater les tirs du Calcineur sans leur multiplication.
func TestLesToursLusSeComparentAuBilanDesAutresArmes(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(0, 0, instantDesVehicules(10), armeMA40)}
	for i := range 30 {
		fire = append(fire, tirDeTest(0, uint8(1+i), instantDesVehicules(20+i), armeCalcineur))
	}
	fire = append(fire, tirDeTest(0, 75, instantDesVehicules(800), armeMA40), // 332e tir : numero 331 - 256
		tirDeTest(0, 76, instantDesVehicules(1500), armeMA40))
	rafales := []FireBurst{rafaleDeTest(tagGhost, 100, 499, 7.5)}
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(900), Shots: 482}}}
	armes, _ := lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, uint64(tagGhost)<<32); n != 256 || ap != 0 {
		t.Errorf("Ghost : %d tirs (%d approximatifs), attendu 256 (0) : un tour, lu contre le bilan", n, ap)
	}
}

// TestUneTourelleAvantLEcritureEmpecheLaLecture : le compteur ne nomme pas l'arme. Une rafale de la tourelle du Warthog tiree avant
// l'ecriture met deux armes de vehicule dans le segment : il n'est pas lu, tous les trous se comptent a la cadence (le trou ou les deux
// tirent va au Ghost, qui y pese le plus). Tiree apres l'ecriture, elle laisse le segment d'avant lisible.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire un segment malgre la rafale d'une autre arme ; ne regarder que les rafales apres l'ecriture.
func TestUneTourelleAvantLEcritureEmpecheLaLecture(t *testing.T) {
	fire, rafales := tirsDuGhost(tagGhost)
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(900), Shots: 302}}}
	avant := append(slices.Clone(rafales), rafaleDeTest(tagTourelleWarthog, 850, 860, 18))
	armes, _ := lesTirsDeTest(fire, HitInput{Bursts: avant, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, uint64(tagGhost)<<32); n != 542 || ap != 542 {
		t.Errorf("Ghost, tourelle avant l'ecriture : %d tirs (%d approximatifs), attendu 542 (542)", n, ap)
	}
	apres := append(slices.Clone(rafales), rafaleDeTest(tagTourelleWarthog, 950, 960, 18))
	armes, _ = lesTirsDeTest(fire, HitInput{Bursts: apres, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, uint64(tagGhost)<<32); n != 542 || ap != 286 {
		t.Errorf("Ghost, tourelle apres l'ecriture : %d tirs (%d approximatifs), attendu 542 (286)", n, ap)
	}
}

// TestLeNumeroDuPremierTirCompteLesTirsDAvant : le numero du premier tir ecrit est le nombre de tirs d'avant lui. Le joueur A tire 160 coups
// au Ghost, puis deux tirs ecrits (numeros 160 et 161) ; le compteur ecrit 162. Les 160 tirs vont au Ghost, exacts, une seule fois : la
// reference de la part lue les contient deja, et l'estimation du premier trou ne trouve aucun tour perdu. Sans rafale ecrite avant le premier
// tir, ou avec une rafale du Rayon avant lui (que la passe des munitions comptera), le numero ne va a personne.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : oublier les tirs d'avant ; les compter deux fois (regle 0 et part lue) ; les donner sans rafale
// ecrite avant le premier tir ; les donner malgre une rafale d'une autre arme sans tir ecrit.
func TestLeNumeroDuPremierTirCompteLesTirsDAvant(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(0, 160, instantDesVehicules(250), armeMA40), tirDeTest(0, 161, instantDesVehicules(300), armeMA40)}
	rafales := []FireBurst{rafaleDeTest(tagGhost, 20, 232, 7.5)} // 213 frames : 159,75 coups
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(300), Shots: 162}}}
	rayon := FireBurst{T0: 100, T1: 110, Slot: 512, Weapon: "0xA0955E9E", Rate: 60}
	for _, c := range []struct {
		nom  string
		in   HitInput
		tirs int
	}{
		{"avec compteur", HitInput{Bursts: rafales, TirsDuTableau: compteur}, 160},
		{"sans compteur", HitInput{Bursts: rafales}, 160},
		{"rafale apres le premier tir", HitInput{Bursts: []FireBurst{rafaleDeTest(tagGhost, 260, 280, 7.5)}}, 0},
		{"rafale du Rayon avant le premier tir", HitInput{Bursts: append(slices.Clone(rafales), rayon)}, 0},
	} {
		armes, _ := lesTirsDeTest(fire, c.in, framesDesVehicules, pasDesVehicules)
		if n, ap := tirsDeLArme(armes, xuidA, uint64(tagGhost)<<32); n != c.tirs || ap != 0 {
			t.Errorf("%s : Ghost %d tirs (%d approximatifs), attendu %d (0)", c.nom, n, ap, c.tirs)
		}
	}
}

// ghostAvec rend les tirs du Ghost du joueur A (tirsDuGhost) sous les ecritures `compteur` et l'entree `in` completee : leur nombre et la
// part approximative.
func ghostAvec(compteur []objectives.ShotsFiredWrite, in HitInput) (tirs, approx int) {
	fire, rafales := tirsDuGhost(tagGhost)
	in.Bursts, in.TirsDuTableau = rafales, map[string][]objectives.ShotsFiredWrite{xuidA: compteur}
	armes, _ := lesTirsDeTest(fire, in, framesDesVehicules, pasDesVehicules)
	return tirsDeLArme(armes, xuidA, uint64(tagGhost)<<32)
}

// TestUneEcritureDansUnTrouARafaleNEstPasLue : le compteur ecrit a 1200 tombe dans le trou ]800, 1500] apres que sa rafale a commence a 1000 :
// il a deja 150 coups de ce trou, que le bilan ne compte qu'a 1500. Il n'est pas lu ; la derniere ecriture lisible d'avant (900) l'est, et
// sans elle tout se compte a la cadence. Les ecritures choisies ensuite : la derniere au plus tard au dernier tir ecrit (une ecriture apres lui
// n'est pas lue), et jamais une valeur plus basse qu'une ecriture d'avant (emission hors d'ordre).
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire une ecriture dans un trou a rafale ; lire une ecriture apres le dernier tir ecrit ; admettre une
// valeur plus basse qu'une ecriture d'avant.
func TestUneEcritureDansUnTrouARafaleNEstPasLue(t *testing.T) {
	for _, c := range []struct {
		nom          string
		compteur     []objectives.ShotsFiredWrite
		tirs, approx int
	}{
		{"ecriture dans le trou, une lisible avant", []objectives.ShotsFiredWrite{{US: instantDesVehicules(900), Shots: 302}, {US: instantDesVehicules(1200), Shots: 452}}, 542, 286},
		{"ecriture dans le trou seule", []objectives.ShotsFiredWrite{{US: instantDesVehicules(1200), Shots: 452}}, 542, 542},
		{"ecriture apres le dernier tir ecrit", []objectives.ShotsFiredWrite{{US: instantDesVehicules(900), Shots: 302}, {US: instantDesVehicules(1700), Shots: 633}}, 542, 286},
		{"valeur plus basse ensuite", []objectives.ShotsFiredWrite{{US: instantDesVehicules(900), Shots: 302}, {US: instantDesVehicules(950), Shots: 100}}, 542, 286},
	} {
		if n, ap := ghostAvec(c.compteur, HitInput{}); n != c.tirs || ap != c.approx {
			t.Errorf("%s : Ghost %d tirs (%d approximatifs), attendu %d (%d)", c.nom, n, ap, c.tirs, c.approx)
		}
	}
}

// TestLesTrousLusNeComptentQuUneFois : une ecriture faite apres deux trous a rafale lit leurs deux tours en une fois (603 - 91 = 512).
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire le compteur a chaque trou ferme avant l'ecriture.
func TestLesTrousLusNeComptentQuUneFois(t *testing.T) {
	if n, ap := ghostAvec([]objectives.ShotsFiredWrite{{US: instantDesVehicules(1500), Shots: 603}}, HitInput{}); n != 542 || ap != 30 {
		t.Errorf("Ghost %d tirs (%d approximatifs), attendu 542 (30)", n, ap)
	}
}

// TestDeuxArmesDeVehiculeAvantLEcritureNeSeLisentPas : le joueur A tire 15 coups au Ghost dans un trou, puis 300 a la Banshee dans le suivant ;
// le compteur (318) dit un tour perdu sans dire par quelle arme. Pas de lecture : chaque trou a la cadence, le tour va a la Banshee.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire le compteur malgre deux armes ; donner les tours lus a l'arme du premier trou.
func TestDeuxArmesDeVehiculeAvantLEcritureNeSeLisentPas(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 0, instantDesVehicules(10), armeMA40),
		tirDeTest(0, 16, instantDesVehicules(100), armeMA40), // 17e tir (1 + 15 coups + 1)
		tirDeTest(0, 61, instantDesVehicules(800), armeMA40), // 318e tir : numero 317 - 256
	}
	rafales := []FireBurst{rafaleDeTest(tagGhost, 20, 39, 7.5), rafaleDeTest(tagBanshee, 200, 574, 8)} // 15 coups, puis 300
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(800), Shots: 318}}}
	armes, _ := lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
	if n, _ := tirsDeLArme(armes, xuidA, uint64(tagGhost)<<32); n != 0 {
		t.Errorf("Ghost : %d tirs, attendu 0", n)
	}
	if n, ap := tirsDeLArme(armes, xuidA, uint64(tagBanshee)<<32); n != 256 || ap != 256 {
		t.Errorf("Banshee : %d tirs (%d approximatifs), attendu 256 (256)", n, ap)
	}
}

// TestLesMunitionsTenuesAvantLEcritureEmpechentLaLecture : le Rayon lu au chargeur avant l'ecriture (meme sans rafale publiee) et, sans la couche
// des projectiles crees, le Marteau lu a la batterie avant elle auront des tirs que le bilan n'a pas encore : pas de lecture. Apres l'ecriture,
// ou le Marteau avec la couche lue, la lecture se fait.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ignorer le Rayon tenu ; ignorer le Marteau sans la couche ; bloquer le Marteau avec la couche lue ;
// bloquer sur une lecture faite apres l'ecriture.
func TestLesMunitionsTenuesAvantLEcritureEmpechentLaLecture(t *testing.T) {
	compteur := []objectives.ShotsFiredWrite{{US: instantDesVehicules(900), Shots: 302}}
	avant, apres := instantDesVehicules(850), instantDesVehicules(950)
	for _, c := range []struct {
		nom    string
		in     HitInput
		approx int
	}{
		{"Rayon avant", HitInput{munitions: map[string]munitionsTenues{xuidA: {rayon: avant, aRayon: true}}}, 542},
		{"Rayon apres", HitInput{munitions: map[string]munitionsTenues{xuidA: {rayon: apres, aRayon: true}}}, 286},
		{"Marteau avant, sans couche", HitInput{munitions: map[string]munitionsTenues{xuidA: {marteau: avant, aMarteau: true}}}, 542},
		{"Marteau avant, couche lue", HitInput{CreationsLues: true, munitions: map[string]munitionsTenues{xuidA: {marteau: avant, aMarteau: true}}}, 286},
		{"Marteau apres, sans couche", HitInput{munitions: map[string]munitionsTenues{xuidA: {marteau: apres, aMarteau: true}}}, 286},
	} {
		if n, ap := ghostAvec(compteur, c.in); n != 542 || ap != c.approx {
			t.Errorf("%s : Ghost %d tirs (%d approximatifs), attendu 542 (%d)", c.nom, n, ap, c.approx)
		}
	}
}

// TestLaPasseDesMunitionsDateSaPremiereLecture : la premiere lecture delta du chargeur du Rayon et la premiere lecture de la batterie du
// Marteau sont datees ; une lecture d'image-cle du Rayon ne compte pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : dater la derniere lecture ; compter une lecture d'image-cle.
func TestLaPasseDesMunitionsDateSaPremiereLecture(t *testing.T) {
	a := assemblageDeMunitions(false, []AmmoRead{
		{T: 8, Slot: 600, W: 0, Mag: mag(100), Src: GrenadeSrcKeyframe}, {T: 10, Slot: 600, W: 0, Mag: mag(100), Src: GrenadeSrcDelta},
		{T: 12, Slot: 600, W: 0, Mag: mag(97), Src: GrenadeSrcDelta}, {T: 14, Slot: 600, W: 1, Gauge: jauge(0), Src: GrenadeSrcDelta},
		{T: 16, Slot: 600, W: 1, Gauge: jauge(0.10), Src: GrenadeSrcDelta},
	}, nil)
	m := lireLesMunitions(&a.doc, etatsEcritsDesArmes{})[xuidA]
	if m == nil || m.lecturesDuRayon != 2 || m.premiereDuRayon != 10 || m.lecturesDuMarteau != 2 || m.premiereDuMarteau != 14 {
		t.Errorf("munitions %+v : Rayon lu des la frame 10 (2 lectures), Marteau des la frame 14 (2 lectures)", m)
	}
}

// TestLesTirsDAvantDemandentUneSeuleArmeQuiTire : la regle des tirs d'avant le premier tir ecrit ne s'applique que si UNE seule arme de
// vehicule ou de tourelle a des coups avant ce tir. Une rafale publiee a zero coup ne designe aucune arme ; deux armes qui tirent avant lui
// ne disent pas a laquelle vont les tirs. Dans les deux cas, rien n'est ajoute (comme en v1.9.4).
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : choisir une arme a zero coup ; donner les tirs d'avant a l'arme qui pese le plus de deux.
func TestLesTirsDAvantDemandentUneSeuleArmeQuiTire(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(0, 160, instantDesVehicules(250), armeMA40), tirDeTest(0, 161, instantDesVehicules(300), armeMA40)}
	for _, c := range []struct {
		nom     string
		rafales []FireBurst
	}{
		{"rafale a zero coup", []FireBurst{rafaleDeTest(tagGhost, 20, 232, 0)}},
		{"deux armes", []FireBurst{rafaleDeTest(tagGhost, 20, 232, 7.5), rafaleDeTest(tagBanshee, 240, 245, 8)}},
	} {
		armes, _ := lesTirsDeTest(fire, HitInput{Bursts: c.rafales}, framesDesVehicules, pasDesVehicules)
		for _, tag := range []uint32{tagGhost, tagBanshee} {
			if n, _ := tirsDeLArme(armes, xuidA, uint64(tag)<<32); n != 0 {
				t.Errorf("%s : arme %08x %d tirs, attendu 0", c.nom, tag, n)
			}
		}
	}
}
