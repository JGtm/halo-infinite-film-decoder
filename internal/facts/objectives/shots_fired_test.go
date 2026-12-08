package objectives

import (
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// tirs rend un enregistrement de la ligne `slot` qui porte le composant 6 : `tetes` eliminations a la tete (A) et `n` tirs (B).
func tirs(slot, round, tMS int, tetes, n int64) types.StatRecord {
	return types.StatRecord{Slot: slot, Round: round, TimeMS: tMS, Comps: map[int]types.StatValue{6: {A: tetes, B: n}}}
}

// TestLeCompteurDeTirsSeLitSurLaValeurBDuComposant6 : le compteur de tirs est la valeur B du composant 6, nommee par les entrees au joueur
// de la ligne a l'instant de l'ecriture, posee sur l'horloge des paquets. Ne donnent rien : une ligne d'equipe, une ligne sans entree, un
// enregistrement sans le composant, une valeur negative et une manche apres la premiere.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire la valeur A ; lire les manches suivantes ; garder une valeur negative ; oublier l'origine.
func TestLeCompteurDeTirsSeLitSurLaValeurBDuComposant6(t *testing.T) {
	const origine = 7_000_000
	r := NewEntryResolver(
		[]types.StatborgEntry{entree(5, 1_000, 3), {Slot: 3, TS: 1_000_000, Kind: types.StatborgEntryTeam, ID: 0}},
		// plages sur l horloge des paquets : A jusqu a 50 s du film, soit 57 s des paquets
		[]types.RosterListing{plage(xuidA, 3, 0, 57_000), plage(xuidB, 3, 57_000, 0)}, origine)
	recs := []types.StatRecord{
		tirs(10, 0, 20_000, 1, 23), tirs(6, 0, 20_000, 1, 99), tirs(12, 0, 20_000, 1, 99), rec(10, 0, 30_000),
		tirs(10, 0, 40_000, 2, -5), tirs(10, 0, 45_000, 2, 181), tirs(10, 0, 60_000, 0, 12), tirs(10, 1, 70_000, 1, 40),
	}
	got := r.ShotsFiredWrites(recs)
	wantA := []ShotsFiredWrite{{US: origine + 20_000_000, Shots: 23}, {US: origine + 45_000_000, Shots: 181}}
	wantB := []ShotsFiredWrite{{US: origine + 60_000_000, Shots: 12}}
	if len(got) != 2 || !slices.Equal(got["1001"], wantA) || !slices.Equal(got["1002"], wantB) {
		t.Errorf("ecritures %+v : attendu A %+v et B %+v", got, wantA, wantB)
	}
}
