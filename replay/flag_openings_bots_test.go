package replay

// flag_openings_bots_test.go — UNE PRISE DONT L'ENTREE DESIGNE LE SIEGE D'UN BOT.
//
// L'entree de l'entite du tableau des scores donne le siege moteur de la ligne ; les paquets de type 8 ne listent que
// les humains. Un bot qui tient ce siege est DECLARE par BOT_METADATA sous le meme index, avec ses intervalles de
// declaration : la prise se nomme par le bot que le film declare sur ce siege a son instant, et par lui seul.
//
// MUTATIONS QUI DOIVENT LES FAIRE ROUGIR : ne pas consulter les declarations ; nommer un bot quand deux se declarent sur
// le siege au meme instant ; preferer le bot a l'humain que les plages listent ; nommer un bot dont l'identifiant n'est
// pas lu.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// holder rend le joueur (xuid decimal, ou `bid(N.0)` d'un bot) que l'entree de l'entite `slot` nomme a `timeMS` dans la
// manche `round`, ou vide : la lecture de [flagEntryNames.holderEtSource] sans sa source, que seuls les tests demandent.
func (n *flagEntryNames) holder(slot, timeMS, round int) string {
	x, _ := n.holderEtSource(slot, timeMS, round)
	return x
}

// resolveurDuSiegeHuit : la ligne de l'entite 8 (slot de record 16) est celle du siege 8 depuis 1 s de film.
func resolveurDuSiegeHuit(plages []types.RosterListing) *objectives.EntryResolver {
	return objectives.NewEntryResolver(
		[]types.StatborgEntry{{Slot: 8, TS: 1_000_000, Kind: types.StatborgEntryPlayer, ID: 8}}, plages, 0)
}

// botsDuSiegeHuit : deux remplacants successifs sur le siege 8 (identifiants fictifs).
func botsDuSiegeHuit() []BotIdentity {
	return []BotIdentity{
		{FilmIndex: 8, BotID: 35, BotIDLu: true, Declarations: [][2]uint64{{500_000, 1_500_000}}},
		{FilmIndex: 8, BotID: 53, BotIDLu: true, Declarations: [][2]uint64{{2_000_000, 0}}},
		{FilmIndex: 10, BotID: 16, BotIDLu: true, Declarations: [][2]uint64{{0, 0}}},
	}
}

func TestUnePriseSurLeSiegeDUnBotSeNommeParSaDeclaration(t *testing.T) {
	names := &flagEntryNames{entries: resolveurDuSiegeHuit(nil), roundStartMS: map[int]int{0: 0},
		bots: botsParSiege(botsDuSiegeHuit())}
	evs := []objectives.NamedEvent{{TimeMS: 5_000, Slot: 16, Stat: objectives.StatFlagGrabs}}
	got := flagOpenings(evs, objectives.FlatRoundIdentity(nil), names)
	if len(got) != 1 || got[0].xuid != "bid(53.0)" || !got[0].byEntry || !got[0].byBotEntry {
		t.Fatalf("prise %+v, attendu bid(53.0), nommee par l'entree d'un bot", got)
	}
	// Avant sa declaration, le second bot ne tient pas le siege, et le premier ne le tient plus.
	if x := names.holder(16, 1_800, 0); x != "" {
		t.Errorf("entre deux declarations, prise nommee %q, attendu aucun nom", x)
	}
}

func TestDeuxBotsDeclaresSurLeSiegeNeNommentPersonne(t *testing.T) {
	bots := append(botsDuSiegeHuit(), BotIdentity{FilmIndex: 8, BotID: 77, BotIDLu: true,
		Declarations: [][2]uint64{{4_000_000, 6_000_000}}})
	names := &flagEntryNames{entries: resolveurDuSiegeHuit(nil), roundStartMS: map[int]int{0: 0},
		bots: botsParSiege(bots)}
	if x := names.holder(16, 5_000, 0); x != "" {
		t.Errorf("deux bots declares sur le siege a l'instant : prise nommee %q, attendu aucun nom", x)
	}
}

func TestLHumainListeSurLeSiegePrimeSurLeBot(t *testing.T) {
	plages := []types.RosterListing{{XUID: 7004, Slot: 8, FromUS: 0}}
	names := &flagEntryNames{entries: resolveurDuSiegeHuit(plages), roundStartMS: map[int]int{0: 0},
		bots: botsParSiege(botsDuSiegeHuit())}
	if x := names.holder(16, 5_000, 0); x != "7004" {
		t.Errorf("prise nommee %q, attendu l'humain liste 7004", x)
	}
}

func TestUnBotSansIdentifiantLuNeNommePasLaPrise(t *testing.T) {
	bots := []BotIdentity{{FilmIndex: 8, Declarations: [][2]uint64{{0, 0}}}}
	names := &flagEntryNames{entries: resolveurDuSiegeHuit(nil), roundStartMS: map[int]int{0: 0},
		bots: botsParSiege(bots)}
	if x := names.holder(16, 5_000, 0); x != "" {
		t.Errorf("bot sans identifiant lu : prise nommee %q, attendu aucun nom", x)
	}
}
