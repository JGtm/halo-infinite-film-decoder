package replay

// eliminations_fil.go — LA VICTIME D'UNE ÉLIMINATION LUE AU FIL DES KILLS, quand aucune action de score ne la donne.
//
// LA SOURCE. Le fil des kills du film nomme le tueur ET la victime de chaque kill entre humains : ce sont les couples
// `opt.MatchKills` (killpos.go), décodés par leur seul propriétaire (`killsource`) et résolus en xuid par l'appelant. Ils
// sont datés sur l'horloge du match, que l'origine du document pose sur l'axe des images ([frameOfFilmMS], la jonction
// d'horloge unique des jointures de frags).
//
// LA RÈGLE. L'action de score `killPersonalScore` prime : elle est la réponse du jeu au tueur et reste la source de
// `victim` quand elle existe. Le fil ne sert que les éliminations qu'aucune action ne nomme et que les actions ne laissent
// pas ambiguës (une ambiguïté du jeu ne se tranche pas par une autre source). Un kill du fil qui nomme la victime d'une
// ligne déjà nommée par son action est consommé par elle. Le reste s'apparie comme les actions ([victimsOf]) : même tueur,
// à [feedWindowMS] au plus, jamais au plus proche ; plusieurs victimes possibles laissent la ligne sans victime, comptée
// dans `victimFeedAmbiguous`.
//
// CE QUE LE FIL NE COUVRE PAS. Un couple dont une identité manque (victime bot, joueur hors de la table) n'entre pas dans
// `opt.MatchKills` ; un film dont l'appelant n'a pas lu les couples, ou dont l'origine n'est pas établie, ne lit pas le fil
// (`feedRead` faux).

import (
	"cmp"
	"slices"
	"strconv"
)

// feedWindowMS est l'écart maximal, en millisecondes, entre un pas d'éliminations et le kill du fil qui nomme sa victime :
// une image de la grille par défaut. C'est un écart d'horloge entre deux écritures du même kill, pas un seuil de décision.
const feedWindowMS = DefaultFrameIntervalMS

// feedKill est un couple du fil des kills posé sur l'axe des images du document.
type feedKill struct {
	T              int
	Killer, Victim string
}

// feedDuMatch pose les couples du fil sur l'axe des images, triés par image. Rend faux quand l'appelant n'a pas lu les
// couples ou que l'origine du document n'est pas établie : le fil n'est alors pas lu.
func feedDuMatch(mk MatchKillsInput, originMs *int64, stepMS int) ([]feedKill, bool) {
	if !mk.Read || originMs == nil {
		return nil, false
	}
	if stepMS <= 0 {
		stepMS = DefaultFrameIntervalMS
	}
	out := make([]feedKill, 0, len(mk.Kills))
	for _, k := range mk.Kills {
		out = append(out, feedKill{T: frameOfFilmMS(int(k.TimeMS), *originMs, stepMS),
			Killer: strconv.FormatUint(k.KillerXUID, 10), Victim: strconv.FormatUint(k.VictimXUID, 10)})
	}
	slices.SortStableFunc(out, func(a, b feedKill) int { return cmp.Compare(a.T, b.T) })
	return out, true
}

// candidatesDuFil rend les kills du fil du tueur `killer`, en forme d'actions de score (image, victime), moins ceux que les
// lignes déjà nommées de `out` consomment : pour chaque ligne nommée, le premier kill de même victime à `window` images.
func candidatesDuFil(out []Elimination, frames []int, feed []feedKill, killer string, window int) []ScoreAction {
	var cands []ScoreAction
	for _, k := range feed {
		if k.Killer == killer {
			cands = append(cands, ScoreAction{T: k.T, XUID: killer, Name: killScoreActionName, Target: k.Victim})
		}
	}
	pris := make([]bool, len(cands))
	for i, e := range out {
		if e.Victim == "" {
			continue
		}
		for j, c := range cands {
			if !pris[j] && c.Target == e.Victim && abs(c.T-frames[i]) <= window {
				pris[j] = true
				break
			}
		}
	}
	reste := cands[:0]
	for j, c := range cands {
		if !pris[j] {
			reste = append(reste, c)
		}
	}
	return reste
}

// victimesDuFil nomme, par le fil, les éliminations du tueur que les actions de score laissent sans victime et sans
// ambiguïté (`ambigues` : le verdict des actions), et les compte.
func victimesDuFil(out []Elimination, frames []int, ambigues []bool, in eliminationInput, cov *EliminationCoverage) {
	if !in.FeedRead || len(out) == 0 {
		return
	}
	window := windowFrames(feedWindowMS, in.StepMS)
	cands := candidatesDuFil(out, frames, in.Feed, out[0].XUID, window)
	var lignes, sousFrames []int
	for i, e := range out {
		if e.Victim == "" && e.VictimPlace == nil && !ambigues[i] {
			lignes = append(lignes, i)
			sousFrames = append(sousFrames, frames[i])
		}
	}
	if len(lignes) == 0 || len(cands) == 0 {
		return
	}
	victimes, plusieurs := victimsOf(sousFrames, cands, window)
	for k, j := range victimes {
		switch {
		case plusieurs[k]:
			cov.VictimFeedAmbiguous++
		case j >= 0:
			poserLaVictime(&out[lignes[k]], cands[j], cov)
			cov.VictimFeed++
		}
	}
}
