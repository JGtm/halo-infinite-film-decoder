package variantoption

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestHashRejoueLeNomConnu : le hachage d un nom (casse quelconque) est celui que le film ecrit. `CTFOptions_FlagReturnTime`
// donne 0x2b16b76f, le hachage que le decodeur lit deja pour le delai de retour du drapeau.
// MUTATIONS : le passage en minuscules retire, une constante du melange changee -> ROUGE.
func TestHashRejoueLeNomConnu(t *testing.T) {
	for _, nom := range []string{"CTFOptions_FlagReturnTime", "ctfoptions_flagreturntime", "CTFOPTIONS_FLAGRETURNTIME"} {
		if got := Hash(nom); got != 0x2b16b76f {
			t.Errorf("Hash(%q) = %08x, voulu 2b16b76f", nom, got)
		}
	}
}

// TestChaqueNomEstProuveParSonHachage : pour CHAQUE ligne de la table, le hachage du nom egale le hachage de la ligne. C est la
// preuve d un nom ; sans elle il n entre pas dans la table.
// MUTATIONS : un nom modifie d une lettre, un hachage recopie d une autre ligne -> ROUGE.
func TestChaqueNomEstProuveParSonHachage(t *testing.T) {
	if err := verifier(); err != nil {
		t.Fatal(err)
	}
	if Len() != 148 {
		t.Fatalf("table de %d noms, 148 attendus", Len())
	}
}

// TestLesNomsSontDesIdentifiantsDistincts : un nom est un identifiant lisible, et deux hachages ne portent pas le meme nom.
func TestLesNomsSontDesIdentifiantsDistincts(t *testing.T) {
	forme := regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{2,79}$`)
	vus := map[string]uint32{}
	for h, n := range noms {
		if !forme.MatchString(n) {
			t.Errorf("hachage %08x : nom %q hors forme", h, n)
		}
		if g, deja := vus[strings.ToLower(n)]; deja {
			t.Errorf("hachages %08x et %08x : meme nom %q", g, h, n)
		}
		vus[strings.ToLower(n)] = h
	}
}

// TestNameNommeCeQueLaTableProuve : un hachage de la table rend son nom, un hachage absent n en rend aucun.
func TestNameNommeCeQueLaTableProuve(t *testing.T) {
	if n, ok := Name(0x2b16b76f); !ok || n != "CTFOptions_FlagReturnTime" {
		t.Errorf("Name(2b16b76f) = %q, %v", n, ok)
	}
	if n, ok := Name(0x00000001); ok || n != "" {
		t.Errorf("Name(1) = %q, %v ; aucun nom attendu", n, ok)
	}
}

// TestChargerRefuseUneLigneFausse : un fichier embarque mal forme arrete le programme au chargement.
func TestChargerRefuseUneLigneFausse(t *testing.T) {
	for _, texte := range []string{"zz\tNom\n", "0000000a\n", "0000000a\t\n", "0000000a\tA\n0000000a\tB\n"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("charger(%q) n'a pas refuse", texte)
				}
			}()
			charger(texte)
		}()
	}
}

// TestLaLicenceDuCreditEstLivree : la table est prise chez un tiers sous licence MIT, dont le texte est livre a cote.
func TestLaLicenceDuCreditEstLivree(t *testing.T) {
	b, err := os.ReadFile("data/LICENSE-libfilmshell")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "MIT License") || !strings.Contains(brut, "libfilmshell") {
		t.Error("licence ou credit de libfilmshell absent")
	}
}
