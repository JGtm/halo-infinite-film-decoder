package replay

// golden_gestes_test.go — LES GESTES DES HUIT BUILDS, FIGES A COTE DE LEURS ENTREES.
//
// Les messages des genres 39 et 40 de la vue A (`FilmInputs.Gestures` : lancer amorce, coup de melee) alimentent
// `gestures`. Ils ne portent qu un horodatage, un index de joueur du film (cinq bits) et un geste : aucun xuid.
//
// LES GESTES NE SE PUBLIENT PAS DANS CES FIXTURES : la porte de cadence ([assemblage.cadencePleineDesCommandes]) lit le pas
// des commandes tenues ([types.ControlHoldStats]), que le jeu fige ne porte pas ; tous les gestes lus sont donc comptes en
// `coverage.gestures.gated` et aucun n entre dans `gestures`. Ce que le test lit, c est ce compte : couper la lecture le
// vide. Figer les commandes tenues et leur pas fermerait ce trou (hors de ce lot).
// Forme et regeneration : golden_canaux_test.go.

import "testing"

// canalFigeGestes est le canal des gestes.
var canalFigeGestes = canalFige{
	nom: "gestes", prefixe: "gestes",
	ecrire:   func(w *gwriter, g *FilmFacts) { encodeGestes(w, g.Gestures, g.GestureStats) },
	lire:     func(r *greader, g *FilmFacts) { g.Gestures, g.GestureStats = decodeGestes(r) },
	joue:     func(g *FilmFacts) bool { return g.GestureStats.Frames > 0 },
	lectures: func(g *FilmFacts) int { return len(g.Gestures) },
}

// TestGoldenGestesFiges : les gestes relus et publies sont ceux que le jeu fige porte, et couper leur lecture change le
// document.
func TestGoldenGestesFiges(t *testing.T) {
	verifierUnCanal(t, canalFigeGestes, attendusGestes,
		func(d ReplayDocument) [2]int {
			if d.Coverage == nil || d.Coverage.Gestures == nil {
				return [2]int{}
			}
			return [2]int{d.Coverage.Gestures.Read, d.Coverage.Gestures.Gated}
		},
		func(g *FilmFacts) { g.Gestures = nil })
}
