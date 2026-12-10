package replay

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// TestLesRechargementsSePosentSurLAxeEtSeComptent : un rechargement dans l axe est publie a sa frame, sous
// l index de joueur du message ; un message sans index, avant l origine ou apres la derniere frame est ecarte
// et compte ; l identite de la couverture tient. MUTATIONS : une borne d axe decalee, un message sans joueur
// publie, une cause ecartee non comptee -> ROUGE.
func TestLesRechargementsSePosentSurLAxeEtSeComptent(t *testing.T) {
	axe := axeDeFrames{origin: 1_000_000, step: 40_000, frames: 100}
	st := types.ReloadStats{Frames: 50, Closed: 40, Stopped: 10, Messages: 6, Copies: 3}
	in := []types.ReloadRead{
		{TimestampUS: 1_000_000 + 40_000*7, Player: 5},
		{TimestampUS: 1_000_000 + 40_000*7 + 39_999, Player: 2, Copies: 2},
		{TimestampUS: 1_000_000 + 40_000*3, Player: types.ReloadNoPlayer},
		{TimestampUS: 999_999, Player: 1},
		{TimestampUS: 1_000_000 + 40_000*100, Player: 1},
		{TimestampUS: 1_000_000 + 40_000*99, Player: 31, Copies: 1},
	}
	got, cov := buildReloads(in, st, axe, sansPiste)
	want := []Reload{{T: 7, Place: 2, Ms: 319, Copies: 2}, {T: 7, Place: 5, Ms: 280}, {T: 99, Place: 31, Ms: 3960, Copies: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rechargements %+v, attendu %+v", got, want)
	}
	wantCov := ReloadCoverage{Frames: 50, ClosedFrames: 40, StoppedFrames: 10, Read: 9, Copies: 3, WithoutPlayer: 1,
		BeforeOrigin: 1, AfterEnd: 1, Published: 3}
	if cov != wantCov {
		t.Errorf("couverture %+v, attendu %+v", cov, wantCov)
	}
	if cov.Read != cov.Copies+cov.WithoutPlayer+cov.BeforeOrigin+cov.AfterEnd+cov.Published {
		t.Errorf("l identite de la couverture ne tient pas : %+v", cov)
	}
}

// TestLesRechargementsFontLAllerRetourDesFaits : les comptes du canal et chaque rechargement (horodatage,
// index de joueur dont l absent) se relisent a l identique ; une liste vide se relit nil.
func TestLesRechargementsFontLAllerRetourDesFaits(t *testing.T) {
	cas := []struct {
		rs []types.ReloadRead
		st types.ReloadStats
	}{
		{nil, types.ReloadStats{}},
		{nil, types.ReloadStats{Frames: 3, Closed: 3}},
		{[]types.ReloadRead{
			{TimestampUS: 4_517_903_000, Player: 4, Copies: 1, Unit: 12, HasUnit: true}, {TimestampUS: 4_517_903_000, Player: 31},
			{TimestampUS: 4_517_950_000, Player: 2, Copies: 3, Unit: 0, HasUnit: true},
			{TimestampUS: 4_517_999_000, Player: types.ReloadNoPlayer, Copies: 7},
		}, types.ReloadStats{Frames: 9000, Closed: 8990, Stopped: 10, Messages: 4, Copies: 4}},
	}
	for _, c := range cas {
		w := &gwriter{}
		encodeRechargements(w, c.rs, c.st)
		r := &greader{b: w.b}
		rs, st := decodeRechargements(r)
		if r.err != nil || r.off != len(r.b) {
			t.Fatalf("relecture invalide : err %v, %d/%d octets", r.err, r.off, len(r.b))
		}
		if !reflect.DeepEqual(rs, c.rs) || st != c.st {
			t.Errorf("relu %+v %+v, attendu %+v %+v", rs, st, c.rs, c.st)
		}
	}
}

// TestLAuteurDUnRechargementEstLOccupantDeLaPisteDeSonUnite : la même règle que les gestes. L index que le message écrit n est pas
// toujours le `filmIndex` de l auteur ; l unité de l en-tête désigne la piste, et l auteur est son occupant à la frame du
// rechargement. Un rechargement dont l index diffère est réaffecté et compté ; sans unité, sans piste à cette frame ou sur une piste
// de bot, l index du message reste ; un message sans joueur reste écarté.
// MUTATIONS : l index du message toujours gardé, le compte posé sur un rechargement inchangé, la réaffectation d une piste de bot -> ROUGE.
func TestLAuteurDUnRechargementEstLOccupantDeLaPisteDeSonUnite(t *testing.T) {
	axe := axeDeFrames{origin: 1_000_000, step: 40_000, frames: 100}
	at := func(frame int) uint64 { return 1_000_000 + 40_000*uint64(frame) } //nolint:gosec // frame de test
	tracks := []Track{
		{Slot: 3 + decalageDesSlotsDUnite, XUID: "111", StartFrame: 0, EndFrame: 50},
		{Slot: 4 + decalageDesSlotsDUnite, XUID: "222", StartFrame: 0, EndFrame: 50},
		{Slot: 5 + decalageDesSlotsDUnite, XUID: "", StartFrame: 0, EndFrame: 50}, // un bot
	}
	roster := []RosterEntry{{XUID: "111", FilmIndex: 9}, {XUID: "222", FilmIndex: 4}}
	in := []types.ReloadRead{
		{TimestampUS: at(10), Player: 5, Unit: 3, HasUnit: true},                    // index 5, occupant d index 9
		{TimestampUS: at(11), Player: 4, Unit: 4, HasUnit: true, Copies: 1},         // d accord
		{TimestampUS: at(12), Player: 2, Unit: 5, HasUnit: true},                    // piste de bot : index gardé
		{TimestampUS: at(13), Player: 2, Unit: 99, HasUnit: true},                   // aucune piste : index gardé
		{TimestampUS: at(14), Player: 2},                                            // pas d unité : index gardé
		{TimestampUS: at(55), Player: 2, Unit: 3, HasUnit: true},                    // hors des frames de la piste
		{TimestampUS: at(15), Player: types.ReloadNoPlayer, Unit: 3, HasUnit: true}, // écarté
	}
	got, cov := buildReloads(in, types.ReloadStats{Frames: 1}, axe, auteurDeLUnite(tracks, roster))
	want := []Reload{
		{T: 10, Ms: 400, Place: 9}, {T: 11, Ms: 440, Place: 4, Copies: 1}, {T: 12, Ms: 480, Place: 2},
		{T: 13, Ms: 520, Place: 2}, {T: 14, Ms: 560, Place: 2}, {T: 55, Ms: 2200, Place: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rechargements %+v, attendu %+v", got, want)
	}
	if cov.Reassigned != 1 || cov.Published != 6 || cov.WithoutPlayer != 1 {
		t.Errorf("couverture %+v : attendu 1 réaffecté, 6 publiés, 1 sans joueur", cov)
	}
}
