package replay

// projectiles_depart.go — LE DÉPART D'UN PROJECTILE ÉCARTE LES TIRS QU'IL CONTREDIT.
//
// Quand des tirs de deux armes ou de deux tireurs peuvent avoir lancé un projectile
// ([linkShotsToProjectiles]), sa vitesse et sa direction de départ en écartent : un tir est écarté
// quand le projectile part hors de l'échelle de vitesse de son canon, ou hors du cône de sa visée.
// Le lien ne se pose que si les tirs restants sont d'une seule arme et d'un seul tireur, et que
// l'un d'eux est confirmé sur les deux mesures. Aucun candidat n'est préféré à un autre : un tir
// que rien ne juge reste un rival. C'est une estimation à seuils, donc un repli nommé et compté
// ([fallback.NomTirDuProjectileParLeDepart]).
//
// Ces estimations ne passent qu'après la lecture du créateur : elles jugent les vols dont le film ne le
// nomme pas, et les tirs de plusieurs armes du même créateur.
//
// Un lien sans rival et sans créateur lu tombe aussi quand la visée contredit FRANCHEMENT le départ, sans table de
// vitesses ([viseeContredit], [fallback.NomLienDuTirRefuseParLaVisee]) : le film n'écrit aucun
// projectile pour une arme à balle, donc un tel tir n'est que le voisin d'instant et de lieu d'un
// projectile parti d'ailleurs.
//
// MESURE QUI FONDE LES SEUILS (63 films, projectiles qui n'ont qu'un tir possible d'une arme
// lanceuse, un tir d'un autre joueur ajouté en faux rival) : le rapport de la vitesse lue à la
// vitesse du canon va de 0,4 (Ravageur, Traqueur) à 1,8 (Hydre) ; l'angle entre la visée et le
// départ est sous 10 degrés pour la plupart des armes. Le cône de 10 à 30 degrés et le rapport
// maximal de 2 à 3 donnent la même justesse, au-dessus de 99 %.
//
// Le refus sans rival ne juge que les vols dont le créateur n'est pas lu (projectiles_createur.go passe
// avant). Les vrais liens d'un lanceur, là où le créateur permet de les reconnaître, dépassent 105 degrés
// dans 0,4 % des cas (tir rebondi ou lobé), 90 degrés dans 0,5 %, 45 degrés dans 1 %.

import (
	"math"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

const (
	// projLaunchSpan est le rang du dernier échantillon de la mesure du départ (le premier est au
	// rang 0) : environ un dixième de seconde. Une piste de trois échantillons se mesure sur trois.
	projLaunchSpan = 3
	// projLaunchSpeedRatioMin et projLaunchSpeedRatioMax bornent le rapport de la vitesse lue à la
	// vitesse du canon ; hors de ces bornes, le canon n'a pas lancé le projectile. La borne basse
	// reste sous 0,4 : une population de vrais tirs du Ravageur part à 0,43 fois sa vitesse.
	projLaunchSpeedRatioMin = 0.35
	projLaunchSpeedRatioMax = 2.0
	// projLaunchConeDeg est le demi-angle maximal, en degrés, entre la visée d'un tir et le départ
	// du projectile qu'il a lancé.
	projLaunchConeDeg = 20.0
	// projLaunchAimRefusalDeg est l'angle, en degrés, entre la visée et le départ au-delà duquel un
	// lien sans rival est refusé. Bien plus large que [projLaunchConeDeg] : ici le refus retire un
	// lien, il ne départage pas.
	projLaunchAimRefusalDeg = 105.0
)

// departProjectile est le départ mesuré d'un vol : direction unitaire et vitesse en unités monde
// par seconde. `lu` est faux quand le vol est trop court, immobile, ou coupé par un pas impossible
// avant la fin de la mesure.
type departProjectile struct {
	dir     [3]float64
	vitesse float64
	lu      bool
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
	duree := float64(elapsedUS(pts[0], pts[n])) / 1e6
	if long == 0 || duree == 0 {
		return departProjectile{}
	}
	return departProjectile{dir: [3]float64{d[0] / long, d[1] / long, d[2] / long}, vitesse: long / duree, lu: true}
}

// verdictDeDepart est le jugement d'un tir candidat au regard du départ du projectile.
type verdictDeDepart int

const (
	departEcarte      verdictDeDepart = iota // la vitesse ou la visée contredit le départ
	departNonJugeable                        // une des deux mesures manque : le tir reste un rival
	departConfirme                           // vitesse ET visée compatibles
)

// vitesseDuCanon rend la vitesse de lancement du canon qui a tiré `s` ; 0 quand elle est inconnue
// (arme hors table, ou tir embarqué : la table ne décrit que les armes tenues).
func vitesseDuCanon(s Shot, labels *LabelCatalog) float64 {
	family, ok := FamilyOfWeaponID(s.Weapon)
	if !ok || s.Vehicle != nil {
		return 0
	}
	canons := labels.LaunchSpeeds[labels.Keys[family]]
	if s.SecondBarrel {
		return float64(canons[1])
	}
	return float64(canons[0])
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

// jugerLeTir confronte un tir au départ lu d'un projectile.
func jugerLeTir(d departProjectile, s Shot, labels *LabelCatalog) verdictDeDepart {
	verdict := departConfirme
	if v := vitesseDuCanon(s, labels); v <= 0 {
		verdict = departNonJugeable
	} else if r := d.vitesse / v; r < projLaunchSpeedRatioMin || r > projLaunchSpeedRatioMax {
		return departEcarte
	}
	if angle, ok := ecartDeVisee(s, d.dir); !ok {
		verdict = departNonJugeable
	} else if angle > projLaunchConeDeg {
		return departEcarte
	}
	return verdict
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

// departagerParLeDepart écarte les tirs que le départ de `p` contredit. `lien` est vrai quand les
// restants sont d'une seule arme et d'un seul tireur et que l'un d'eux est confirmé ; `tousEcartes`
// quand il n'en reste aucun. Sans vitesses au catalogue ou sans départ lu, rien n'est écarté.
func departagerParLeDepart(p Projectile, cands []tirCandidat, shots []Shot,
	labels *LabelCatalog) (best int, lien, tousEcartes bool) {
	if len(labels.LaunchSpeeds) == 0 || !p.depart.lu {
		return 0, false, false
	}
	var restants []tirCandidat
	confirme := false
	for _, c := range cands {
		if v := jugerLeTir(p.depart, shots[c.index], labels); v != departEcarte {
			restants = append(restants, c)
			confirme = confirme || v == departConfirme
		}
	}
	if len(restants) == 0 {
		return 0, false, true
	}
	if !confirme {
		return 0, false, false
	}
	best, lien = pickShot(restants, shots)
	return best, lien, false
}
