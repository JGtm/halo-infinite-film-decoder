package replay

import (
	"maps"
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// control_spans_test.go — LES COMMANDES D ARME TENUES PUBLIEES. Scenarios synthetiques : une frame dure 1000 µs, l origine est
// zero, la place 3 est occupee par la vie 513 (frames 0 a 10) puis la vie 514 (12 a 30).

// mainsDeTest met le pistolet a plasma dans l emplacement 0 du slot 513, le Rayon de Sentinelle dans son emplacement 1.
func mainsDeTest(slot uint32, _, arme int) (uint32, bool) {
	if slot != 513 {
		return 0, false
	}
	fam, ok := map[int]uint32{0: 0xc3542946, 1: 0xa0955e9e}[arme]
	return fam, ok
}

// Le mode alternatif se coupe aux vies et se tait dans un vehicule ; les autres commandes tenues restent aux postures.
// MUTATIONS : un genre des postures publie ici, la fin d une vie ignoree, le vehicule ignore : ROUGE.
func TestLeModeAlterneSePoseSurLesVies(t *testing.T) {
	in := entreeDesCommandes(holdDuGenre(types.ControlAltMode, 5_000, 20_000), holdDuGenre(types.MovementMoveCommand, 5_000, 8_000))
	got, cov := buildControlSpans(in, nil, mainsDeTest)
	want := []ControlSpan{
		{Kind: "altMode", Slot: 513, T0: 5, T1: 10, Ms0: 5, Ms1: 11},
		{Kind: "altMode", Slot: 514, T0: 12, T1: 20, Ms0: 12, Ms1: 20},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("intervalles %+v, attendu %+v", got, want)
	}
	if !maps.Equal(cov.Recorded, map[string]int{"altMode": 1}) || !maps.Equal(cov.Published, map[string]int{"altMode": 2}) {
		t.Errorf("couverture %+v", cov)
	}
	seat := 0
	in.vehicles = []VehicleTrack{{Slot: 700, T0: 0, T1: 30, Rides: []VehicleRide{{T0: 4, T1: 11, Slot: 513, Seat: &seat}}}}
	got, _ = buildControlSpans(in, nil, mainsDeTest)
	if len(got) != 1 || got[0].Slot != 514 {
		t.Errorf("en vehicule : %+v, attendu le seul intervalle du slot 514", got)
	}
}

// Seule la gachette principale d une arme a charge se publie ; un trou de lecture la coupe. MUTATIONS : une arme a tir continu
// admise, la main gauche ou le barillet admis, le trou comble : ROUGE.
func TestLaGachetteDUneArmeACharge(t *testing.T) {
	rafale := func(arme int) types.ContinuousFireBurst {
		return types.ContinuousFireBurst{FilmIndex: 3, Weapon: arme, StartUS: 2_000, EndUS: 9_000,
			StartBound: types.ContinuousFireBoundPressed, EndBound: types.ContinuousFireBoundReleased}
	}
	gauche, barillet, trouee := rafale(0), rafale(0), rafale(0)
	gauche.Hand, barillet.Barrel = 1, true
	trouee.Holes = []types.ContinuousFireHole{{StartUS: 4_000, EndUS: 7_000}}
	for _, c := range []struct {
		nom  string
		r    types.ContinuousFireBurst
		want [][2]int
	}{
		{"pistolet a plasma", rafale(0), [][2]int{{2, 9}}},
		{"rayon de sentinelle : ses rafales suffisent", rafale(1), nil},
		{"arme inconnue", rafale(2), nil},
		{"main gauche", gauche, nil},
		{"barillet", barillet, nil},
		{"trou de lecture", trouee, [][2]int{{2, 3}, {7, 9}}},
	} {
		got, cov := buildControlSpans(entreeDesCommandes(), []types.ContinuousFireBurst{c.r}, mainsDeTest)
		var bornes [][2]int
		for _, s := range got {
			if s.Kind != "trigger" || s.Slot != 513 {
				t.Errorf("%s : %+v", c.nom, s)
			}
			bornes = append(bornes, [2]int{s.T0, s.T1})
		}
		if !reflect.DeepEqual(bornes, c.want) || cov.Published["trigger"] != len(c.want) {
			t.Errorf("%s : %v, attendu %v (couverture %+v)", c.nom, bornes, c.want, cov)
		}
	}
}
