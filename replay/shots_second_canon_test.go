package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// TestLeSecondCanonSePublieSurLeTir : le canon lu sort sur `shots[].secondBarrel`, et `charged` n en depend pas.
//
// MUTATION QUI DOIT LE FAIRE ROUGIR : ne pas poser le canon sur le tir publie.
func TestLeSecondCanonSePublieSurLeTir(t *testing.T) {
	var pos []grammar.BipedPosition
	for i := range uint64(20) {
		pos = append(pos, posAt(10, 1_000_000+i*50_000, 1, 1, 90))
	}
	second := surUnite(fireAt(1_200_000, 3, 90), 10)
	second.SecondBarrel = true
	events := []grammar.FireEvent{second, surUnite(fireAt(1_300_000, 3, 90), 10)}
	shots, _, _ := buildShots(indexBySlot(pos), events, grilleDeTest, occupantsPlats(map[uint32]int{10: 3}), nouveauViseur(pos, nil, nil))
	if len(shots) != 2 || !shots[0].SecondBarrel || shots[1].SecondBarrel || shots[0].Charged {
		t.Fatalf("tirs %+v, attendu le second canon sur le premier seul", shots)
	}
}
