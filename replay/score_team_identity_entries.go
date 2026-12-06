package replay

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// score_team_identity_entries.go — LE CAMP D'UN SLOT D'EQUIPE, LU DANS SON ENTREE.
//
// L'entree d'une entite du tableau des scores (composant 57, [types.StatborgEntry]) dit de qui elle est la ligne. Pour
// une ligne d'equipe (genre 1), sa valeur porte le numero de l'equipe : le slot d'entite designe son camp par lecture,
// sans rien emprunter au registre ni au pont d'identite des joueurs. libfilmshell range les lignes d'equipe par ce meme
// numero (`gamestate.rs`, `ENTRY_ROW`).
//
// La lecture passe APRES les preuves (a), (a0) et (b) : un document qu'elles resolvent ne change pas.

// teamRowsOf rend, pour chaque slot d'enregistrement d'une ligne d'equipe, le numero d'equipe que ses entrees portent.
// Rien quand les entrees ne sont pas lues ou ne prouvent pas la disposition du tableau ([objectives.EntriesProveLayout]).
// Une ligne lue sous deux numeros differents n'est pas rendue : la lecture se contredit, elle ne designe rien.
func teamRowsOf(entries []types.StatborgEntry, stats types.StatborgEntryStats) map[int]int {
	if !stats.Scanned || !objectives.EntriesProveLayout(entries) {
		return nil
	}
	numbers := map[int]map[int]bool{}
	for _, e := range entries {
		if e.Kind != types.StatborgEntryTeam {
			continue
		}
		slot := e.Slot * 2 // le slot de replication est la moitie du slot de ses enregistrements
		if numbers[slot] == nil {
			numbers[slot] = map[int]bool{}
		}
		numbers[slot][e.ID] = true
	}
	out := make(map[int]int, len(numbers))
	for slot, ids := range numbers {
		if len(ids) != 1 {
			continue
		}
		for id := range ids {
			out[slot] = id
		}
	}
	return out
}

// identityByEntries rattache chaque slot d'equipe vu au numero que son entree porte. Rend nil quand un slot n'a pas de
// numero lu, ou quand deux slots portent le meme numero.
func identityByEntries(teamRows map[int]int, slots []int) map[int]int {
	out := make(map[int]int, len(slots))
	seen := map[int]bool{}
	for _, slot := range slots {
		team, ok := teamRows[slot]
		if !ok || seen[team] {
			return nil
		}
		seen[team] = true
		out[slot] = team
	}
	return out
}
