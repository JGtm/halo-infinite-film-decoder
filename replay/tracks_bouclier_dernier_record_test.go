package replay

// tracks_bouclier_dernier_record_test.go — le bouclier d'un point de piste est celui du DERNIER
// enregistrement de la trame qui en porte un : une recharge écrit souvent deux enregistrements dans
// la même trame, et le second porte le quantum final.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

func avecBouclier(p grammar.BipedPosition, q float32) grammar.BipedPosition {
	p.HasShield = true
	p.Shield.Shield = q
	return p
}

func TestPointDePisteBouclierDuDernierRecordDeLaTrame(t *testing.T) {
	// Deux enregistrements dans la même trame (pas de 100 ms) ; seul le second porte un bouclier.
	a := posAt(7, 1_000_000, 1, 1, 0)
	b := avecBouclier(posAt(7, 1_050_000, 1, 1, 0), 0.5)
	// Trame suivante : le premier porte 0.25, le second 1.
	c := avecBouclier(posAt(7, 1_100_000, 2, 2, 0), 0.25)
	d := avecBouclier(posAt(7, 1_150_000, 2, 2, 0), 1)
	tracks, _ := decimateTracks([]grammar.BipedPosition{a, b, c, d}, decoupeDesTraces{
		origin: 1_000_000, step: 100_000, minPoints: 1,
	})
	if len(tracks) != 1 || len(tracks[0].Points) != 2 {
		t.Fatalf("pistes inattendues : %+v", tracks)
	}
	pts := tracks[0].Points
	if pts[0].Sh == nil || *pts[0].Sh != 0.5 {
		t.Fatalf("trame 0 : bouclier %v, attendu 0.5 (second enregistrement)", pts[0].Sh)
	}
	if pts[1].Sh == nil || *pts[1].Sh != 1 {
		t.Fatalf("trame 1 : bouclier %v, attendu 1 (dernier enregistrement)", pts[1].Sh)
	}
}
