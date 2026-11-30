package replay

// golden_apparence_test.go — L APPARENCE DES HUMAINS DES HUIT BUILDS, FIGEE A COTE DE SES ENTREES.
//
// Le bloc d apparence de chaque humain (`FilmInputs.Appearances`, paquets de type 8) alimente `roster[].appearance`. C est
// le seul des cinq canaux qui porte un xuid par entree : la regeneration le remplace par le fictif de la table des
// identites, et [TestGoldenCanauxPorteDesXuidsFictifs] refuse un xuid hors du registre.
// Forme et regeneration : golden_canaux_test.go.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// canalFigeApparence est le canal de l apparence.
var canalFigeApparence = canalFige{
	nom: "apparence", prefixe: "apparence",
	ecrire:   func(w *gwriter, g *FilmFacts) { encodeApparences(w, g.Appearances, g.AppearanceStats) },
	lire:     func(r *greader, g *FilmFacts) { g.Appearances, g.AppearanceStats = decodeApparences(r) },
	joue:     func(g *FilmFacts) bool { return g.AppearanceStats.Scanned },
	lectures: func(g *FilmFacts) int { return len(g.Appearances) },
	xuids: func(g *FilmFacts) []uint64 {
		out := make([]uint64, 0, len(g.Appearances))
		for _, a := range g.Appearances {
			out = append(out, a.XUID)
		}
		return out
	},
	remplacer: func(g *FilmFacts, table map[uint64]uint64) int {
		return remplacerXuidsDesApparences(g.Appearances, table)
	},
}

// remplacerXuidsDesApparences applique la table `original<TAB>fictif` aux apparences et rend le nombre d entrees dont le
// xuid a ete remplace ; un xuid que la table ne connait pas reste tel quel (le garde-rail le refusera).
func remplacerXuidsDesApparences(as []types.PlayerAppearance, table map[uint64]uint64) int {
	n := 0
	for i := range as {
		if f, ok := table[as[i].XUID]; ok {
			as[i].XUID = f
			n++
		}
	}
	return n
}

// TestRemplacerXuidsDesApparences : la table remplace les xuids connus, compte les remplacements et laisse intacts les
// autres champs et les xuids inconnus.
func TestRemplacerXuidsDesApparences(t *testing.T) {
	as := []types.PlayerAppearance{{XUID: 1, Size: 64, Rest: []byte{7}}, {XUID: 2, Size: 64}}
	n := remplacerXuidsDesApparences(as, map[uint64]uint64{1: 900})
	if n != 1 || as[0].XUID != 900 || as[0].Size != 64 || as[0].Rest[0] != 7 || as[1].XUID != 2 {
		t.Fatalf("apparences %+v, %d remplacement(s)", as, n)
	}
}

// TestGoldenApparenceFigee : l apparence relue et publiee est celle que le jeu fige porte, et couper sa lecture change
// le document.
func TestGoldenApparenceFigee(t *testing.T) {
	verifierUnCanal(t, canalFigeApparence, attendusApparence,
		func(d ReplayDocument) [2]int {
			n := 0
			for _, r := range d.Roster {
				if r.Appearance != nil {
					n++
				}
			}
			return [2]int{n, 0}
		},
		func(g *FilmFacts) { g.Appearances = nil })
}
