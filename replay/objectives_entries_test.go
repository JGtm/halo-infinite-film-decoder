package replay

// objectives_entries_test.go — LES ACTIONS DU DRAPEAU NOMMEES PAR L'ENTREE DE LEUR ENTITE.
//
// MUTATIONS QUI DOIVENT LES FAIRE ROUGIR : laisser le pont l'emporter sur l'entree lue ; ne pas publier une action refusee par
// la garde d'effectif alors que l'entree la nomme ; toucher a un film qui n'est pas du Drapeau, ou sans entrees lues.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// optionsDActionsDuDrapeau pose un film de Drapeau : le slot 12 (ligne de l'identifiant 3, tenu par 7003) et le slot 14 (ligne
// sans entree) prennent le drapeau, et le script de mode dit le Drapeau.
func optionsDActionsDuDrapeau() Options {
	rec := func(ms, slot int, prises int64) types.StatRecord {
		return types.StatRecord{TimeMS: ms, Slot: slot, Comps: map[int]types.StatValue{22: {A: prises}}}
	}
	recs := []types.StatRecord{rec(1_000, 12, 0), rec(5_000, 12, 1), rec(1_000, 14, 0), rec(6_000, 14, 1)}
	return Options{
		Flag: FlagInput{Scanned: true, Records: recs, Scripts: []string{"arenaflagevents.lua"}},
		StatborgEntries: []types.StatborgEntry{
			{Slot: 3, Kind: types.StatborgEntryTeam, ID: 0}, {Slot: 4, Kind: types.StatborgEntryTeam, ID: 1},
			{Slot: 6, TS: 1_000_000, Kind: types.StatborgEntryPlayer, ID: 3},
		},
		StatborgEntryStats: types.StatborgEntryStats{Scanned: true},
		Presences: LecturesDePresence{
			ListingStats: types.RosterListingStats{Scanned: true},
			Listings:     []types.RosterListing{{XUID: 7003, Slot: 3}},
		},
	}
}

func prise(ms, slot int, xuid string) objectives.IdentifiedEvent {
	return objectives.IdentifiedEvent{
		NamedEvent: objectives.NamedEvent{TimeMS: ms, Slot: slot, Stat: objectives.StatFlagGrabs, Comp: 22, Side: "A"},
		XUID:       xuid,
	}
}

func joueursParInstant(evs []objectives.IdentifiedEvent) map[int]string {
	out := map[int]string{}
	for _, e := range evs {
		out[e.TimeMS] = e.XUID
	}
	return out
}

// TestLEntreeLuePrimeSurLePontEtLePontComplete : l'entree nomme le slot 12 (et l'emporte sur le pont) ; le slot 14, sans entree,
// garde le nom du pont.
func TestLEntreeLuePrimeSurLePontEtLePontComplete(t *testing.T) {
	opt := optionsDActionsDuDrapeau()
	opt.Objectives = []objectives.IdentifiedEvent{prise(5_000, 12, "1001"), prise(6_000, 14, "1002")}
	got := actionsParLEntree(opt)
	if j := joueursParInstant(got.evs); len(got.evs) != 2 || j[5_000] != "7003" || j[6_000] != "1002" || got.unnamed != 0 {
		t.Errorf("actions = %+v, unnamed %d", got.evs, got.unnamed)
	}
}

// TestLaGardeDEffectifNeTaitPasCeQueLEntreeNomme : quand l'appelant refuse le calque pour son effectif, les actions que l'entree
// nomme sont publiees et les autres comptees sans joueur.
func TestLaGardeDEffectifNeTaitPasCeQueLEntreeNomme(t *testing.T) {
	opt := optionsDActionsDuDrapeau()
	opt.ObjectivesRefused = 2
	got := actionsParLEntree(opt)
	if j := joueursParInstant(got.evs); len(got.evs) != 1 || j[5_000] != "7003" || got.unnamed != 1 || got.refused != 0 {
		t.Errorf("actions = %+v, unnamed %d, refused %d", got.evs, got.unnamed, got.refused)
	}
}

// TestSansDrapeauOuSansEntreesRienNeChange : un film d'un autre mode, ou dont les entrees ne se lisent pas, garde ce que
// l'appelant donne.
func TestSansDrapeauOuSansEntreesRienNeChange(t *testing.T) {
	autre := optionsDActionsDuDrapeau()
	autre.Flag.Scripts = []string{"autre.lua"}
	sans := optionsDActionsDuDrapeau()
	sans.StatborgEntries = nil
	for nom, opt := range map[string]Options{"autre mode": autre, "sans entrees": sans} {
		opt.ObjectivesRefused, opt.ObjectivesUnnamed = 2, 1
		got := actionsParLEntree(opt)
		if len(got.evs) != 0 || got.refused != 2 || got.unnamed != 1 {
			t.Errorf("%s : %+v", nom, got)
		}
	}
}
