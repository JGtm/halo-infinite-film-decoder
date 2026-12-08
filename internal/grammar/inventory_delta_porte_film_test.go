package grammar

import (
	"os"
	"path/filepath"
	"testing"
)

// porteFilmsEnv nomme le dossier des films (un sous-dossier de chunks par film) que lit
// [TestLaPorteGardeLeCanalDuFilmTemoinDuRayon]. Hors integration continue : le film n est pas dans le depot.
const porteFilmsEnv = "PORTE_FILMS"

// TestLaPorteGardeLeCanalDuFilmTemoinDuRayon : sur le film temoin `f447bb2d` (Slayer, HI_1_13_0), 2 295 chargeurs sur 4 245 depassent
// l enveloppe, tous sur un emplacement qui tient le Rayon de Sentinelle (chargeur de 250) : le film n est pas contamine, son canal
// des munitions se garde et ses chargeurs du Rayon se publient.
//
//	PORTE_FILMS=<archive des films>/film_chunks go test ./internal/grammar/ -run '^TestLaPorteGardeLeCanalDuFilmTemoinDuRayon$' -count=1
func TestLaPorteGardeLeCanalDuFilmTemoinDuRayon(t *testing.T) {
	racine := os.Getenv(porteFilmsEnv)
	if racine == "" {
		t.Skipf("%s non defini : film temoin absent", porteFilmsEnv)
	}
	out, st, err := ScanFilmInventoryDeltas(filepath.Join(racine, "f447bb2d"))
	if err != nil {
		t.Fatal(err)
	}
	if st.AmmoRefused || st.MagOutOfEnvelope != 0 {
		t.Fatalf("canal refuse=%v, chargeurs hors enveloppe %d sur %d : attendu un canal garde et aucun depassement",
			st.AmmoRefused, st.MagOutOfEnvelope, st.MagRead)
	}
	pleins := 0
	for _, r := range out {
		for _, a := range r.Ammo {
			if a.Mag != nil && *a.Mag == 250 {
				pleins++
			}
		}
	}
	if pleins == 0 || st.MagCarriedAboveEnvelope != 2295 {
		t.Fatalf("%d chargeurs pleins publies, %d au-dela de l enveloppe portes par leur arme : attendu des chargeurs de 250 et 2 295",
			pleins, st.MagCarriedAboveEnvelope)
	}
}
