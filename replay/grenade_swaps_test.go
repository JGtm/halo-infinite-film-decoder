package replay

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Une sélection sans compteurs est un changement de grenade ; avec compteurs elle reste sur l'axe des
// grenades ; sans type nommé, avant l'origine ou sans vie publiée, elle est écartée.
func TestLesChangementsDeGrenadeSontLesSelectionsSeules(t *testing.T) {
	deltas := []types.InventoryDelta{
		{Slot: 3, TimestampUS: 900_000, SelRead: true, Sel: 1},
		{Slot: 3, TimestampUS: 1_250_000, SelRead: true, Sel: 1},
		{Slot: 3, TimestampUS: 1_400_000, Grenades: []uint32{1, 1, 0, 0}, SelRead: true, Sel: 1},
		{Slot: 3, TimestampUS: 1_500_000, SelRead: true, Sel: grammar.InventoryDeltaNoSel},
		{Slot: 9, TimestampUS: 1_600_000, SelRead: true, Sel: 1},
		{Slot: 3, TimestampUS: 1_700_000, SelRead: true, Sel: 0},
		{Slot: 3, TimestampUS: 1_800_000},
	}
	got := buildGrenadeSwaps(deltas, map[uint32]bool{3: true}, 1_000_000, 100_000)
	want := []GrenadeSwap{{T: 2, Ms: 250, Slot: 3, Gs: 1}, {T: 7, Ms: 700, Slot: 3, Gs: 0}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("changements %+v, attendu %+v", got, want)
	}
}
