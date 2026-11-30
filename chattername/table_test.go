package chattername

import (
	"regexp"
	"strings"
	"testing"
)

// TestHashVecteursConnus : la fonction de hachage rend les valeurs publiees de MurmurHash3 x86 32 bits, graine 0.
// MUTATIONS : une rotation, une constante ou le melange final change -> ROUGE.
func TestHashVecteursConnus(t *testing.T) {
	for nom, voulu := range map[string]uint32{"": 0, "test": 0xba6bd213, "Hello, world!": 0xc0363e43, "default": 0x42c9679f} {
		if got := Hash(nom); got != voulu {
			t.Errorf("Hash(%q) = %08x, voulu %08x", nom, got, voulu)
		}
	}
}

// TestChaqueNomEstProuveParSonHachage : pour CHAQUE ligne de la table, le hachage du nom egale le hachage enregistre
// pour l entree des tables du jeu (colonne 2). C est la preuve d un nom ; sans elle il n entre pas dans la table.
// MUTATIONS : un nom modifie d une lettre, un hachage recopie d une autre ligne -> ROUGE.
func TestChaqueNomEstProuveParSonHachage(t *testing.T) {
	if err := verifier(); err != nil {
		t.Fatal(err)
	}
	if Len() < 250 {
		t.Fatalf("table tronquee : %d noms", Len())
	}
}

// TestLesNomsSontDesMotsEnMinuscules : un nom est de minuscules et de chiffres, sans separateur (la forme de ceux dont la
// preuve est faite), deux indices ne portent pas le meme nom, et les indices restent dans les deux plages nommees.
func TestLesNomsSontDesMotsEnMinuscules(t *testing.T) {
	forme := regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	vus := map[string]int{}
	for i, e := range table {
		if !forme.MatchString(e.nom) {
			t.Errorf("indice %d : nom %q hors forme", i, e.nom)
		}
		if j, deja := vus[e.nom]; deja {
			t.Errorf("indices %d et %d : meme nom %q", j, i, e.nom)
		}
		vus[e.nom] = i
		if i >= 915 && (i < 2732 || i >= 2957) {
			t.Errorf("indice %d : hors des deux plages nommees", i)
		}
	}
}

// TestLookupNeNommeQueLesBuildsMesures : un build dont la disposition n est pas mesuree, ou absent, ne recoit aucun nom ; un
// indice sans nom prouve non plus. Les noms observes sur les films des builds 1.12 et 1.13 se rendent.
// MUTATIONS : le garde de build retire, un indice voisin rendu -> ROUGE.
func TestLookupNeNommeQueLesBuildsMesures(t *testing.T) {
	cas := []struct {
		build string
		ligne int
		nom   string
		ok    bool
	}{
		{build113, 850, "shieldbreak", true},
		{build112, 2788, "shieldsdepleted", true},
		{build113, 2926, "seeingenemynearby", true},
		{build113, 2897, "lamentsquaddeath", true},
		{build111, 850, "shieldbreak", true},        // premier tableau : meme indice dans 1.11
		{build111, 3131, "seeingenemynearby", true}, // quatrieme tableau : l indice vaut 205 de plus (2926 + 205)
		{build111, 3102, "lamentsquaddeath", true},  // 2897 + 205
		{build111, 2926, "", false},                 // dans le bloc insere de 1.11 : aucun nom
		{build111, 3027, "", false},                 // 2822 + 205 : l entree n a pas de nom prouve
		{"HI_1_10_0", 2926, "", false},              // disposition non ouverte : une partie des films suit 1.11, une autre 1.13
		{"HI_1_10_0", 850, "", false},
		{"HI_1_14_0", 2926, "", false}, // build non mesure
		{"", 2926, "", false},          // film sans build lu
		{build113, 2822, "", false},    // entree dont le nom n est pas prouve
		{build113, 3131, "", false},    // hors des plages nommees
	}
	for _, c := range cas {
		nom, ok := Lookup(c.build, c.ligne)
		if nom != c.nom || ok != c.ok {
			t.Errorf("Lookup(%q, %d) = %q, %v ; voulu %q, %v", c.build, c.ligne, nom, ok, c.nom, c.ok)
		}
	}
}

// TestLeFichierNePorteAucunTexteDuJeu : les lignes de donnees sont un tableau a trois colonnes, sans phrase.
func TestLeFichierNePorteAucunTexteDuJeu(t *testing.T) {
	for _, l := range strings.Split(brut, "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if strings.ContainsAny(l, " .!?'\"") {
			t.Errorf("ligne avec ponctuation ou espace : %q", l)
		}
	}
}

// TestLesBuildsRecentsGardentLIndiceTelQuel : pour 1.12 et 1.13 le nom d un indice est celui de la table, pour tous les
// indices a douze bits (la disposition de ces builds est la reference de la table).
// MUTATION : un decalage non nul pour 1.12 ou 1.13 -> ROUGE.
func TestLesBuildsRecentsGardentLIndiceTelQuel(t *testing.T) {
	for _, build := range []string{build112, build113} {
		for ligne := 0; ligne <= 0xFFF; ligne++ {
			nom, ok := Lookup(build, ligne)
			e, dans := table[ligne]
			if ok != dans || nom != e.nom {
				t.Fatalf("Lookup(%q, %d) = %q, %v ; la table dit %q, %v", build, ligne, nom, ok, e.nom, dans)
			}
		}
	}
}

// TestLeBuild111DecaleLeQuatriemeTableauDe205 : toute entree du premier et du quatrieme tableau se lit en 1.11 a son
// indice (premier tableau) ou a son indice plus 205 (quatrieme) ; rien ne se lit dans le bloc insere ni entre les tableaux.
// MUTATIONS : le decalage change, ou ne vaut pas aussi au quatrieme tableau, ou le bloc insere est nomme -> ROUGE.
func TestLeBuild111DecaleLeQuatriemeTableauDe205(t *testing.T) {
	for indice, e := range table {
		ligne := indice
		if indice > finPremierTableau {
			ligne = indice + 205
		}
		if nom, ok := Lookup(build111, ligne); !ok || nom != e.nom {
			t.Errorf("Lookup(%q, %d) = %q, %v ; attendu %q (indice %d)", build111, ligne, nom, ok, e.nom, indice)
		}
	}
	for ligne := finPremierTableau + 1; ligne < debutQuatriemeTableau+205; ligne++ {
		if nom, ok := Lookup(build111, ligne); ok {
			t.Errorf("Lookup(%q, %d) = %q : un indice entre les tableaux ne porte pas de nom", build111, ligne, nom)
		}
	}
}
