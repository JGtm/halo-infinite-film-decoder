package replay

import (
	"reflect"
	"testing"
)

// eliminations_fil_test.go — LA VICTIME LUE AU FIL DES KILLS quand aucune action de score ne la donne. Tout est
// synthétique, les identifiants sont des étiquettes.

// fil pose un kill du fil des kills : tueur, victime, image.
func fil(t int, killer, victim string) feedKill {
	return feedKill{T: t, Killer: killer, Victim: victim}
}

// victimesAvecFil rend, pour un tueur `k` dont le compteur monte aux images `frames` (une unité chacune), l'image/victime de
// chaque élimination et la couverture, pour les actions de score et le fil donnés.
func victimesAvecFil(frames []int, actions []ScoreAction, feed []feedKill) ([]string, EliminationCoverage) {
	var pts [][2]int
	for i, f := range frames {
		pts = append(pts, [2]int{f, i + 1})
	}
	got, cov := buildEliminations(eliminationInput{Players: []PlayerScore{joueurDeTest("k", pts, nil)}, Actions: actions,
		Feed: feed, FeedRead: true})
	out := make([]string, 0, len(got))
	for _, e := range got {
		out = append(out, lignesDesEliminations([]Elimination{e})[0][:2]+"/"+e.Victim)
	}
	return out, cov
}

// Sans action de score, la victime vient du kill du fil du même tueur à une image ; le kill d'un autre tueur ne compte pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne pas lire le fil ; lire le fil sans filtrer le tueur ; ne pas compter la
// victime du fil.
func TestVictimeLueAuFilSansActionDeScore(t *testing.T) {
	got, cov := victimesAvecFil([]int{10, 30}, nil, []feedKill{fil(11, "k", "va"), fil(30, "autre", "vb")})
	if want := []string{"10/va", "30/"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("lignes %v, attendu %v", got, want)
	}
	if cov.WithVictim != 1 || cov.VictimFeed != 1 || !cov.FeedRead {
		t.Errorf("couverture %+v : 1 victime, venue du fil, fil lu attendus", cov)
	}
}

// L'action de score prime : une ligne qu'elle nomme garde sa victime, et le kill du fil qui nomme la même victime ne sert pas
// une seconde fois ; la ligne voisine du même pas reçoit l'autre kill du fil.
func TestVictimeActionPrimeEtKillDuFilConsomme(t *testing.T) {
	got, cov := victimesAvecFil([]int{10, 10}, []ScoreAction{killAction(10, "k", "va")},
		[]feedKill{fil(10, "k", "va"), fil(10, "k", "vb")})
	if want := []string{"10/va", "10/vb"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("lignes %v, attendu %v", got, want)
	}
	if cov.WithVictim != 2 || cov.VictimFeed != 1 {
		t.Errorf("couverture %+v : 2 victimes dont 1 du fil attendues", cov)
	}
}

// Deux kills du fil voisins de victimes différentes pour une seule élimination : aucune victime, ambiguïté du fil comptée,
// jamais appariée au plus proche.
func TestVictimeDuFilAmbigue(t *testing.T) {
	got, cov := victimesAvecFil([]int{10}, nil, []feedKill{fil(9, "k", "va"), fil(11, "k", "vb")})
	if want := []string{"10/"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("lignes %v, attendu %v", got, want)
	}
	if cov.VictimFeedAmbiguous != 1 || cov.WithVictim != 0 || cov.VictimFeed != 0 {
		t.Errorf("couverture %+v : une ambiguïté du fil, aucune victime attendues", cov)
	}
}

// Une ligne que les actions de score laissent ambiguë le reste : le fil ne tranche pas entre deux actions du jeu.
func TestVictimeAmbigueParLesActionsResteAmbigue(t *testing.T) {
	got, cov := victimesAvecFil([]int{10}, []ScoreAction{killAction(9, "k", "va"), killAction(11, "k", "vb")},
		[]feedKill{fil(10, "k", "va")})
	if want := []string{"10/"}; !reflect.DeepEqual(got, want) || cov.VictimAmbiguous != 1 || cov.VictimFeed != 0 {
		t.Fatalf("lignes %v couverture %+v, attendu une ligne ambiguë par les actions, sans victime du fil", got, cov)
	}
}

// Un kill du fil à deux images n'est pas dans la fenêtre d'une image.
func TestVictimeDuFilHorsFenetre(t *testing.T) {
	got, cov := victimesAvecFil([]int{10}, nil, []feedKill{fil(12, "k", "va")})
	if want := []string{"10/"}; !reflect.DeepEqual(got, want) || cov.VictimFeed != 0 {
		t.Fatalf("lignes %v couverture %+v, attendu aucune victime", got, cov)
	}
}

// La pose du calque convertit les couples du fil (horloge du match) en images par l'origine du document, et ne lit pas le fil
// sans origine ni sans lecture des couples.
func TestPoserLesEliminationsLitLeFilParLOrigine(t *testing.T) {
	origine := int64(1000)
	a := &assemblage{doc: ReplayDocument{FrameIntervalMS: 33, OriginMs: &origine,
		ScoreTimeline: &ScoreTimeline{Players: []PlayerScore{joueurDeTest("7", [][2]int{{10, 1}}, nil)}},
		Coverage:      &Coverage{}}}
	a.opt.MatchKills = MatchKillsInput{Read: true, Kills: []KillRef{{KillerXUID: 7, VictimXUID: 9, TimeMS: 1000 + 10*33 + 5}}}
	a.poserLesEliminations()
	if len(a.doc.Eliminations) != 1 || a.doc.Eliminations[0].Victim != "9" || !a.doc.Coverage.Eliminations.FeedRead {
		t.Fatalf("éliminations %+v couverture %+v : victime 9 lue au fil attendue", a.doc.Eliminations, a.doc.Coverage.Eliminations)
	}
	a.doc.OriginMs = nil
	a.poserLesEliminations()
	if a.doc.Eliminations[0].Victim != "" || a.doc.Coverage.Eliminations.FeedRead {
		t.Fatalf("sans origine : %+v, attendu aucune victime et fil non lu", a.doc.Eliminations)
	}
}
