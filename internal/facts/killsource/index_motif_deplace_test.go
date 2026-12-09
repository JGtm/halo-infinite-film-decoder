package killsource

// index_motif_deplace_test.go — temoin de index_motif_deplace.go : un joueur que la replication
// fait passer d un index a un autre garde son index final.
//
// Mutations qui doivent le faire rougir : accepter un index qui revient (retirer le test
// `vus[suite[i]]`), ou garder le premier index au lieu du dernier.

import "testing"

func TestUnDeplacementGardeLIndexFinal(t *testing.T) {
	for _, cas := range []struct {
		nom   string
		suite []int
		final int
		ok    bool
	}{
		{"deux deplacements, une plage par index", []int{26, 4, 4, 4, 28, 28, 28}, 28, true},
		{"un deplacement", []int{4, 27, 27, 27}, 27, true},
		{"un seul index", []int{9, 9}, 9, true},
		{"un index qui revient est un desaccord", []int{4, 27, 4}, 0, false},
		{"aucune lecture", nil, 0, false},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			final, ok := indexFinalDUnDeplacement(cas.suite)
			if ok != cas.ok || (ok && final != cas.final) {
				t.Errorf("indexFinalDUnDeplacement(%v) = %d, %v ; attendu %d, %v",
					cas.suite, final, ok, cas.final, cas.ok)
			}
		})
	}
}
