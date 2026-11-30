package replay

// golden_collages_test.go — LES PROJECTILES COLLES DES HUIT BUILDS, FIGES A COTE DE LEURS ENTREES.
//
// Les projectiles qui se collent (`FilmInputs.ProjectileAttaches`) alimentent `attachments`. Une lecture ne porte
// qu un horodatage, un projectile (slot, generation), son parent, un noeud, une pose et des drapeaux : aucun xuid.
// Forme et regeneration : golden_canaux_test.go.

import "testing"

// canalFigeCollages est le canal des projectiles colles.
var canalFigeCollages = canalFige{
	nom: "collages", prefixe: "collages",
	ecrire: func(w *gwriter, g *FilmFacts) {
		encodeProjectilesColles(w, g.ProjectileAttaches, g.ProjectileAttachStats)
	},
	lire: func(r *greader, g *FilmFacts) {
		g.ProjectileAttaches, g.ProjectileAttachStats = decodeProjectilesColles(r)
	},
	joue:     func(g *FilmFacts) bool { return g.ProjectileAttachStats.Scanned },
	lectures: func(g *FilmFacts) int { return len(g.ProjectileAttaches) },
}

// TestGoldenCollagesFiges : les collages relus et publies sont ceux que le jeu fige porte, et couper leur lecture change
// le document.
func TestGoldenCollagesFiges(t *testing.T) {
	verifierUnCanal(t, canalFigeCollages, attendusCollages,
		func(d ReplayDocument) [2]int { return [2]int{len(d.Attachments), 0} },
		func(g *FilmFacts) { g.ProjectileAttaches = nil })
}
