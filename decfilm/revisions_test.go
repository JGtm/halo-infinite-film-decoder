package decfilm_test

import (
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// The facade values are the ones the publication layer reports for the same families.
func TestLesRevisionsDeGrammaireEtDeProfilSontCellesDeLaPublication(t *testing.T) {
	courantes := replay.RevisionsCourantesDesCouches()
	for famille, valeur := range map[string]string{"grammar": decfilm.GrammarRev, "profile": decfilm.ProfileRev} {
		if !strings.HasPrefix(valeur, famille+"-") {
			t.Errorf("%s : %q n a pas la forme <famille>-<date>", famille, valeur)
		}
		if courantes[famille] != valeur {
			t.Errorf("%s : facade %q, publication %q", famille, valeur, courantes[famille])
		}
	}
}
