package weaponcanon

import (
	"strings"
	"testing"
)

// TestLaTableEmbarquee : la table se charge, porte 194 armes et sa provenance, et quelques armes y ont les nombres que
// le tag donne.
func TestLaTableEmbarquee(t *testing.T) {
	p := Source()
	if p.Armes < 194 || p.Date == "" {
		t.Fatalf("provenance %+v : au moins 194 armes et une date attendues", p)
	}
	cas := []struct {
		nom  string
		id   uint64
		want Canon
	}{
		{"fusil a energie, rafale de 3", 0x1a22fee642c9679f, Canon{Canons: 1, TirsParPression: [2]int{3, 3}, ProjectilesParTir: 1, Cadence: [2]float32{60, 60}}},
		{"MA5K, identifiant des films", 0xf5c335dfe7232c0b, Canon{Canons: 1, ProjectilesParTir: 1, Cadence: [2]float32{20, 20}}},
		{"MA5K, identifiant du catalogue", 0xf5c335dfe7232c0f, Canon{Canons: 1, ProjectilesParTir: 1, Cadence: [2]float32{20, 20}}},
		{"marteau : aucun canon", 0x841ac5e542c9679f, Canon{}},
	}
	for _, c := range cas {
		got, ok := Lookup(c.id)
		if !ok || got != c.want {
			t.Errorf("%s : %+v (connue %v), attendu %+v", c.nom, got, ok, c.want)
		}
	}
	if _, ok := Lookup(0x12345678_42c9679f); ok {
		t.Error("un tag hors table est connu")
	}
}

func TestLeBasDeLIdentifiantNeCompteQuePourLaVariante(t *testing.T) {
	a, _ := Lookup(IDCatalogue(0x1a22fee6))
	b, _ := Lookup(0x1a22fee600000001)
	if a != b || a.Canons != 1 {
		t.Fatalf("deux variantes du meme tag donnent %+v et %+v", a, b)
	}
}

func TestChargerRefuseUneLigneMalFormee(t *testing.T) {
	const bonne = "1a22fee642c9679f\t1\t3\t3\t1\t60\t60"
	if _, _, err := charger("# date=2026-12-06\n" + bonne + "\n"); err != nil {
		t.Fatalf("ligne bien formée refusée : %v", err)
	}
	for nom, l := range map[string]string{
		"colonne manquante": "1a22fee642c9679f\t1\t3\t3\t1\t60",
		"mauvais suffixe":   "1a22fee600000001\t1\t3\t3\t1\t60\t60",
		"entier invalide":   "1a22fee642c9679f\tx\t3\t3\t1\t60\t60",
		"negatif":           "1a22fee642c9679f\t1\t-3\t3\t1\t60\t60",
		"cadence invalide":  "1a22fee642c9679f\t1\t3\t3\t1\tvite\t60",
		"doublon":           bonne + "\n" + bonne,
	} {
		if _, _, err := charger(l + "\n"); err == nil {
			t.Errorf("%s : ligne acceptée (%s)", nom, strings.ReplaceAll(l, "\t", " "))
		}
	}
}
