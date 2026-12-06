package replay

// golden_commandes_tenues_test.go — LES COMMANDES TENUES DES HUIT BUILDS ET LE PAS DE LEURS ENTREES, FIGES A COTE DE LEURS
// ENTREES.
//
// Les commandes de deplacement, d accroupi et de saut tenues (`FilmInputs.ControlHolds`, vue C) et les compteurs de leur
// lecture, dont le pas des entrees de controle (`ControlHoldStats.StepUS`), alimentent `stances` et `coverage.stances.control`.
// Elles ne portent ni xuid ni gamertag : un index de joueur du film, un genre, un instant. Sans ce canal, le pas valait zero
// dans les goldens d assemblage : la porte de cadence de l accroupi et du saut ne s y exercait jamais.
// Forme et regeneration : golden_canaux_test.go.

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JGtm/halo-infinite-film-decoder/internal/decodelock"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// canalFigeCommandesTenues est le canal des commandes tenues.
var canalFigeCommandesTenues = canalFige{
	nom: "commandes tenues", prefixe: "commandes_tenues",
	ecrire:   func(w *gwriter, g *FilmFacts) { encodeCommandes(w, g.ControlHolds, g.ControlHoldStats) },
	lire:     func(r *greader, g *FilmFacts) { g.ControlHolds, g.ControlHoldStats = decodeCommandes(r) },
	joue:     func(g *FilmFacts) bool { return g.ControlHoldStats.Entries > 0 },
	lectures: func(g *FilmFacts) int { return len(g.ControlHolds) },
}

// TestGoldenCommandesTenuesFigees : les commandes tenues relues et le pas qu elles publient sont ceux que le jeu fige porte,
// et couper leur lecture change le document.
func TestGoldenCommandesTenuesFigees(t *testing.T) {
	verifierUnCanal(t, canalFigeCommandesTenues, attendusCommandesTenues,
		func(d ReplayDocument) [2]int {
			if d.Coverage == nil || d.Coverage.Stances == nil || d.Coverage.Stances.Control == nil {
				return [2]int{}
			}
			c := d.Coverage.Stances.Control
			return [2]int{int(c.StepUS), c.Published}
		},
		func(g *FilmFacts) { g.ControlHolds, g.ControlHoldStats = nil, types.ControlHoldStats{} })
}

// TestGoldenCommandesTenuesRegenerate : LA SEULE PORTE D ECRITURE des fichiers `commandes_tenues_<short8>.bin.gz`. Les commandes
// ne portent aucun xuid : pas de table d identites. Depuis le film, UN FILM PAR PROCESSUS :
//
//	REPLAY_FILM_CACHE=<repo>/data/cache/film_chunks go test ./replay/ -run 'TestGoldenCommandesTenuesRegenerate/<short8>' -update
//
// Elle echoue TOUJOURS en nommant ce qu elle a ecrit ; on relance sans les drapeaux pour verifier.
func TestGoldenCommandesTenuesRegenerate(t *testing.T) {
	cache := os.Getenv(miniFilmCacheEnv)
	switch {
	case !*updateGolden:
		t.Skip("regeneration des commandes tenues : passer -update (et " + miniFilmCacheEnv + ")")
	case cache == "":
		t.Skip("regeneration des commandes tenues : " + miniFilmCacheEnv + " non defini")
	}
	for _, b := range goldenBuilds() {
		t.Run(b.Short8, func(t *testing.T) {
			entry, err := b.mapQuant(t)
			if err != nil {
				t.Fatalf("carte %q : %v", b.Map, err)
			}
			decodelock.PrendreEnAttendant(context.Background(), t, cacheDuDepot(t), "commandes-tenues-regenerate", b.Short8, 6*time.Hour)
			g, err := decodeFilmInputsForEntry(b.Short8, filepath.Join(cache, b.Short8), entry)
			if err != nil {
				t.Fatalf("decodage de %s : %v", b.Short8, err)
			}
			c := canalFigeCommandesTenues
			n := c.ecrireLeFichier(t, b.Short8, g)
			t.Fatalf("REECRIT %s (%d commandes, %d entrees, pas %d us, %d octets) — relancer sans -update pour verifier",
				c.chemin(b.Short8), c.lectures(g), g.ControlHoldStats.Entries, g.ControlHoldStats.StepUS, n)
		})
	}
}
