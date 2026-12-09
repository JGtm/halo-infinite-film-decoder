package replay

// Position tenue d'un tireur immobile (reprise 6) : un bipède n'écrit un enregistrement de position
// que lorsqu'elle change ; un tir tiré au-delà de la tolérance de l'échantillon le plus proche se
// pose sur la position tenue quand les deux échantillons qui l'encadrent portent les mêmes quanta.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// immobileA fabrique un échantillon de position portant ses quanta, comme le film les écrit.
func immobileA(slot uint32, tUS uint64, q [3]uint32) grammar.BipedPosition {
	p := posAt(slot, tUS, 19.5, 10, 0)
	p.Q = q
	return p
}

// TestBuildShots_TireurImmobileTientSaPosition : le tir tombe à 134 ms de l'échantillon le plus
// proche, entre deux échantillons de mêmes quanta. Il se pose sur cette position tenue, par son unité.
func TestBuildShots_TireurImmobileTientSaPosition(t *testing.T) {
	q := [3]uint32{98590, 132097, 16529}
	pos := []grammar.BipedPosition{immobileA(512, 1_000_000, q), immobileA(512, 1_300_000, q)}
	e := fireAt(1_134_000, 0, 0)
	e.Unit = grammar.UnitRef{Present: true, Slot: 512, Gen: 1}
	shots, _, cov := buildShots(indexBySlot(pos), []grammar.FireEvent{e}, grilleDeTest,
		occupantsPlats(map[uint32]int{512: 0}), nouveauViseur(pos, nil, nil))
	if !cov.Balanced() || len(shots) != 1 {
		t.Fatalf("tirs = %d, couverture %+v ; attendu 1 rattaché", len(shots), cov)
	}
	if shots[0].Slot != 512 || shots[0].X != 19.5 || shots[0].Y != 10 {
		t.Errorf("tir = %+v, attendu le slot 512 à la position tenue (19,5 ; 10)", shots[0])
	}
}

// TestBuildShots_TireurImmobileParLePontTientSaPosition : même cas, l unité nommée et le tireur aussi, par le
// pont slot -> joueur : la porte du slot accepte aussi la position tenue.
func TestBuildShots_TireurImmobileParLePontTientSaPosition(t *testing.T) {
	q := [3]uint32{98590, 132097, 16529}
	pos := []grammar.BipedPosition{immobileA(512, 1_000_000, q), immobileA(512, 1_300_000, q)}
	e := surUnite(fireAt(1_134_000, 4, 0), 512)
	shots, _, cov := buildShots(indexBySlot(pos), []grammar.FireEvent{e}, grilleDeTest,
		occupantsPlats(map[uint32]int{512: 4}), nouveauViseur(pos, nil, nil))
	if !cov.Balanced() || len(shots) != 1 || shots[0].Slot != 512 {
		t.Fatalf("tirs = %+v, couverture %+v ; attendu 1 tir sur le slot 512", shots, cov)
	}
}

// TestBuildShots_TireurEnMouvementResteHorsFenetre : au-delà de la tolérance, des échantillons qui
// diffèrent ne tiennent aucune position ; le tir reste écarté, comme avant.
func TestBuildShots_TireurEnMouvementResteHorsFenetre(t *testing.T) {
	pos := []grammar.BipedPosition{
		immobileA(512, 1_000_000, [3]uint32{1, 2, 3}),
		immobileA(512, 1_300_000, [3]uint32{1, 2, 4}),
	}
	e := fireAt(1_134_000, 0, 0)
	e.Unit = grammar.UnitRef{Present: true, Slot: 512, Gen: 1}
	shots, _, cov := buildShots(indexBySlot(pos), []grammar.FireEvent{e}, grilleDeTest,
		occupantsPlats(map[uint32]int{512: 0}), nouveauViseur(pos, nil, nil))
	if len(shots) != 0 || !cov.Balanced() {
		t.Fatalf("tirs = %d, couverture %+v ; attendu aucun, équilibrée", len(shots), cov)
	}
}

// at fabrique un échantillon de position en mouvement au seul instant qui nous intéresse : ses quanta
// changent, donc aucune position n'est tenue ([slotTrack.posee]). Les aides `posAt` (shots_test.go) et
// `tracksOf` (lives_test.go) sont réutilisées telles quelles.
func at(slot uint32, tUS uint64) grammar.BipedPosition {
	p := posAt(slot, tUS, 0, 0, 0)
	p.Q = [3]uint32{uint32(tUS / 1000), 0, 0}
	return p
}
