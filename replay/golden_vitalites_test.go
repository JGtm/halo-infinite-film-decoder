package replay

// golden_vitalites_test.go — LA SANTE ET LE BOUCLIER DES HUIT BUILDS, FIGES A COTE DE LEURS ENTREES.
//
// Les changements de sante et de bouclier par vie (`FilmInputs.Vitals`) alimentent `vitals`. C est le canal le plus
// lourd du jeu : une lecture par changement, sur tous les joueurs ; son poids se mesure contre [goldenInputsBudget] et
// [contractFixturesBudget] (golden_canaux_budget_test.go). Une lecture ne porte qu un horodatage, une vie (slot,
// generation) et deux flottants : aucun xuid.
// Forme et regeneration : golden_canaux_test.go.

import "testing"

// canalFigeVitalites est le canal des vitalites.
var canalFigeVitalites = canalFige{
	nom: "vitalites", prefixe: "vitalites",
	ecrire:   func(w *gwriter, g *FilmFacts) { encodeVitalites(w, g.Vitals, g.VitalStats) },
	lire:     func(r *greader, g *FilmFacts) { g.Vitals, g.VitalStats = decodeVitalites(r) },
	joue:     func(g *FilmFacts) bool { return g.VitalStats.Scanned },
	lectures: func(g *FilmFacts) int { return len(g.Vitals) },
}

// TestGoldenVitalitesFigees : les vitalites relues et publiees sont celles que le jeu fige porte, et couper leur lecture
// change le document.
func TestGoldenVitalitesFigees(t *testing.T) {
	verifierUnCanal(t, canalFigeVitalites, attendusVitalites,
		func(d ReplayDocument) [2]int { return [2]int{len(d.Vitals), 0} },
		func(g *FilmFacts) { g.Vitals = nil })
}
