package replay

// flag_openings_test.go — QUI TIENT UNE PRISE DU DRAPEAU : le pont d'identite, complete par l'entree de l'entite, et la piste d'un
// bot rangee sous son `bid`.
//
// MUTATIONS QUI DOIVENT LES FAIRE ROUGIR : nommer par l'entree une prise que le pont nomme deja ; ne pas nommer par l'entree
// une prise que le pont laisse sans joueur ; ranger la piste d'un bot sous le joueur du slot ; ranger deux bots homonymes.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les identifiants de ces tests sont fictifs.
const (
	xuidPontFictif   = "1001"
	xuidEntreeFictif = 7002
)

func TestUnePriseSansPontSeNommeParLEntreeDeSonEntite(t *testing.T) {
	// Le pont ne nomme que le slot 12 ; le slot 16 est la ligne de l'identifiant 3, tenu par xuidEntreeFictif.
	// Le slot 12 est AUSSI une ligne nommee par les entrees, d'un autre joueur : le pont l'emporte.
	r := objectives.NewEntryResolver(
		[]types.StatborgEntry{
			{Slot: 8, TS: 1_000_000, Kind: types.StatborgEntryPlayer, ID: 3},
			{Slot: 6, TS: 1_000_000, Kind: types.StatborgEntryPlayer, ID: 4},
		},
		[]types.RosterListing{
			{XUID: xuidEntreeFictif, Slot: 3, FromUS: 0},
			{XUID: 9999, Slot: 4, FromUS: 0},
		}, 0)
	names := &flagEntryNames{entries: r, roundStartMS: map[int]int{0: 0}}
	evs := []objectives.NamedEvent{
		{TimeMS: 5_000, Slot: 12, Stat: objectives.StatFlagSteals},
		{TimeMS: 6_000, Slot: 16, Stat: objectives.StatFlagSteals},
	}
	identity := objectives.FlatRoundIdentity(map[int]string{12: xuidPontFictif})
	got := flagOpenings(evs, identity, names)
	if len(got) != 2 {
		t.Fatalf("%d prises, attendu 2 : %+v", len(got), got)
	}
	if got[0].slot != 12 || got[0].xuid != xuidPontFictif || got[0].byEntry {
		t.Errorf("prise nommee par le pont : %+v, attendu xuid %s sans l'entree", got[0], xuidPontFictif)
	}
	if got[1].slot != 16 || got[1].xuid != "7002" || !got[1].byEntry {
		t.Errorf("prise sans pont : %+v, attendu xuid 7002 par l'entree", got[1])
	}
	if sans := flagOpenings(evs, identity, nil); sans[1].xuid != "" || sans[1].byEntry {
		t.Errorf("sans entrees lues la prise reste sans joueur : %+v", sans[1])
	}
}

func TestLaPisteDUnBotSeRangeSousSonBid(t *testing.T) {
	roster := []RosterEntry{
		{Bot: true, Name: "343 Zero [bot]", Bid: "bid(14.0)"},
		{Bot: true, Name: "343 Homonyme [bot]", Bid: "bid(3.0)"},
		{Bot: true, Name: "343 Homonyme [bot]", Bid: "bid(4.0)"},
		{XUID: "55", Name: "joueur"},
	}
	botBid := botBidsByName(roster)
	if botBid["343 Zero [bot]"] != "bid(14.0)" || len(botBid) != 1 {
		t.Fatalf("table des bots %v : un seul bot a un nom unique", botBid)
	}
	pistes := []Track{
		{Slot: 600, Bot: "343 Zero [bot]"},
		{Slot: 601, Bot: "343 Homonyme [bot]"},
		{Slot: 602, XUID: "55"},
	}
	idx, _ := tracksByXUID(pistes, map[uint32]uint64{600: 55}, nil, botBid, nil)
	if len(idx["bid(14.0)"]) != 1 || idx["bid(14.0)"][0].Slot != 600 {
		t.Errorf("la piste du bot se range sous son bid : %v", idx)
	}
	if len(idx["55"]) != 1 || idx["55"][0].Slot != 602 {
		t.Errorf("la piste du bot ne se prete pas au joueur du slot : %v", idx["55"])
	}
}

// Un portage dont le porteur est un bot arrive en cours de match n'est plus ecarte faute de piste.
func TestUnPortageDeBotNEstPlusEcarteFauteDePiste(t *testing.T) {
	bot := flagTestTrack(5, "", 0, 99, 2, 2)
	bot.Bot = "343 Zero [bot]"
	scan := FlagCarryScan{
		Scanned: true, Signals: flagTestSignals(),
		Events:   []objectives.NamedEvent{{TimeMS: 1000, Slot: 12, Stat: objectives.StatFlagSteals}},
		Identity: objectives.FlatRoundIdentity(map[int]string{12: "bid(14.0)"}),
		Spawns:   flagInvariantSpawns(),
	}
	ctx := flagTestCtx([]Track{bot}, nil, 100)
	if _, cov := buildFlagCarries(scan, ctx); cov.NoTrack != 1 || cov.Carries != 0 {
		t.Fatalf("sans table des bots : couverture %+v, attendu un portage ecarte faute de piste", *cov)
	}
	ctx.botBid = map[string]string{"343 Zero [bot]": "bid(14.0)"}
	carries, cov := buildFlagCarries(scan, ctx)
	if cov.NoTrack != 0 || cov.Carries != 1 {
		t.Errorf("avec la table des bots : couverture %+v, attendu un portage publie", *cov)
	}
	var porteurs int
	for _, f := range carries {
		for _, s := range f.Spans {
			if flagStateCarrying(s.State) && s.XUID != nil && *s.XUID == "bid(14.0)" {
				porteurs++
			}
		}
	}
	if porteurs == 0 {
		t.Error("le bot n'est le porteur d'aucun intervalle publie")
	}
}

func TestLEquipeDUnBotEntreDansLaTableDuCalqueSousSonBid(t *testing.T) {
	deux, aucune := 1, -1
	roster := []RosterEntry{
		{Bot: true, Bid: "bid(14.0)", Team: &deux},
		{Bot: true, Bid: "bid(15.0)", Team: &aucune},
		{Bot: true, Bid: "bid(16.0)"},
		{XUID: "55", Team: &deux},
	}
	got := equipesDesBots(map[string]int{"55": 0}, roster)
	if len(got) != 2 || got["55"] != 0 || got["bid(14.0)"] != 1 {
		t.Errorf("table %v : l'humain garde son equipe, le bot a equipe lue entre sous son bid, les autres n'entrent pas", got)
	}
	if equipesDesBots(nil, roster[1:3]) != nil {
		t.Error("sans equipe lue, la table reste vide")
	}
}
