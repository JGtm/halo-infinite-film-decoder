package replay

// projectiles_createur.go — LE CRÉATEUR QUE LE FILM NOMME RESTREINT LES TIRS CANDIDATS.
//
// La création d'un projectile écrit l'unité qui l'a créé ([types.ProjectileCreation.Creator], même espace
// de slots que [Shot.Slot]). C'est une lecture : elle passe avant toute estimation du lien tir ->
// projectile. Elle ne vaut que pour une unité qui tient une piste de bipède à la naissance du vol (à la
// fenêtre du tir près) : un
// projectile de véhicule ou de tourelle nomme l'engin, jamais son occupant, alors que ses tirs portent le
// slot de l'occupant. Un créateur rattaché par la cadence n'est pas une lecture et ne compte pas ici.
//
// MESURE (63 films) : le créateur est lu sur les builds 1.8 à 1.13 (97,6 à 100 % des projectiles qui ont un
// tir candidat), sur aucun film 1.4.1 ni de build inconnu. Sur les projectiles d'un seul tir possible dont
// le type est celui de l'arme et le créateur un bipède, il est le tireur dans tous les cas (2 592 sur
// 2 592) ; les désaccords portent tous sur un type étranger à l'arme.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// tagProjectileHorsTir est un type de projectile (tag `proj`, non identifié) qu'aucun tir ne lance : sur 63
// films, 466 projectiles de ce type à côté d'un tir, aucun départ à moins de 20 degrés de la visée d'un tir
// de son créateur, et aucune arme lanceuse. Son créateur est le joueur, son lanceur n'est pas l'arme qu'il
// tire : sans lien ([fallback.NomProjectileSansTirParSonType]).
const tagProjectileHorsTir = 0x572976be

// naissanceDuVol est ce que la création d'un vol dit pour son lien : le slot du bipède créateur quand le film
// le nomme (`lu`), et `horsTir` quand son type ne naît d'aucun tir.
type naissanceDuVol struct {
	createur    uint32
	lu, horsTir bool
}

// createurDuVol rattache un vol publié à sa création. La valeur nil ne dit rien.
type createurDuVol func(vie types.LifeKey, t0US uint64, t0 int) naissanceDuVol

// de rend ce que la création de `p` dit.
func (c createurDuVol) de(p Projectile) naissanceDuVol {
	if c == nil {
		return naissanceDuVol{}
	}
	return c(p.vie, p.t0US, p.T0)
}

// createursDeBipede indexe les créations par clé de vie. La création d'un vol est la dernière de sa clé qui
// précède son premier point, et que sa fin de vie, quand elle est lue, ne précède pas : la clé se réutilise.
func createursDeBipede(reads []types.ProjectileCreation, pistes []Track, tolerance int) createurDuVol {
	parVie := map[types.LifeKey][]types.ProjectileCreation{}
	for _, r := range reads {
		parVie[r.Life] = append(parVie[r.Life], r)
	}
	for _, l := range parVie {
		slices.SortStableFunc(l, func(a, b types.ProjectileCreation) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	}
	return func(vie types.LifeKey, t0US uint64, t0 int) naissanceDuVol {
		l := parVie[vie]
		for i := len(l) - 1; i >= 0; i-- {
			r := l[i]
			if r.TimestampUS > t0US {
				continue
			}
			if r.HasEnd && r.EndUS < t0US {
				break
			}
			return naissanceDuVol{createur: r.Creator.Slot, horsTir: r.HasTag && r.Tag == tagProjectileHorsTir,
				lu: r.HasCreator && tientUnePiste(r.Creator.Slot, t0, tolerance, pistes)}
		}
		return naissanceDuVol{}
	}
}

// tientUnePiste dit que le slot tient une piste de bipède à `tolerance` frames près de `t` : un projectile naît
// encore quand la piste de son créateur vient de finir.
func tientUnePiste(slot uint32, t, tolerance int, pistes []Track) bool {
	for f := t - tolerance; f <= t+tolerance; f++ {
		if _, piste := unitePortee(slot, f, pistes); piste {
			return true
		}
	}
	return false
}

// tirsDuSlot rend les candidats tirés par le slot `slot`, dans le même ordre.
func tirsDuSlot(cands []tirCandidat, shots []Shot, slot uint32) []tirCandidat {
	var out []tirCandidat
	for _, c := range cands {
		if shots[c.index].Slot == slot {
			out = append(out, c)
		}
	}
	return out
}
