package replay

// document_object_knockbacks_test.go — les poussées d'objets qui ne sont pas des joueurs sont publiées,
// comptées, et portées par le fichier de faits.

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Toute poussée d'objet après l'origine est publiée avec son handle, son auteur (si sa piste est publiée)
// et son mot d'effet ; celle d'avant l'origine est comptée, jamais perdue en silence.
func TestPousseesDObjetsSontPubliees(t *testing.T) {
	const origin, step = 1_000_000, 100_000
	tracks := []Track{{Slot: 513}}
	evts := []grammar.ObjectKnockback{
		{TimestampUS: 500_000, Object: types.LifeKey{Slot: 900, Gen: 1}},
		{TimestampUS: 2_000_000, Object: types.LifeKey{Slot: 900, Gen: 1}, Author: types.LifeKey{Slot: 513}, HasAuthor: true,
			Effect: 0x928b27b8, HasEffect: true},
		{TimestampUS: 3_000_000, Object: types.LifeKey{Slot: 901}, Author: types.LifeKey{Slot: 777}, HasAuthor: true},
	}
	var cov KnockbackCoverage
	out := buildObjectKnockbacks(evts, tracks, origin, step, &cov)
	if cov.Objects != 2 || cov.ObjectsBeforeOrigin != 1 {
		t.Fatalf("couverture %+v", cov)
	}
	if len(out) != 2 || out[0].T != 10 || out[0].Object != 900 || out[0].Gen != 1 || out[0].By == nil || *out[0].By != 513 ||
		out[0].Effect != "928b27b8" || out[1].By != nil || out[1].Effect != "" {
		t.Errorf("publiées %+v", out)
	}
}

// Le fichier de faits porte les poussées d'objets telles qu'elles ont été lues.
func TestPousseesDObjetsAllerRetourDesFaits(t *testing.T) {
	in := []grammar.ObjectKnockback{
		{TimestampUS: 2_000_000, Object: types.LifeKey{Slot: 900, Gen: 1}, Author: types.LifeKey{Slot: 513, Gen: 2}, HasAuthor: true,
			Effect: 0x928b27b8, HasEffect: true},
		{TimestampUS: 3_500_000, Object: types.LifeKey{Slot: 901}},
	}
	w := &gwriter{}
	encodePousseesDObjets(w, in)
	r := &greader{b: w.b}
	got := decodePousseesDObjets(r)
	if r.err != nil || !reflect.DeepEqual(in, got) {
		t.Fatalf("aller-retour : err %v, relu %+v", r.err, got)
	}
	w = &gwriter{}
	encodePousseesDObjets(w, nil)
	if got := decodePousseesDObjets(&greader{b: w.b}); got != nil {
		t.Errorf("une liste vide se relit %+v, nil attendu", got)
	}
}
