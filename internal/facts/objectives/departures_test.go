package objectives

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// recDrapeau est l'enregistrement d'un joueur de Capture du drapeau : captures (21 A), prises (22 A),
// retours (23 A) et securisations (23 B).
func recDrapeau(ms, slot int, captures, prises, retours, securisations int64) types.StatRecord {
	return types.StatRecord{TimeMS: ms, Slot: slot, Comps: map[int]types.StatValue{
		21: {A: captures}, 22: {A: prises}, 23: {A: retours, B: securisations},
	}}
}

// recVide est le dernier enregistrement d'un joueur qui part : chaque composant a 0/0.
func recVide(ms, slot int) types.StatRecord {
	return types.StatRecord{TimeMS: ms, Slot: slot, Comps: map[int]types.StatValue{
		modeScoreComp: {}, coreKillsComp: {}, coreAssistsComp: {}, 21: {},
	}}
}

func instantsParStat(evs []NamedEvent, slot int) map[string][]int {
	out := map[string][]int{}
	for _, e := range evs {
		if e.Slot == slot {
			out[e.Stat] = append(out[e.Stat], e.TimeMS)
		}
	}
	return out
}

// TestDepartGardeCeQuiNAEteFaitQuUneFois : un joueur qui a capture, pris et rendu une fois, et dont le
// film vide l'entite a son depart, garde les trois.
func TestDepartGardeCeQuiNAEteFaitQuUneFois(t *testing.T) {
	recs := []types.StatRecord{
		recDrapeau(1000, 24, 0, 0, 0, 0),
		recDrapeau(127315, 24, 0, 1, 0, 0),
		recDrapeau(127381, 24, 0, 1, 0, 1),
		recDrapeau(127766, 24, 1, 1, 0, 1),
		recDrapeau(177348, 24, 1, 1, 1, 1),
		recVide(449490, 24),
	}
	want := map[string][]int{
		StatFlagGrabs: {127315}, StatFlagSecures: {127381}, StatFlagCaptures: {127766}, StatFlagReturns: {177348},
	}
	if got := instantsParStat(NamedEventsFrom(recs, ObjectiveTypeFlag, nil), 24); !reflect.DeepEqual(got, want) {
		t.Errorf("evenements du partant = %v, attendu %v", got, want)
	}
}

// TestSiegeRepartGardeLeZero : quand un remplacant reprend le siege et compte, le zero est le depart de
// son compte et les deux occupants gardent leurs evenements.
func TestSiegeRepartGardeLeZero(t *testing.T) {
	ligne := func(ms int, frags, prises int64) types.StatRecord {
		return types.StatRecord{TimeMS: ms, Slot: 14, Comps: map[int]types.StatValue{
			coreKillsComp: {A: frags}, 22: {A: prises},
		}}
	}
	recs := []types.StatRecord{ligne(1000, 0, 0), ligne(5000, 2, 1), ligne(9000, 0, 0), ligne(20000, 0, 1), ligne(30000, 1, 1)}
	want := []int{5000, 20000}
	if got := instantsParStat(NamedEventsFrom(recs, ObjectiveTypeFlag, nil), 14)[StatFlagGrabs]; !reflect.DeepEqual(got, want) {
		t.Errorf("prises du siege = %v, attendu %v", got, want)
	}
}
