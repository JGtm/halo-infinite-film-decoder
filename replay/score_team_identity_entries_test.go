package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// score_team_identity_entries_test.go — LA PREUVE PAR LECTURE : le numero d'equipe que l'entree de chaque ligne d'equipe
// du tableau porte. Le gabarit est un match a egalite de score ET de frags : (a), (a0) et (b) se taisent toutes, et seul
// le film dit quel camp est derriere chaque slot. Enregistrements et entrees CONSTRUITS, aucun identifiant reel.

// tiedRecords : slots 6 et 8 a 2-2 au score et 5-5 aux frags, deux joueurs par camp aux memes totaux.
func tiedRecords() []types.StatRecord {
	var recs []types.StatRecord
	recs = append(recs, modeRamp(6, 0, 2_000, 1_000, 1, 2)...)
	recs = append(recs, modeRamp(8, 0, 2_500, 1_000, 1, 2)...)
	recs = append(recs, teamFragsRec(5_000, 6, 5), teamFragsRec(5_000, 8, 5))
	recs = append(recs, coreLine(10, 0, 3_000, 3, 1, 2, 300)...)
	recs = append(recs, coreLine(12, 0, 3_100, 2, 2, 3, 250)...)
	recs = append(recs, coreLine(14, 0, 3_200, 3, 3, 6, 400)...)
	recs = append(recs, coreLine(16, 0, 3_300, 2, 4, 5, 350)...)
	return recs
}

// tiedInput porte les lignes du registre et ses scores egaux.
func tiedInput() *ScoreInput {
	scores := [2]int{2, 2}
	return &ScoreInput{
		Records: tiedRecords(),
		Lines: []types.PlayerLine{
			{XUID: "x10", Kills: 3, Deaths: 1, Assists: 2},
			{XUID: "x12", Kills: 2, Deaths: 2, Assists: 3},
			{XUID: "x14", Kills: 3, Deaths: 3, Assists: 6},
			{XUID: "x16", Kills: 2, Deaths: 4, Assists: 5},
		},
		TeamByXUID: map[string]int{"x10": 0, "x12": 0, "x14": 1, "x16": 1},
		TeamScores: &scores,
	}
}

// teamEntry construit l'entree d'une ligne d'equipe : `slot` est le slot de replication (la moitie du slot de ses
// enregistrements), `ts` l'image-cle qui la porte.
func teamEntry(slot int, ts uint64, team int) types.StatborgEntry {
	return types.StatborgEntry{Slot: slot, TS: ts, Kind: types.StatborgEntryTeam, ID: team}
}

// clockWithEntries rend l'horloge de test qui porte les lignes d'equipe lues dans `entries`.
func clockWithEntries(entries ...types.StatborgEntry) scoreClock {
	c := testClock()
	c.teamRows = teamRowsOf(entries, types.StatborgEntryStats{Scanned: true})
	return c
}

// TestScoreTimelineTeamIdentityByEntries — egalite partout : les entrees disent slot 6 = equipe 1, slot 8 = equipe 0,
// lus a deux images-cles. L'ordre des slots n'est pas celui des camps.
func TestScoreTimelineTeamIdentityByEntries(t *testing.T) {
	c := clockWithEntries(teamEntry(3, 1_000, 1), teamEntry(4, 1_000, 0), teamEntry(3, 21_000, 1), teamEntry(4, 21_000, 0))
	tl, cov, _ := assembleScoreTimeline(tiedInput(), nil, nil, c, nil)
	if cov.TeamIdentity != ScoreIdentityEntry {
		t.Fatalf("identite = %q, attendu %q", cov.TeamIdentity, ScoreIdentityEntry)
	}
	if tl == nil || len(tl.Teams) != 2 {
		t.Fatalf("attendu deux courbes d'equipe, obtenu %+v", tl)
	}
	if got := tl.Teams[0].TeamID; got == nil || *got != 1 {
		t.Errorf("slot 6 : camp %v, attendu 1", got)
	}
	if got := tl.Teams[1].TeamID; got == nil || *got != 0 {
		t.Errorf("slot 8 : camp %v, attendu 0", got)
	}
}

// TestScoreTimelineTeamIdentityEntriesSingleSlot — un seul slot d'equipe a emis : son entree le nomme.
func TestScoreTimelineTeamIdentityEntriesSingleSlot(t *testing.T) {
	c := clockWithEntries(teamEntry(3, 1_000, 1), teamEntry(4, 1_000, 0))
	in := &ScoreInput{Records: modeRamp(8, 0, 2_000, 1_000, 1, 2, 3)}
	tl, cov, _ := assembleScoreTimeline(in, nil, nil, c, nil)
	if cov.TeamIdentity != ScoreIdentityEntry {
		t.Fatalf("identite = %q, attendu %q", cov.TeamIdentity, ScoreIdentityEntry)
	}
	if got := tl.Teams[0].TeamID; got == nil || *got != 0 {
		t.Errorf("slot 8 : camp %v, attendu 0", got)
	}
}

// TestScoreTimelineTeamIdentityEntriesGuards — chaque garde laisse les courbes sans camp.
func TestScoreTimelineTeamIdentityEntriesGuards(t *testing.T) {
	for _, cas := range []struct {
		nom     string
		entries []types.StatborgEntry
		stats   types.StatborgEntryStats
	}{
		{"entrees non lues", []types.StatborgEntry{teamEntry(3, 1_000, 1), teamEntry(4, 1_000, 0)}, types.StatborgEntryStats{}},
		{"disposition non prouvee (une seule equipe)", []types.StatborgEntry{teamEntry(3, 1_000, 1)},
			types.StatborgEntryStats{Scanned: true}},
		{"une ligne qui change de numero", []types.StatborgEntry{teamEntry(3, 1_000, 1), teamEntry(4, 1_000, 0),
			teamEntry(3, 21_000, 0)}, types.StatborgEntryStats{Scanned: true}},
		{"deux slots sur le meme numero", []types.StatborgEntry{teamEntry(3, 1_000, 1), teamEntry(4, 1_000, 1),
			teamEntry(5, 1_000, 0)}, types.StatborgEntryStats{Scanned: true}},
		{"slot sans entree", []types.StatborgEntry{teamEntry(3, 1_000, 1), teamEntry(5, 1_000, 0)},
			types.StatborgEntryStats{Scanned: true}},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			c := testClock()
			c.teamRows = teamRowsOf(cas.entries, cas.stats)
			tl, cov, _ := assembleScoreTimeline(tiedInput(), nil, nil, c, nil)
			if cov.TeamIdentity != ScoreIdentityUnresolved {
				t.Fatalf("identite = %q, attendu %q", cov.TeamIdentity, ScoreIdentityUnresolved)
			}
			for _, team := range tl.Teams {
				if team.TeamID != nil {
					t.Fatalf("courbe publiee avec le camp %d malgre la garde", *team.TeamID)
				}
			}
		})
	}
}

// TestScoreTimelineTeamIdentityProofsBeforeEntries — quand une preuve existante tranche, elle reste celle que la
// couverture nomme : la lecture des entrees ne passe qu'apres elles.
func TestScoreTimelineTeamIdentityProofsBeforeEntries(t *testing.T) {
	c := clockWithEntries(teamEntry(3, 1_000, 0), teamEntry(4, 1_000, 1))
	_, cov, _ := assembleScoreTimeline(fragsIdentityInput(), nil, nil, c, nil)
	if cov.TeamIdentity != ScoreIdentityFrags {
		t.Fatalf("identite = %q, attendu %q", cov.TeamIdentity, ScoreIdentityFrags)
	}
}
