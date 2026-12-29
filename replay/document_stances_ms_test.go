package replay

// document_stances_ms_test.go — les bornes à la milliseconde du sprint et de l'escalade : l'instant du
// paquet de la lecture qui a changé l'état, sur l'axe de `fullRate.t` ; une borne qu'aucune lecture ne date
// reste absente. Origine 0, une frame par seconde.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Un sprint changé au milieu d'une frame porte l'instant de son paquet ; les frames ne bougent pas.
func TestLeSprintPorteLInstantDuPaquet(t *testing.T) {
	out, _ := buildStances(stEntrees(
		[]types.MovementStateRead{
			stLecture(7, types.MovementSprint, 2_345_678, true),
			stLecture(7, types.MovementSprint, 5_100_000, false),
		},
		[]Track{stTrack(7, 0, 20)},
	))
	if len(out) != 1 {
		t.Fatalf("%d intervalles, attendu 1: %+v", len(out), out)
	}
	s := out[0]
	if s.Kind != types.MovementSprint || s.T0 != 2 || s.T1 != 5 {
		t.Fatalf("intervalle %+v, attendu sprint [2, 5]", s)
	}
	if s.Ms0 == nil || *s.Ms0 != 2345 || s.Ms1 == nil || *s.Ms1 != 5100 {
		t.Fatalf("bornes %v, %v, attendu 2345 et 5100", s.Ms0, s.Ms1)
	}
}

// L'escalade se lit par le même chemin et porte les mêmes instants.
func TestLEscaladePorteLInstantDuPaquet(t *testing.T) {
	out, _ := buildStances(stEntrees(
		[]types.MovementStateRead{
			stLecture(4, types.MovementClamber, 3_250_000, true),
			stLecture(4, types.MovementClamber, 3_900_000, false),
		},
		[]Track{stTrack(4, 0, 20)},
	))
	if len(out) != 1 || out[0].Ms0 == nil || *out[0].Ms0 != 3250 || out[0].Ms1 == nil || *out[0].Ms1 != 3900 {
		t.Fatalf("escalade %+v, attendu 3250 à 3900", out)
	}
}

// Un sprint qu'aucune lecture ne ferme finit avec la vie : pas de Ms1.
func TestLeSprintFermeParLaVieNaPasDeMs1(t *testing.T) {
	out, _ := buildStances(stEntrees(
		[]types.MovementStateRead{stLecture(3, types.MovementSprint, 1_500_000, true)},
		[]Track{stTrack(3, 0, 9)},
	))
	if len(out) != 1 || out[0].T1 != 9 {
		t.Fatalf("intervalle %+v, attendu une fin à la frame 9", out)
	}
	if out[0].Ms0 == nil || *out[0].Ms0 != 1500 || out[0].Ms1 != nil {
		t.Fatalf("bornes %v, %v, attendu 1500 et nil", out[0].Ms0, out[0].Ms1)
	}
}

// Un sprint commencé avant la vie publiée débute à sa première frame, que rien ne date : pas de Ms0.
func TestLeSprintBorneALaVieNaPasDeMs0(t *testing.T) {
	out, _ := buildStances(stEntrees(
		[]types.MovementStateRead{
			stLecture(6, types.MovementSprint, 1_000_000, true),
			stLecture(6, types.MovementSprint, 5_700_000, false),
		},
		[]Track{stTrack(6, 3, 20)},
	))
	if len(out) != 1 || out[0].T0 != 3 || out[0].T1 != 5 {
		t.Fatalf("intervalle %+v, attendu sprint [3, 5]", out)
	}
	if out[0].Ms0 != nil || out[0].Ms1 == nil || *out[0].Ms1 != 5700 {
		t.Fatalf("bornes %v, %v, attendu nil et 5700", out[0].Ms0, out[0].Ms1)
	}
}

// L'accroupi lu dans les états de mouvement reste daté à la frame.
func TestLAccroupiLuResteALaFrame(t *testing.T) {
	out, _ := buildStances(stEntrees(
		[]types.MovementStateRead{
			stLecture(7, types.MovementCrouch, 2_345_678, true),
			stLecture(7, types.MovementCrouch, 5_100_000, false),
		},
		[]Track{stTrack(7, 0, 20)},
	))
	if len(out) != 1 || out[0].Ms0 != nil || out[0].Ms1 != nil {
		t.Fatalf("accroupi %+v, attendu sans milliseconde", out)
	}
}
