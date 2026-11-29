package replay

// golden_repliques_test.go — LES REPLIQUES ET LES ANNONCES DES HUIT BUILDS, FIGEES A COTE DE LEURS ENTREES.
//
// Les messages des genres 75 et 76 de la vue A (`FilmInputs.Repliques`) alimentent `chatter` et `announcements`. Ils ne
// portent aucun xuid : un horodatage, un son, un index d unite, un indice de replique et un masque de destinataires.
// Forme et regeneration : golden_canaux_test.go.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// canalFigeRepliques est le canal des repliques et des annonces.
var canalFigeRepliques = canalFige{
	nom: "repliques", prefixe: "repliques",
	ecrire:   func(w *gwriter, g *FilmFacts) { encodeRepliques(w, g.Repliques) },
	lire:     func(r *greader, g *FilmFacts) { g.Repliques = decodeRepliques(r) },
	joue:     func(g *FilmFacts) bool { return g.Repliques.Stats.Trames > 0 },
	lectures: func(g *FilmFacts) int { return len(g.Repliques.Repliques) + len(g.Repliques.Annonces) },
}

// TestGoldenRepliquesFigees : les repliques et les annonces relues et publiees sont celles que le jeu fige porte, et
// couper leur lecture change le document.
func TestGoldenRepliquesFigees(t *testing.T) {
	verifierUnCanal(t, canalFigeRepliques, attendusRepliques,
		func(d ReplayDocument) [2]int { return [2]int{len(d.Chatter), len(d.Announcements)} },
		func(g *FilmFacts) { g.Repliques = grammar.RepliquesLues{Stats: g.Repliques.Stats} })
}
