package replay

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Tags des tourelles de ces tests (tir_continu_armes.go).
const (
	tagTourelleWasp     = 0xd3c407ed
	tagTourelleScorpion = 0x00015cd3
	tagTourelleFalcon   = 0xe2066f44
	tagTourelleWraith   = 0x001b33e8
)

// tirsDeLaTourelle : le joueur A tire une fois au MA40 (numero 0), une rafale de 40 s de la tourelle `tag` (frames 20 a 419, cadence de la
// rafale `cadence`), puis un tir ecrit au MA40 de numero `numero` a la frame 800 ; enfin une rafale de 4 s apres ce dernier tir ecrit.
func tirsDeLaTourelle(tag uint32, cadence float64, numero uint8) ([]grammar.FireEvent, []FireBurst) {
	fire := []grammar.FireEvent{tirDeTest(0, 0, instantDesVehicules(10), armeMA40), tirDeTest(0, numero, instantDesVehicules(800), armeMA40)}
	return fire, []FireBurst{rafaleDeTest(tag, 20, 419, cadence), rafaleDeTest(tag, 1600, 1639, cadence)}
}

// TestLaPartLueDesTourellesEstLEcartEntier : sur la tourelle du Warthog (hors du tic) et celle du Scorpion, la part lue sur le compteur de
// tirs est l'ecart ENTIER entre le compteur (702) et la reference (le MA40 : 1 + saut de 88), et non un nombre de tours : le bilan rend le
// compteur. Exact.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : garder les tourelles hors de la regle ; arrondir l'ecart au tour pour une arme hors du tic ;
// marquer la part lue approximative.
func TestLaPartLueDesTourellesEstLEcartEntier(t *testing.T) {
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(800), Shots: 702}}} // ecrit avec le dernier tir ecrit
	for _, c := range []struct {
		nom     string
		tag     uint32
		cadence float64
	}{{"Warthog", tagTourelleWarthog, 18}, {"Scorpion", tagTourelleScorpion, 13}} {
		fire, rafales := tirsDeLaTourelle(c.tag, c.cadence, 88)
		rafales = rafales[:1]
		armes, _ := lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur}, framesDesVehicules, pasDesVehicules)
		if n, ap := tirsDeLArme(armes, xuidA, uint64(c.tag)<<32); n != 702-1-88 || ap != 0 {
			t.Errorf("%s : %d tirs (%d approximatifs), attendu 613 (0)", c.nom, n, ap)
		}
	}
}

// TestLesTrousDesTourellesSEstimentSousLaGarde : sans compteur, le trou de 40 s se compte au modele du tag seulement si le saut de numero
// s'y accorde, modulo 256.
//
//   - Wasp (10/s, sur le tic) : 400 coups, saut de 145 (numero 146) : 256 approximatifs ; saut de 95 : 305 d'ecart au tour, la garde
//     l'ecarte (le Ghost, sans garde, aurait compte un tour) ;
//   - Warthog (5 -> 18/s en 1,6 s) : la numerotation compte 592,7 coups (la montee, puis 15/s au tic de 1/60 s), le modele nominal 709,5 ;
//     saut de 81 (numero 82) : deux tours plus l'ecart des deux modeles (117), soit 629 approximatifs ; saut de 121 : ecarte ;
//   - Scorpion : jamais estime ;
//   - la queue (4 s apres le dernier tir ecrit) : 40 coups au Wasp, 62 au Warthog (modele nominal depuis l'arret : 18,35 + 18 x 2,4), rien
//     au Scorpion.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : retirer la garde ; estimer le Scorpion ; oublier l'ecart des deux modeles ; arrondir la periode du
// Warthog au tic dans la queue ; compter la queue du Scorpion ; ne pas compter le repli de chaque part estimee.
func TestLesTrousDesTourellesSEstimentSousLaGarde(t *testing.T) {
	for _, c := range []struct {
		nom                     string
		tag                     uint32
		cadence                 float64
		numero                  uint8
		trou, queue             int
		nomDuTrou, nomDeLaQueue fallback.Nom
		declenchements          int
	}{
		{"Wasp concordant", tagTourelleWasp, 10, 146, 256, 40, fallback.NomToursDeLaTourelleAuModeleDuTag, fallback.NomQueueDeLaTourelleAuModeleDuTag, 2},
		{"Wasp discordant", tagTourelleWasp, 10, 96, 0, 40, "", fallback.NomQueueDeLaTourelleAuModeleDuTag, 1},
		{"Warthog concordant", tagTourelleWarthog, 18, 82, 629, 62, fallback.NomToursDeLaTourelleAuModeleDuTag, fallback.NomQueueDeLaTourelleAuModeleDuTag, 2},
		{"Warthog discordant", tagTourelleWarthog, 18, 122, 0, 62, "", fallback.NomQueueDeLaTourelleAuModeleDuTag, 1},
		{"Scorpion", tagTourelleScorpion, 13, 225, 0, 0, "", "", 0},
	} {
		fire, rafales := tirsDeLaTourelle(c.tag, c.cadence, c.numero)
		replis := fallback.NouveauCompteur()
		armes, _ := lesTirsDeTest(fire, HitInput{Bursts: rafales, replis: replis}, framesDesVehicules, pasDesVehicules)
		attendu := c.trou + c.queue
		if n, ap := tirsDeLArme(armes, xuidA, uint64(c.tag)<<32); n != attendu || ap != attendu {
			t.Errorf("%s : %d tirs (%d approximatifs), attendu %d (%d)", c.nom, n, ap, attendu, attendu)
		}
		total := 0
		for _, nom := range []fallback.Nom{c.nomDuTrou, c.nomDeLaQueue} {
			if nom != "" && replis.Compte(nom) != 1 {
				t.Errorf("%s : repli %s compte %d fois, attendu 1", c.nom, nom, replis.Compte(nom))
			}
		}
		for _, d := range replis.Rapport() {
			total += d.Declenchements
		}
		if total != c.declenchements {
			t.Errorf("%s : %d declenchements de repli, attendu %d", c.nom, total, c.declenchements)
		}
	}
}

// TestLeRegimeDesTourellesSeGardeDUneRafaleALAutre : le regime atteint par une rafale du Warthog se garde jusqu'a la suivante et retombe
// pendant la pause (1,1 s) ; une autre arme entre les deux ne l'efface pas ; apres une longue pause, l'arme repart de l'arret. Le Ghost, a
// cadence constante, n'a pas de regime. Au tic de 1/60 s, le Warthog avance a 15 coups/s, le Ghost, le Wasp et le Wraith a leur cadence ;
// le Warthog, le Scorpion et le Falcon sont hors du tic.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : repartir de l'arret a chaque rafale ; garder le regime d'une autre arme ; oublier la retombee ;
// arrondir la periode au tic inferieur ; compter la periode sur tous les barillets ensemble.
func TestLeRegimeDesTourellesSeGardeDUneRafaleALAutre(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesVehicules, frames: framesDesVehicules}
	warthog, ghost := continuousWeaponsByTag[tagTourelleWarthog], continuousWeaponsByTag[tagGhost]
	rafales := []rafaleDeVehicule{
		{t0: 0, t1: 19, tag: tagTourelleWarthog, arme: warthog},    // 2 s : pleine cadence
		{t0: 21, t1: 22, tag: tagGhost, arme: ghost},               // une autre arme entre les deux
		{t0: 25, t1: 29, tag: tagTourelleWarthog, arme: warthog},   // pause de 0,5 s : regime 1 - 0,5 / 1,1
		{t0: 200, t1: 209, tag: tagTourelleWarthog, arme: warthog}, // pause longue : l'arret
	}
	poserLesRegimes(rafales, axe)
	for i, attendu := range []float64{0, 0, 1 - 0.5/1.1, 0} {
		if math.Abs(rafales[i].s0-attendu) > 1e-9 {
			t.Errorf("rafale %d : regime %.4f a la pose, attendu %.4f", i, rafales[i].s0, attendu)
		}
	}
	for _, c := range []struct {
		nom       string
		tag       uint32
		auTic     float64
		horsDuTic bool
	}{
		{"Warthog", tagTourelleWarthog, 15, true}, {"Ghost", tagGhost, 7.5, false}, {"Wasp", tagTourelleWasp, 10, false},
		{"Wraith", tagTourelleWraith, 12, false}, {"Scorpion", tagTourelleScorpion, 12, true}, {"Falcon", tagTourelleFalcon, 12, true},
	} {
		cw := continuousWeaponsByTag[c.tag]
		if got := cw.cadence(1, true); math.Abs(got-c.auTic) > 1e-9 || cw.horsDuTic() != c.horsDuTic {
			t.Errorf("%s : %.3f coups/s au tic (hors du tic : %v), attendu %.3f (%v)", c.nom, got, cw.horsDuTic(), c.auTic, c.horsDuTic)
		}
	}
	if got := continuousWeaponsByTag[tagTourelleWraith].coupsEntre(0, 0, 1, false); math.Abs(got-(12-6*0.4/2)) > 0.05 {
		t.Errorf("Wraith, 1 s depuis l'arret : %.3f coups, attendu 10,8 (montee de 6 a 12/s en 0,4 s)", got)
	}
}

// TestUnTrouOuUneQueueAvecUneArmeNonEstimableNeSEstimePas : un trou ou une queue ou tire une arme que la regle n'estime pas (le Scorpion, le
// Falcon : part lue seule) ne s'estime pas du tout, meme quand une tourelle estimable y pese le plus (meme principe que la part lue, qui refuse
// deux armes).
//
//   - trou mixte : la rafale de 40 s du Warthog (592,7 coups au tic) et 5,1 s du Falcon (61,2) ; le saut de 142 s'accorde a leur somme
//     (653,9, deux tours) : estime, il donnait 634 tirs au Warthog. Rien n'est estime ; la queue, du Warthog seul, garde ses 62 ;
//   - le Falcon seul, trou concordant (480 coups au tic, saut de 224) et queue : rien ;
//   - le Wraith (6 -> 12/s en 0,4 s) : trou concordant, 478,5 coups au tic pour un saut de 222, un tour, plus l'ecart nominal (0,3 : rien),
//     et la queue de 4 s au modele nominal (46,8 : 47) ; saut de 142 : la garde ecarte le trou, la queue reste.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : estimer un trou ou une queue ou tire le Scorpion ou le Falcon ; ne plus estimer le Wraith.
func TestUnTrouOuUneQueueAvecUneArmeNonEstimableNeSEstimePas(t *testing.T) {
	falconDansLeTrou := rafaleDeTest(tagTourelleFalcon, 450, 500, 13)
	for _, c := range []struct {
		nom          string
		tag          uint32
		cadence      float64
		numero       uint8
		autres       []FireBurst
		tirs, approx int
	}{
		{"trou mixte Warthog et Falcon", tagTourelleWarthog, 18, 143, []FireBurst{falconDansLeTrou}, 62, 62},
		{"Falcon seul", tagTourelleFalcon, 13, 225, nil, 0, 0},
		{"Wraith concordant", tagTourelleWraith, 12, 223, nil, 256 + 47, 256 + 47},
		{"Wraith discordant", tagTourelleWraith, 12, 143, nil, 47, 47},
	} {
		fire, rafales := tirsDeLaTourelle(c.tag, c.cadence, c.numero)
		armes, _ := lesTirsDeTest(fire, HitInput{Bursts: append(rafales, c.autres...)}, framesDesVehicules, pasDesVehicules)
		if n, ap := tirsDeLArme(armes, xuidA, uint64(c.tag)<<32); n != c.tirs || ap != c.approx {
			t.Errorf("%s : %d tirs (%d approximatifs), attendu %d (%d)", c.nom, n, ap, c.tirs, c.approx)
		}
		if n, _ := tirsDeLArme(armes, xuidA, uint64(tagTourelleFalcon)<<32); c.tag != tagTourelleFalcon && n != 0 {
			t.Errorf("%s : Falcon %d tirs, attendu 0", c.nom, n)
		}
	}
	fire, rafales := tirsDeLaTourelle(tagTourelleWarthog, 18, 82)
	queueMixte := append(rafales, rafaleDeTest(tagTourelleFalcon, 1700, 1720, 13))
	armes, _ := lesTirsDeTest(fire, HitInput{Bursts: queueMixte}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, uint64(tagTourelleWarthog)<<32); n != 629 || ap != 629 {
		t.Errorf("queue mixte Warthog et Falcon : %d tirs (%d approximatifs), attendu 629 (629) : le trou seul", n, ap)
	}
}

// TestLaPartLueEtLaQueueNeSeRecouvrentPas : le meme joueur a un segment lu sur le compteur (ecriture de 702 avec son dernier tir ecrit) et une
// queue apres ce tir. Le trou du segment vient du compteur (613, exact), la queue du modele (62, approximatif) : 675 tirs, dont 62
// approximatifs ; aucun tir compte deux fois, aucune estimation sur le trou couvert.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : estimer un trou couvert par la part lue ; compter la queue dans la part lue.
func TestLaPartLueEtLaQueueNeSeRecouvrentPas(t *testing.T) {
	compteur := map[string][]objectives.ShotsFiredWrite{xuidA: {{US: instantDesVehicules(800), Shots: 702}}}
	fire, rafales := tirsDeLaTourelle(tagTourelleWarthog, 18, 88)
	replis := fallback.NouveauCompteur()
	armes, _ := lesTirsDeTest(fire, HitInput{Bursts: rafales, TirsDuTableau: compteur, replis: replis}, framesDesVehicules, pasDesVehicules)
	if n, ap := tirsDeLArme(armes, xuidA, uint64(tagTourelleWarthog)<<32); n != 613+62 || ap != 62 {
		t.Errorf("Warthog : %d tirs (%d approximatifs), attendu 675 (62)", n, ap)
	}
	if replis.Compte(fallback.NomToursDeLaTourelleAuModeleDuTag) != 0 || replis.Compte(fallback.NomQueueDeLaTourelleAuModeleDuTag) != 1 {
		t.Errorf("replis : trou %d, queue %d, attendu 0 et 1", replis.Compte(fallback.NomToursDeLaTourelleAuModeleDuTag),
			replis.Compte(fallback.NomQueueDeLaTourelleAuModeleDuTag))
	}
}
