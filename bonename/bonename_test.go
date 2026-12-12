package bonename

import "testing"

// TestLaTableNommeLesOsConnus : la table a ses 120 os, et les noms que la mesure a rendus pour la tête et le torse y sont.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : décaler un index ; perdre une ligne ; rendre un nom pour un index hors de la table.
func TestLaTableNommeLesOsConnus(t *testing.T) {
	if Len() != 120 {
		t.Fatalf("la table porte %d os, attendu 120", Len())
	}
	for index, attendu := range map[int]string{0: "b_pedestal", 19: "b_spine3", 24: "b_neck0", 26: "b_torso", 40: "b_backarmor", 61: "b_helmet", 119: "b_r_pinky3"} {
		if got, ok := Name(index); !ok || got != attendu {
			t.Errorf("os %d : %q (%v), attendu %q", index, got, ok, attendu)
		}
	}
	for _, index := range []int{-1, 120, 1023} {
		if got, ok := Name(index); ok || got != "" {
			t.Errorf("os %d hors de la table : %q (%v)", index, got, ok)
		}
	}
}

// TestChaqueOsAUnNomUnique : deux os ne portent pas le même nom.
func TestChaqueOsAUnNomUnique(t *testing.T) {
	vus := map[string]int{}
	for i, n := range noms {
		if j, deja := vus[n]; deja {
			t.Errorf("le nom %q est porté par les os %d et %d", n, j, i)
		}
		vus[n] = i
	}
}
