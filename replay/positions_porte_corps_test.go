package replay

// positions_porte_corps_test.go : LES CORPS SANS POSITION se comptent.
//
// Un corps dont le film ecrit la creation et qu'aucune position ne suit n'a pas de vie publiee : il se compte
// dans `coverage.tracks.bodiesWithoutPosition` au lieu de disparaitre.
//
// MUTATION : compter les slots qui ont une position au lieu de ceux qui n'en ont pas - ROUGE.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

func TestCorpsSansPosition(t *testing.T) {
	creations := []grammar.BipedCreation{
		{Slot: 512, Generation: 1, TimestampUS: 10},
		{Slot: 513, Generation: 1, TimestampUS: 20},
		{Slot: 514, Generation: 1, TimestampUS: 30},
	}
	positions := []grammar.BipedPosition{{Slot: 512, TimestampUS: 11}, {Slot: 512, TimestampUS: 12}, {Slot: 514, TimestampUS: 31}}
	if got := corpsSansPosition(premieresCreations(creations), positions); got != 1 {
		t.Errorf("corps sans position = %d, attendu 1 (le slot 513)", got)
	}
	if got := corpsSansPosition(premieresCreations(creations), nil); got != 3 {
		t.Errorf("sans aucune position : %d, attendu 3", got)
	}
	if got := corpsSansPosition(nil, positions); got != 0 {
		t.Errorf("sans creation lue : %d, attendu 0", got)
	}
}

func TestPasserLaPorte_CompteLesCorpsSansPosition(t *testing.T) {
	creations := []grammar.BipedCreation{
		{Slot: 512, Generation: 1, TimestampUS: 10},
		{Slot: 513, Generation: 1, TimestampUS: 20},
	}
	positions := []grammar.BipedPosition{{Slot: 512, TimestampUS: 11, HasWorld: true}}
	_, _, cov := passerLaPorteDesPositions(positions, creations, grammar.PlayerEntityScan{}, nil)
	if cov.CorpsSansPosition != 1 {
		t.Errorf("CorpsSansPosition = %d, attendu 1", cov.CorpsSansPosition)
	}
}
