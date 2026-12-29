package replay

// projectiles_depart.go — LA VISÉE CONTRE LE DÉPART D'UN PROJECTILE.
//
// Un lien sans rival et sans créateur lu (projectiles_createur.go passe avant) tombe quand la visée
// contredit FRANCHEMENT la direction de départ du vol : le film n'écrit aucun projectile pour une arme
// à balle, donc un tel tir n'est que le voisin d'instant et de lieu d'un projectile parti d'ailleurs.
// C'est une estimation à seuil, donc un repli nommé et compté
// ([fallback.NomLienDuTirRefuseParLaVisee]).
//
// MESURE QUI FONDE LE SEUIL (63 films) : les vrais liens d'un lanceur, là où le créateur permet de les
// reconnaître, dépassent 105 degrés dans 0,4 % des cas (tir rebondi ou lobé), 90 degrés dans 0,5 %,
// 45 degrés dans 1 %.

import (
	"math"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

const (
	// projLaunchSpan est le rang du dernier échantillon de la mesure du départ (le premier est au
	// rang 0) : environ un dixième de seconde. Une piste de trois échantillons se mesure sur trois.
	projLaunchSpan = 3
	// projLaunchAimRefusalDeg est l'angle, en degrés, entre la visée et le départ au-delà duquel un
	// lien est refusé.
	projLaunchAimRefusalDeg = 105.0
)

// departProjectile est la direction unitaire de départ d'un vol. `lu` est faux quand le vol est trop
// court, immobile, ou coupé par un pas impossible avant la fin de la mesure.
type departProjectile struct {
	dir [3]float64
	lu  bool
}

// departDuVol mesure le départ sur les échantillons BRUTS d'une piste, du premier au rang
// [projLaunchSpan].
func departDuVol(pts []types.ProjectileSample) departProjectile {
	n := min(projLaunchSpan, len(pts)-1)
	if n < 2 {
		return departProjectile{}
	}
	for i := 1; i <= n; i++ {
		a, b := pts[i-1], pts[i]
		if planDist(a.X, a.Y, b.X, b.Y) > projectileMaxStepM(elapsedUS(a, b)) {
			return departProjectile{}
		}
	}
	d := [3]float64{float64(pts[n].X - pts[0].X), float64(pts[n].Y - pts[0].Y), float64(pts[n].Z - pts[0].Z)}
	long := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if long == 0 {
		return departProjectile{}
	}
	return departProjectile{dir: [3]float64{d[0] / long, d[1] / long, d[2] / long}, lu: true}
}

// ecartDeVisee rend l'angle, en degrés, entre la visée du tir et la direction `dir`. Faux quand le
// tir n'a pas de visée (H absent), ou part d'un véhicule : sa visée est celle de l'occupant, pas
// forcément celle du canon.
func ecartDeVisee(s Shot, dir [3]float64) (float64, bool) {
	if s.H == 0 || s.Vehicle != nil {
		return 0, false
	}
	sinH, cosH := math.Sincos(float64(s.H) * math.Pi / 180)
	sinP, cosP := math.Sincos(float64(s.P) * math.Pi / 180)
	dot := cosP*cosH*dir[0] + cosP*sinH*dir[1] + sinP*dir[2]
	return math.Acos(max(-1, min(1, dot))) * 180 / math.Pi, true
}

// viseeContredit dit que CHAQUE tir candidat a une visée lue à plus de [projLaunchAimRefusalDeg] du
// départ. Départ non lu, visée absente ou tir embarqué : faux, le lien reste.
func viseeContredit(d departProjectile, cands []tirCandidat, shots []Shot) bool {
	if !d.lu {
		return false
	}
	for _, c := range cands {
		if angle, ok := ecartDeVisee(shots[c.index], d.dir); !ok || angle <= projLaunchAimRefusalDeg {
			return false
		}
	}
	return true
}
