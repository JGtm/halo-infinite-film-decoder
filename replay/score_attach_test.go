package replay

// score_attach_test.go — LA COURBE DE SCORE POSEE APRES COUP (AttachScoreTimeline), LE MATCH SANS EQUIPE (NoTeams)
// ET L'IDENTITE DES SLOTS DONNEE PAR L'APPELANT (Slots).
//
// MUTATIONS QUI DOIVENT LES FAIRE ROUGIR : NoTeams ignore (la courbe d'equipe sort) ; NoTeams sans lecture des slots
// bas comme des joueurs ; Slots ignore ; AttachScoreTimeline qui ne pose pas la courbe sur le document.

import (
	"context"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// recsDeMatchSansEquipe : un slot bas (6, un « slot d'equipe » dans un match par equipes) et un slot de joueur (20), chacun
// avec sa rampe de score de mode et ses compteurs de base.
func recsDeMatchSansEquipe() []types.StatRecord {
	var recs []types.StatRecord
	recs = append(recs, modeRamp(6, 0, 2_000, 1_000, 1, 2, 3)...)
	recs = append(recs, coreLine(6, 0, 3_000, 4, 1, 0, 40)...)
	recs = append(recs, coreLine(20, 0, 3_000, 2, 3, 1, 20)...)
	return recs
}

func xuidsDesJoueurs(tl *ScoreTimeline) map[string]bool {
	out := map[string]bool{}
	if tl == nil {
		return out
	}
	for _, p := range tl.Players {
		out[p.XUID] = true
	}
	return out
}

// Sans NoTeams, la sortie reste celle d'un match par equipes : une courbe d'equipe, le slot bas n'est pas un joueur.
func TestScoreSansNoTeamsGardeLaSortieDUnMatchParEquipes(t *testing.T) {
	in := &ScoreInput{Records: recsDeMatchSansEquipe(), Slots: map[int]string{20: "joueur2", 6: "joueur6"}}
	tl, _ := buildScoreTimeline(in, nil, testClock(), nil)
	if tl == nil || len(tl.Teams) != 1 {
		t.Fatalf("attendu une courbe d'equipe : %+v", tl)
	}
	if got := xuidsDesJoueurs(tl); !got["joueur2"] || got["joueur6"] {
		t.Errorf("joueurs %v : le slot d'equipe 6 n'est pas un joueur", got)
	}
}

// Avec NoTeams, aucune courbe d'equipe ; le slot bas se lit comme le joueur qu'il est.
func TestScoreNoTeamsLitLesSlotsBasCommeDesJoueurs(t *testing.T) {
	in := &ScoreInput{Records: recsDeMatchSansEquipe(), NoTeams: true, Slots: map[int]string{20: "joueur2", 6: "joueur6"}}
	tl, cov := buildScoreTimeline(in, nil, testClock(), nil)
	if tl == nil || len(tl.Teams) != 0 {
		t.Fatalf("NoTeams : aucune courbe d'equipe attendue : %+v", tl)
	}
	if got := xuidsDesJoueurs(tl); !got["joueur2"] || !got["joueur6"] {
		t.Errorf("joueurs %v, attendus joueur2 et joueur6", got)
	}
	if cov.ModeSupported {
		t.Error("NoTeams : aucune serie d'equipe lue, le mode n'est pas porte")
	}
}

// Slots remplace le pont des totaux : sans feuille de match (Lines vides), le pont ne nomme personne.
func TestScoreSlotsDeLAppelantNommentLesJoueurs(t *testing.T) {
	recs := recsDeMatchSansEquipe()
	if tl, _ := buildScoreTimeline(&ScoreInput{Records: recs}, nil, testClock(), nil); len(xuidsDesJoueurs(tl)) != 0 {
		t.Fatalf("sans feuille ni Slots, aucun joueur n'est publie : %v", xuidsDesJoueurs(tl))
	}
	tl, _ := buildScoreTimeline(&ScoreInput{Records: recs, Slots: map[int]string{20: "joueur2"}}, nil, testClock(), nil)
	if got := xuidsDesJoueurs(tl); len(got) != 1 || !got["joueur2"] {
		t.Errorf("joueurs %v, attendu joueur2 seul", got)
	}
}

// AttachScoreTimeline pose la courbe sur un document deja construit et rend sa couverture.
func TestAttachScoreTimelinePoseLaCourbeSurLeDocument(t *testing.T) {
	origine := int64(testOrigin)
	doc := &ReplayDocument{FrameCount: testFrames, FrameIntervalMS: testInterval, OriginMs: &origine}
	opt := Options{Score: &ScoreInput{Records: recsDeMatchSansEquipe(), NoTeams: true, Slots: map[int]string{20: "joueur2", 6: "joueur6"}}}
	cov := AttachScoreTimeline(context.Background(), doc, opt, "m")
	if cov == nil || doc.ScoreTimeline == nil {
		t.Fatalf("courbe %v couverture %v : attendues", doc.ScoreTimeline, cov)
	}
	if got := xuidsDesJoueurs(doc.ScoreTimeline); !got["joueur6"] {
		t.Errorf("joueurs %v : la courbe suit NoTeams", got)
	}
	if AttachScoreTimeline(context.Background(), &ReplayDocument{}, Options{}, "m") != nil {
		t.Error("sans Score, aucune couverture : un nil reste un nil")
	}
}

// Sans Score, le document n'est pas touché : une courbe déjà posée reste telle quelle.
func TestAttachScoreTimelineSansScoreLaisseLaCourbeDuDocument(t *testing.T) {
	origine := int64(testOrigin)
	deja := &ScoreTimeline{}
	doc := &ReplayDocument{FrameCount: testFrames, FrameIntervalMS: testInterval, OriginMs: &origine, ScoreTimeline: deja}
	if cov := AttachScoreTimeline(context.Background(), doc, Options{}, "m"); cov != nil {
		t.Errorf("couverture %v : sans Score, attendu nil", cov)
	}
	if doc.ScoreTimeline != deja {
		t.Error("sans Score, la courbe du document a été effacée")
	}
}
