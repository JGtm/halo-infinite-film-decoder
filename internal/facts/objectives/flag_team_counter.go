package objectives

// flag_team_counter.go — LE COMPTEUR DE DRAPEAU D'UN JOUEUR NE SE LIT QU'AVEC CELUI DE SON EQUIPE.
//
// Les enregistrements du statborg se reconnaissent a la forme de leur en-tete, a toute position du paquet :
// il arrive qu'une lecture tombe la ou rien n'a ete ecrit, et devienne un vol de drapeau qui coupe le
// portage du vrai porteur. Le compteur de drapeau d'une equipe est la somme de ceux de ses joueurs : le
// jeu ecrit les deux au meme instant. Un compteur de joueur (composants 20 a 24) qu'aucune ligne d'equipe
// ne porte a son instant est donc ecarte, et compte (`repli_compteur_de_drapeau_sans_equipe`).

import "github.com/JGtm/halo-infinite-film-decoder/types"

// flagCounterFirst et flagCounterLast bornent les composants des statistiques du drapeau.
const (
	flagCounterFirst = 20
	flagCounterLast  = 24
)

// withTeamFlagCounters rend les enregistrements sans les compteurs de drapeau de joueur qu'aucun compteur
// d'equipe n'accompagne, composant par composant : le reste de l'enregistrement est garde. Un film qui ne
// porte aucun compteur de drapeau d'equipe n'a rien contre quoi verifier : il est rendu tel quel. Les
// rejets se notent dans `cons`.
func withTeamFlagCounters(recs []types.StatRecord, cons *ReplisALaConsultation) []types.StatRecord {
	type instant struct{ round, timeMS, comp int }
	equipe := map[instant]bool{}
	for _, r := range recs {
		if !IsTeamSlot(r.Slot) {
			continue
		}
		for comp := flagCounterFirst; comp <= flagCounterLast; comp++ {
			if _, ok := r.Comps[comp]; ok {
				equipe[instant{r.Round, r.TimeMS, comp}] = true
			}
		}
	}
	if len(equipe) == 0 {
		return recs
	}
	seul := func(r types.StatRecord, comp int, v types.StatValue) bool {
		return comp >= flagCounterFirst && comp <= flagCounterLast && (v.A != 0 || v.B != 0) &&
			!equipe[instant{r.Round, r.TimeMS, comp}]
	}
	out := make([]types.StatRecord, len(recs))
	for i, r := range recs {
		if !IsTeamSlot(r.Slot) {
			r.Comps = compsSans(r, seul, cons)
		}
		out[i] = r
	}
	return out
}

// compsSans rend les composants de `r` que `ecarte` ne designe pas, et note ceux qu'il ecarte ; la table
// recue n'est jamais modifiee.
func compsSans(r types.StatRecord, ecarte func(types.StatRecord, int, types.StatValue) bool,
	cons *ReplisALaConsultation) map[int]types.StatValue {
	n := 0
	for comp, v := range r.Comps {
		if ecarte(r, comp, v) {
			n++
			cons.noterCompteurSansEquipe(comp, r)
		}
	}
	if n == 0 {
		return r.Comps
	}
	out := make(map[int]types.StatValue, len(r.Comps)-n)
	for comp, v := range r.Comps {
		if !ecarte(r, comp, v) {
			out[comp] = v
		}
	}
	return out
}
