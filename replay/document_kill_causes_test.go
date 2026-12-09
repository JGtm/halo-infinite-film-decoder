package replay

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// causesDeTest : deux causes dont une seule a un tueur qui porte une piste publiée.
func causesDeTest() []KillCause {
	return []KillCause{
		{FeedMs: 1_000, Killer: "A", Victim: "B", Class: "weapon", Category: "Headshot"},
		{FeedMs: 2_000, Killer: "Z", Class: "environment"},
	}
}

// TestKillCausesSuiventLesPistesPubliees : une cause dont le tueur n'a aucune piste publiée ne
// rencontrerait aucune ligne du fil à décorer ; elle n'entre pas dans le document.
func TestKillCausesSuiventLesPistesPubliees(t *testing.T) {
	out := keepKillCausesOfPublishedTracks(context.Background(), causesDeTest(), []Track{{XUID: "A"}}, nil)
	if len(out) != 1 || out[0].Killer != "A" || out[0].Category != "Headshot" {
		t.Fatalf("causes publiées = %+v, attendu la seule cause du tueur A", out)
	}
	// Un xuid nul du pont ne nomme personne : la piste sans nom lu ne porte aucune cause.
	out = keepKillCausesOfPublishedTracks(context.Background(), causesDeTest(), []Track{{Slot: 536}}, map[uint32]uint64{536: 0})
	if out != nil {
		t.Fatalf("un xuid nul du pont ne nomme personne, obtenu %+v", out)
	}
}

// TestKillCausesAbsentesRendentNil : le champ est omitempty, un tableau vide non nil
// se sérialiserait quand même en `[]`.
func TestKillCausesAbsentesRendentNil(t *testing.T) {
	if out := keepKillCausesOfPublishedTracks(context.Background(), nil, []Track{{XUID: "A"}}, nil); out != nil {
		t.Fatalf("entrée vide : attendu nil, obtenu %+v", out)
	}
	if out := keepKillCausesOfPublishedTracks(context.Background(), causesDeTest(), nil, nil); out != nil {
		t.Fatalf("aucune piste : attendu nil, obtenu %+v", out)
	}
}

// TestKillCausesFormeJSON : la forme est celle que lit la scène 3D du contributeur.
func TestKillCausesFormeJSON(t *testing.T) {
	b, err := json.Marshal(KillCause{FeedMs: 5, Killer: "A", Victim: "B", Class: "weapon", Category: "Headshot"})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"feedMs":5,"killer":"A","victim":"B","class":"weapon","category":"Headshot"}`
	if string(b) != want {
		t.Fatalf("JSON = %s, attendu %s", b, want)
	}
	b, _ = json.Marshal(KillCause{FeedMs: 5, Killer: "A", Class: "unknown"})
	if strings.Contains(string(b), "victim") || strings.Contains(string(b), "category") {
		t.Fatalf("victime et catégorie vides doivent être omises : %s", b)
	}
}

// TestKillCausesDansLeDocument : un appelant qui ne fournit pas de causes garde exactement la
// sortie d'avant (aucune clé `killCauses`, document identique) ; un appelant qui en fournit les
// voit publiées, filtrées sur les pistes.
func TestKillCausesDansLeDocument(t *testing.T) {
	in := []grammar.BipedPosition{
		pos(512, 10_000, 1, 1, 0.5),
		pos(512, 10_100, 2, 2, 0.5),
	}
	build := func(opt Options) ReplayDocument {
		opt.FrameIntervalMS = 100
		return BuildFromPositions(context.Background(), "film-synthetique", "halo_infinite", in, nil, opt)
	}
	sans := build(Options{})
	if sans.KillCauses != nil {
		t.Fatalf("sans causes fournies : %+v", sans.KillCauses)
	}
	raw, err := json.Marshal(sans)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"killCauses":[`) {
		t.Fatal("le tableau killCauses ne doit pas apparaître quand l'appelant ne fournit rien")
	}
	// Des causes dont aucun tueur ne porte de piste : même sortie que sans causes.
	hors := build(Options{KillCauses: []KillCause{{FeedMs: 1, Killer: "inconnu", Class: "weapon"}}})
	rawHors, _ := json.Marshal(hors)
	if string(rawHors) != string(raw) {
		t.Fatal("des causes sans piste publiée changent le document")
	}
}
