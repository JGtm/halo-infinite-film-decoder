package replay

// tir_continu_cadence.go — LES COUPS D UNE RAFALE A LA CADENCE DU TAG : le modele que la numerotation des tirs suit, et celui que le
// compteur de l API suit.
//
// Le tag `weap` d une arme a tir continu donne, par barillet, une cadence minimale et maximale, une duree d acceleration et une duree de
// retombee ([continuousWeapon]). Deux modeles en decoulent, sans aucun coefficient ajuste (mesure du 2026-12-09 sur les rejeux du parc,
// contre les intervalles du compteur « tirs tires » ecrit et de la numerotation des tirs) :
//
//   - LE MODELE NOMINAL : la cadence monte lineairement de la minimale a la maximale pendant l acceleration, puis reste a la maximale ; le
//     regime atteint se garde d une rafale de la meme arme a la suivante et retombe pendant la retombee. Le compteur de l API le suit ;
//   - LE MODELE DE LA NUMEROTATION : le meme, la periode entre deux coups d un barillet arrondie au tic de 1/60 s superieur. La numerotation
//     des tirs le suit : la tourelle du Warthog (18 coups/s, 3,33 tics) y avance a 15 coups/s (4 tics). Mesure : 12 intervalles sur 12 du
//     Warthog en HI_1_13_0 a 5 % (ou 3 tirs) pres, 58 sur 79 toutes versions. Le tic de 1/60 s est une hypothese sur le moteur, validee
//     par ces intervalles ; aucune autre arme ne la contredit.
//
// Une arme dont la periode est un nombre entier de tics (Ghost, Banshee, Chopper, Wasp, Wraith) avance du meme pas dans les deux modeles ;
// pour les autres (Warthog, Scorpion, Falcon), le compteur de l API depasse la numerotation : ces armes sont HORS DU TIC
// ([continuousWeapon.horsDuTic]).

import "math"

// ticDuMoteurParSeconde : le nombre de tics du moteur par seconde ; la periode entre deux coups d un barillet en est un multiple entier.
const ticDuMoteurParSeconde = 60

// toleranceDuTic : l ecart, en tics, au-dessous duquel une periode est un nombre entier de tics (l arithmetique flottante de 60 / cadence).
const toleranceDuTic = 1e-3

// pasDIntegrationS : le pas, en secondes, de l integration de la montee en regime (la moitie d un tic).
const pasDIntegrationS = 1.0 / 120

// monte dit que la cadence de l arme monte en regime.
func (cw continuousWeapon) monte() bool { return cw.rate0 > 0 && cw.ramp > 0 && cw.rate0 != cw.rate }

// parBarillet rend le nombre de barillets de l arme, un au moins.
func (cw continuousWeapon) parBarillet() float64 { return float64(max(cw.barillets, 1)) }

// cadence rend la cadence de l arme, en coups par seconde, au regime `s` (0 a la pose de la gachette, 1 a pleine cadence) ; `auTic` :
// au modele de la numerotation (cf. l en-tete).
func (cw continuousWeapon) cadence(s float64, auTic bool) float64 {
	r := cw.rate
	if cw.monte() {
		r = cw.rate0 + (cw.rate-cw.rate0)*min(max(s, 0), 1)
	}
	if !auTic || !(r > 0) {
		return r
	}
	b := cw.parBarillet()
	tics := math.Ceil(ticDuMoteurParSeconde*b/r - toleranceDuTic)
	return b * ticDuMoteurParSeconde / tics
}

// horsDuTic dit que la periode de l arme a pleine cadence n est pas un nombre entier de tics : la numerotation des tirs avance moins vite
// que le compteur de l API.
func (cw continuousWeapon) horsDuTic() bool {
	return math.Abs(cw.cadence(1, true)-cw.cadence(1, false)) > toleranceDuTic
}

// coupsEntre rend les coups qu une rafale tire entre `e0` et `e1` secondes apres sa pose, partie du regime `s0`, au modele de la
// numerotation (`auTic`) ou au modele nominal. La montee s integre par pas de [pasDIntegrationS], la cadence lue au debut de chaque pas ;
// a pleine cadence, le compte est exact.
func (cw continuousWeapon) coupsEntre(s0, e0, e1 float64, auTic bool) float64 {
	if !(e1 > e0) {
		return 0
	}
	if !cw.monte() {
		return cw.cadence(1, auTic) * (e1 - e0)
	}
	total, s, t := 0.0, min(max(s0, 0), 1), 0.0
	for t < e1 && s < 1 {
		dt := min(pasDIntegrationS, e1-t)
		total += cw.cadence(s, auTic) * max(t+dt-max(t, e0), 0)
		s = min(1, s+dt/cw.ramp)
		t += dt
	}
	if t < e1 {
		total += cw.cadence(1, auTic) * (e1 - max(t, e0))
	}
	return total
}

// regimeApres rend le regime d une arme qui a tire `duree` secondes depuis le regime `s0`.
func (cw continuousWeapon) regimeApres(s0, duree float64) float64 {
	if !cw.monte() {
		return 1
	}
	return min(1, max(s0, 0)+max(duree, 0)/cw.ramp)
}

// retombe rend le regime d une arme restee `pause` secondes sans tirer depuis le regime `s` : il retombe a zero pendant la retombee ; une
// arme sans retombee repart de zero.
func (cw continuousWeapon) retombe(s, pause float64) float64 {
	if !(cw.decel > 0) {
		return 0
	}
	return max(0, s-max(pause, 0)/cw.decel)
}
