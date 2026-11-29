package replay

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/variantoption"
)

// idAvecOptions rend une identite dont la variante est lue et pose les options `opts`.
func idAvecOptions(opts ...profile.OptionDeVariante) *profile.FilmIdentity {
	return &profile.FilmIdentity{InfosDeMatch: profile.InfosDeMatch{VarianteLue: true, Options: opts}}
}

// Une option dont la table prouve le nom se publie nommee, une autre avec son seul hachage, dans l ordre du film ; le genre dit
// si la valeur est un booleen ou un nombre.
// MUTATIONS : la table non consultee, l ordre trie, le genre ignore -> ROUGE.
func TestRegles_OptionsNommeesOuSeulementHachees(t *testing.T) {
	nommee := variantoption.Hash("SlayerOptions_scorePerKill")
	r := rulesOf(idAvecOptions(
		profile.OptionDeVariante{Hachage: 0x00000001, Genre: profile.OptionNombre, Valeur: 5},
		profile.OptionDeVariante{Hachage: nommee, Genre: profile.OptionNombre, Valeur: 2.5},
		profile.OptionDeVariante{Hachage: variantoption.Hash("CTFOptions_instantTouchReturnEnabled"), Genre: profile.OptionBooleenne, Valeur: 1},
	))
	if r.vide() {
		t.Fatal("des options sont des regles : le bloc ne doit pas etre vide")
	}
	want := []RuleOption{
		{Hash: "0x00000001", Kind: RuleOptionNumber, Value: 5},
		{Hash: "0x185f4770", Kind: RuleOptionNumber, Value: 2.5, Name: "SlayerOptions_scorePerKill"},
		{Hash: "0x6d597d79", Kind: RuleOptionBool, Value: 1, Name: "CTFOptions_instantTouchReturnEnabled"},
	}
	got := r.lesOptions()
	if len(got) != len(want) {
		t.Fatalf("options %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("option %d : %+v, attendu %+v", i, got[i], want[i])
		}
	}
	b, err := json.Marshal(got[0])
	if err != nil || strings.Contains(string(b), "name") || !strings.Contains(string(b), `"hash":"0x00000001"`) {
		t.Errorf("une option sans nom ne publie que son hachage : %s (%v)", b, err)
	}
}

// Le compteur dit les options lues, nommees et sans nom, et se pose sur la couverture du document des que la variante est lue,
// meme sans aucune option ; il est absent quand la variante n est pas lue.
// MUTATIONS : un nom compte deux fois, la couverture posee sans variante lue -> ROUGE.
func TestRegles_CompteurDesOptions(t *testing.T) {
	cas := []struct {
		nom  string
		id   *profile.FilmIdentity
		want *RulesCoverage
	}{
		{"deux nommees, une sans nom", idAvecOptions(
			profile.OptionDeVariante{Hachage: 0x2b16b76f, Genre: profile.OptionNombre, Valeur: 24},
			profile.OptionDeVariante{Hachage: 0x185f4770, Genre: profile.OptionNombre, Valeur: 1},
			profile.OptionDeVariante{Hachage: 0xdeadbeef, Genre: profile.OptionBooleenne, Valeur: 0},
		), &RulesCoverage{Options: RuleOptionsCoverage{Read: 3, Named: 2, Unnamed: 1}}},
		{"variante lue sans option", idAvecOptions(), &RulesCoverage{}},
		{"variante non lue", &profile.FilmIdentity{}, nil},
		{"sans identite", nil, nil},
	}
	for _, c := range cas {
		a := &assemblage{opt: Options{FilmIdentity: c.id}}
		a.doc.Coverage = &Coverage{}
		a.poserLesRegles()
		got := a.doc.Coverage.Rules
		switch {
		case c.want == nil && got != nil:
			t.Errorf("%s : %+v, attendu absent", c.nom, *got)
		case c.want != nil && (got == nil || *got != *c.want):
			t.Errorf("%s : %v, attendu %+v", c.nom, got, *c.want)
		case got != nil && got.Options.Read != got.Options.Named+got.Options.Unnamed:
			t.Errorf("%s : lus %d != nommes %d + sans nom %d", c.nom, got.Options.Read, got.Options.Named, got.Options.Unnamed)
		}
	}
}

// Le hachage du delai de retour du drapeau, que le decodeur lit pour `flagReturnS`, est celui de la table : un seul nom, une
// seule preuve.
func TestRegles_HachageDuDelaiDeRetourEstDansLaTable(t *testing.T) {
	if n, ok := variantoption.Name(hachageDelaiDeRetourDuDrapeau); !ok || n != "CTFOptions_FlagReturnTime" {
		t.Errorf("Name(%08x) = %q, %v", hachageDelaiDeRetourDuDrapeau, n, ok)
	}
}

// MatchRules reste comparable (`==`, cle de table) : la promesse de la v1 l exige, et `Options` est un pointeur pour cela.
// La forme JSON de `options` est celle d une tranche, et absente sans option.
func TestRegles_RestentComparablesEtLaFormeJSONEstUneListe(t *testing.T) {
	var zero MatchRules
	if zero != (MatchRules{}) {
		t.Fatal("deux regles vides doivent etre egales")
	}
	_ = map[MatchRules]struct{}{zero: {}}

	r := rulesOf(idAvecOptions(profile.OptionDeVariante{Hachage: 0x00000001, Genre: profile.OptionNombre, Valeur: 5}))
	b, err := json.Marshal(r)
	if err != nil || string(b) != `{"options":[{"hash":"0x00000001","kind":"number","value":5}]}` {
		t.Errorf("forme JSON des regles : %s (%v)", b, err)
	}
	var retour MatchRules
	if err := json.Unmarshal(b, &retour); err != nil || len(retour.lesOptions()) != 1 {
		t.Errorf("relecture : %+v (%v)", retour, err)
	}
	vide, err := json.Marshal(rulesOf(idAvecOptions()))
	if err != nil || string(vide) != `{}` {
		t.Errorf("sans option, `options` est absent : %s (%v)", vide, err)
	}
}
