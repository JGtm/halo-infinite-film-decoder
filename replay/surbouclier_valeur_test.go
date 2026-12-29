package replay

// surbouclier_valeur_test.go — la valeur du surbouclier pendant son épisode (`equipmentEpisodes[].q`) : des
// paires [frame, quantum brut i5], une à T0 et une à chaque frame où le quantum change.

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

func TestLeSurbouclierPorteSaValeur(t *testing.T) {
	cas := []struct {
		nom      string
		debut    int
		lectures [][2]int
		t0, t1   int
		q        [][2]int
	}{
		{"baisse par paliers puis retour au plein", 0,
			[][2]int{{3, 60}, {10, 224}, {14, 224}, {20, 190}, {30, 128}, {40, 64}},
			10, 40, [][2]int{{10, 224}, {20, 190}, {30, 128}}},
		{"ouvert à la fin de la vie", 0, [][2]int{{20, 200}, {35, 160}},
			20, 100, [][2]int{{20, 200}, {35, 160}}},
		{"ouvert avant la vie : la valeur tenue est redatée à T0", 10, [][2]int{{2, 224}, {5, 180}, {20, 150}, {30, 60}},
			10, 30, [][2]int{{10, 180}, {20, 150}}},
		{"rechargé à la valeur tenue à T0", 10, [][2]int{{5, 180}, {20, 150}, {25, 180}, {30, 60}},
			10, 30, [][2]int{{10, 180}, {20, 150}, {25, 180}}},
		{"deux valeurs dans la même frame : la dernière", 0, [][2]int{{10, 224}, {20, 190}, {20, 180}, {40, 64}},
			10, 40, [][2]int{{10, 224}, {20, 180}}},
		{"retour à la valeur tenue dans la même frame : aucune paire", 0, [][2]int{{10, 224}, {20, 190}, {20, 224}, {40, 64}},
			10, 40, [][2]int{{10, 224}}},
	}
	for _, c := range cas {
		var pos []grammar.BipedPosition
		for _, l := range c.lectures {
			pos = append(pos, shieldPos(700, l[0], uint8(l[1])))
		}
		eps, _ := buildEquipmentEpisodes(pos, nil, eqOrigin, eqStep,
			[]Track{{Slot: 700, StartFrame: c.debut, EndFrame: 100}}, nil)
		if len(eps) != 1 || eps[0].T0 != c.t0 || eps[0].T1 != c.t1 || !reflect.DeepEqual(eps[0].Q, c.q) {
			t.Errorf("%s : %+v, attendu [%d, %d] q=%v", c.nom, eps, c.t0, c.t1, c.q)
		}
	}
}

func TestLeCamouflageNePortePasDeValeur(t *testing.T) {
	eps, _ := buildEquipmentEpisodes(nil, []types.CamoRead{
		camoRead(512, 10, grammar.CamoActiveQ), camoRead(512, 34, grammar.CamoInactiveQ),
	}, eqOrigin, eqStep, []Track{{Slot: 512, StartFrame: 0, EndFrame: 100}}, nil)
	if len(eps) != 1 || eps[0].Q != nil {
		t.Fatalf("un épisode de camouflage sans valeur attendu : %+v", eps)
	}
}
