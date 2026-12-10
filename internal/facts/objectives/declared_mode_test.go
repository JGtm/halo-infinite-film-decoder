package objectives

// declared_mode_test.go — LE MODE DECLARE, SUR DES LISTES D'OPTIONS DE LA FORME QUE LES FILMS PORTENT.
// Aucune de ces listes n'est celle d'un film nomme : ce sont les ensembles d'options de chaque mode,
// avec les options partagees (classee, Fiesta) en plus.

import "testing"

const (
	optionClassee = 0xd53749a6
	optionFiesta  = 0x8d9d0ac5
)

func optionsDuMode(t *testing.T, mode string, en_plus ...uint32) []uint32 {
	t.Helper()
	for _, s := range ensemblesDOptionsDeVariante() {
		if s.mode == mode {
			return append(append([]uint32{}, s.options...), en_plus...)
		}
	}
	t.Fatalf("aucun ensemble d'options pour le mode %q", mode)
	return nil
}

func TestDeclareModeSurLesFormesDeFilm(t *testing.T) {
	cases := []struct {
		nom       string
		categorie int
		options   []uint32
		mode      string
		famille   string
		source    string
		conflit   bool
	}{
		{"drapeau, categorie drapeau", 15, optionsDuMode(t, ModeCTF), ModeCTF, ObjectiveTypeFlag, DeclaredByCategory, false},
		// Categorie Fiesta (9) : un conteneur, qui ne nomme pas le mode ; la variante du film le dit.
		{"drapeau sous Fiesta", 9, optionsDuMode(t, ModeCTF, optionFiesta), ModeCTF, ObjectiveTypeFlag, DeclaredByVariant, false},
		{"drapeau sans statistiques de match", 0, optionsDuMode(t, ModeCTF), ModeCTF, ObjectiveTypeFlag, DeclaredByVariant, false},
		{"crane", 18, optionsDuMode(t, ModeOddball, optionClassee), ModeOddball, ObjectiveTypeSkull, DeclaredByCategory, false},
		{"mise a mort", 6, optionsDuMode(t, ModeSlayer, optionFiesta), ModeSlayer, "", DeclaredByCategory, false},
		{"colline par la categorie", 12, nil, ModeKOTH, ObjectiveTypeHill, DeclaredByCategory, false},
		{"vip par la categorie", 23, nil, ModeVIP, ObjectiveTypeVip, DeclaredByCategory, false},
		{"bases par la categorie", 11, nil, ModeStrongholds, ObjectiveTypeZone, DeclaredByCategory, false},
		{"assaut par la categorie", 16, nil, ModeAssault, ObjectiveTypeBomb, DeclaredByCategory, false},
		{"rien de declare", 0, nil, "", "", DeclaredByNothing, false},
		// Une erreur de table se voit : la categorie gagne, le conflit est dit.
		{"categorie et variante en desaccord", 18, optionsDuMode(t, ModeCTF), ModeOddball, ObjectiveTypeSkull, DeclaredByCategory, true},
	}
	for _, c := range cases {
		d := DeclareMode(c.categorie, c.options)
		if d.Mode != c.mode || d.Family != c.famille || d.Source != c.source || d.Conflict != c.conflit {
			t.Errorf("%s : %+v, attendu mode %q famille %q source %q conflit %v", c.nom, d, c.mode, c.famille, c.source, c.conflit)
		}
	}
}

// Un ensemble d'options incomplet ne nomme aucun mode ; deux ensembles complets ne nomment pas non plus.
func TestModeDesOptionsDeVarianteExigeLEnsembleEntier(t *testing.T) {
	ctf := optionsDuMode(t, ModeCTF)
	if m := ModeOfVariantOptions(ctf[:len(ctf)-1]); m != "" {
		t.Errorf("ensemble incomplet : mode %q, attendu aucun", m)
	}
	double := append(optionsDuMode(t, ModeCTF), optionsDuMode(t, ModeOddball)...)
	if m := ModeOfVariantOptions(double); m != "" {
		t.Errorf("deux ensembles complets : mode %q, attendu aucun", m)
	}
}

func TestEnsemblesDOptionsDeVarianteSontDisjoints(t *testing.T) {
	vu := map[uint32]string{}
	for _, s := range ensemblesDOptionsDeVariante() {
		for _, h := range s.options {
			if m, ok := vu[h]; ok {
				t.Errorf("l'option %08x est dans %s et dans %s", h, m, s.mode)
			}
			vu[h] = s.mode
		}
	}
}

func TestModeDeLaCategorieEtFamilleDuMode(t *testing.T) {
	if m, ok := ModeOfCategory(15); !ok || m != ModeCTF {
		t.Errorf("categorie 15 : %q %v", m, ok)
	}
	for _, conteneur := range []int{0, 2, 9, 27} {
		if m, ok := ModeOfCategory(conteneur); ok {
			t.Errorf("categorie conteneur %d : nomme %q", conteneur, m)
		}
	}
	if FamilyOfMode(ModeSlayer) != "" || FamilyOfMode(ModeTotalControl) != ObjectiveTypeZone || FamilyOfMode(ModeLandGrab) != ObjectiveTypeZone {
		t.Error("famille d'un mode : table inattendue")
	}
}
