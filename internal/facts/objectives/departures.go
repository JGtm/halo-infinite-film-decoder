package objectives

// departures.go — L'ENREGISTREMENT QUI VIDE L'ENTITE D'UN PARTANT EST UN DEPART, PAS UNE VALEUR.
//
// Quand un joueur quitte, le film ecrit un dernier enregistrement de son entite ou chaque composant
// porte 0/0, et plus rien ensuite tant qu'aucun remplacant ne prend le siege. Lu comme une valeur, ce
// zero concurrence les vraies : [longestRun] retient la plus tardive de deux suites de meme longueur,
// donc « 1 puis 0 » se lisait « 0 » et tout ce que le joueur avait fait une seule fois disparaissait.
//
// Un siege qu'un remplacant reprend ([seatChanges]) garde son zero : c'est la que commence le compte du
// nouvel occupant et que la suite se coupe ([longestRunBySeat]).

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// withoutDepartures rend les enregistrements sans les zeros de depart des sieges que personne ne
// reprend. L'entree est rendue telle quelle quand il n'y en a pas.
func withoutDepartures(recs []types.StatRecord) []types.StatRecord {
	departs := departureRecords(recs)
	if len(departs) == 0 {
		return recs
	}
	repris := seatCutsOf(recs)
	out := make([]types.StatRecord, 0, len(recs))
	for i, r := range recs {
		if departs[i] && !slices.Contains(repris.of(r.Round, r.Slot), r.TimeMS) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// departureRecords rend les index des enregistrements de joueur dont chaque composant vaut 0/0 alors que
// l'un d'eux avait compte plus tot dans la manche.
func departureRecords(recs []types.StatRecord) map[int]bool {
	type siege struct{ round, slot int }
	ordre := make([]int, 0, len(recs))
	for i, r := range recs {
		if !IsTeamSlot(r.Slot) {
			ordre = append(ordre, i)
		}
	}
	slices.SortStableFunc(ordre, func(a, b int) int { return cmp.Compare(recs[a].TimeMS, recs[b].TimeMS) })
	compte := map[siege]map[int]bool{}
	var out map[int]bool
	for _, i := range ordre {
		r := recs[i]
		k := siege{r.Round, r.Slot}
		if compte[k] == nil {
			compte[k] = map[int]bool{}
		}
		if videApresCompte(r.Comps, compte[k]) {
			if out == nil {
				out = map[int]bool{}
			}
			out[i] = true
		}
	}
	return out
}

// videApresCompte dit si chaque composant de l'enregistrement vaut 0/0 alors que l'un d'eux avait compte, et
// note dans `compte` les composants qui comptent.
func videApresCompte(comps map[int]types.StatValue, compte map[int]bool) bool {
	vide, retombe := len(comps) > 0, false
	for comp, v := range comps {
		if v.A != 0 || v.B != 0 {
			vide = false
		}
		switch {
		case v.A > 0 || v.B > 0:
			compte[comp] = true
		case v.A == 0 && v.B == 0 && compte[comp]:
			retombe = true
		}
	}
	return vide && retombe
}
