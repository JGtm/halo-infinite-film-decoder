package replay

import (
	"context"
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Les colonnes de vitesse portent la vitesse de chaque record qui l'a, à son instant, en millièmes d'unité
// par seconde, différentielles ; rien pour un record sans vitesse, ni quand l'appelant ne les demande pas.
func TestLaPleineCadencePublieLaVitesseSurDemande(t *testing.T) {
	avec := grammar.BipedPosition{TimestampUS: 17_000}
	avec.HasVel, avec.VelRaw, avec.VelScale = true, 1234, 300
	suivant := avec
	suivant.TimestampUS = 50_000
	want, ok := avec.VelocityVector()
	if !ok {
		t.Fatal("la figure ne porte pas de vitesse lisible")
	}
	d := decoupeDesTraces{avecVitesses: true}.nouveauPleinDebit()
	d.ajouter(avec, 0, false)
	d.ajouter(grammar.BipedPosition{TimestampUS: 33_000}, 0, false)
	d.ajouter(suivant, 0, false)
	f := d.rendre()
	if len(f.T) != 3 || len(f.VelT) != 2 || f.VelT[0] != 17 || f.VelT[1] != 33 {
		t.Fatalf("instants de vitesse %v pour %d positions, attendu 17 puis +33", f.VelT, len(f.T))
	}
	if got := float64(f.VX[0]) / velScale; math.Abs(got-float64(want[0])) > 0.001 || f.VX[1] != 0 {
		t.Errorf("vx = %v, attendu %v puis un écart nul", f.VX, want[0])
	}
	sans := decoupeDesTraces{}.nouveauPleinDebit()
	sans.ajouter(avec, 0, false)
	if f := sans.rendre(); f.VelT != nil || f.VX != nil || f.VY != nil || f.VZ != nil {
		t.Errorf("sans la demande, aucune colonne de vitesse : %+v", f)
	}
}

// L'option de l'appelant atteint la découpe des traces : sans ce câblage, les colonnes ne sortent jamais.
func TestLOptionVitessesDesCorpsAtteintLeDocument(t *testing.T) {
	mk := func(ts uint64) grammar.BipedPosition {
		var p grammar.BipedPosition
		p.Slot, p.TimestampUS, p.X, p.HasWorld = 7, ts, 1, true
		p.HasVel, p.VelRaw, p.VelScale = true, 1234, 300
		return p
	}
	for _, demande := range []bool{true, false} {
		doc := BuildFromPositions(context.Background(), "m", "halo_infinite",
			[]grammar.BipedPosition{mk(1_000_000), mk(1_200_000)}, nil, Options{VitessesDesCorps: demande})
		if len(doc.Tracks) != 1 || doc.Tracks[0].FullRate == nil {
			t.Fatalf("une trace à pleine cadence attendue, obtenu %d trace(s)", len(doc.Tracks))
		}
		if got := len(doc.Tracks[0].FullRate.VelT) != 0; got != demande {
			t.Errorf("VitessesDesCorps=%v : colonnes de vitesse présentes = %v", demande, got)
		}
	}
}
