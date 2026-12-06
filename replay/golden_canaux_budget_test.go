package replay

// golden_canaux_budget_test.go — CE QUE LES SIX CANAUX FIGES PESENT, ET LEUR PLAFOND.
//
// Les quarante-huit fichiers (six canaux, huit builds) sont VERSIONNES, comme les `inputs_*.bin.gz` : un plafond force la
// decision (porter moins de canaux, moins de builds) le jour ou il est atteint, au lieu de la decouvrir dans un
// `git clone` de plus en plus long. Il se releve par DECISION ECRITE, datee, avec la raison (cf. [goldenInputsBudget]).

import (
	"os"
	"testing"
)

// goldenCanauxBudget : LE PLAFOND DES QUARANTE-HUIT FICHIERS, en octets compresses.
//
// POSE LE 2026-11-29 A 512 Kio. Mesure du jour : 317 690 octets pour les quarante fichiers (les vitalites en font les trois
// quarts : 230 465 octets, de 14 a 39 Kio par build ; les repliques, les gestes, les collages et l apparence se
// partagent le reste). Marge : 206 600 octets, 39 % du plafond.
//
// LE POIDS QUI COMPTE EST AILLEURS : les cinq calques entrent dans les documents de contrat, et ces documents pesent 286 002
// octets de plus (11 461 967 -> 11 747 969) ; cf. [contractFixturesBudget], relevee le meme jour.
//
// RELEVE A 640 KIO LE 2026-12-06 : le sixieme canal (les commandes tenues et le pas des entrees de controle) pese 267 017 octets
// pour les huit builds ; le jeu passe de 317 690 a 584 707 octets. Marge : 70 653 octets, 11 % du plafond. Rien n est coupe : sans
// ce canal, le pas des entrees valait zero dans les goldens d assemblage et la porte de cadence de l accroupi et du saut ne s y
// exercait jamais.
const goldenCanauxBudget = 640 << 10

// TestGoldenCanauxTiennentDansLeBudget : les quarante-huit fichiers tiennent-ils sous le plafond, et combien pese chaque canal ?
// LA MESURE EST LA POUR ETRE LUE (`go test -run GoldenCanauxTiennent -v`).
func TestGoldenCanauxTiennentDansLeBudget(t *testing.T) {
	total := 0
	for _, c := range canauxFiges() {
		parCanal := 0
		for _, b := range goldenBuilds() {
			info, err := os.Stat(c.chemin(b.Short8))
			if err != nil {
				t.Fatalf("%s du build %s absent : %v — regenerer avec -update et %s", c.nom, b.Short8, err, miniFilmCacheEnv)
			}
			parCanal += int(info.Size())
		}
		t.Logf("%-10s %8d octets", c.nom, parCanal)
		total += parCanal
	}
	t.Logf("TOTAL %d octets (%.2f Mio), plafond %d octets", total, float64(total)/(1<<20), goldenCanauxBudget)
	if total > goldenCanauxBudget {
		t.Errorf("les six canaux figes pesent %d octets, au-dela du plafond de %d : couper (moins de canaux, moins de builds) "+
			"ou relever le plafond par decision ECRITE et datee, jamais par reflexe", total, goldenCanauxBudget)
	}
}
