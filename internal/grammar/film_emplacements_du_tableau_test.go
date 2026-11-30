package grammar

// film_emplacements_du_tableau_test.go — LES DEFINITIONS D EMPLACEMENTS DU TABLEAU, CONTRE LE TEMOIN ET A L OCTET.
//
// Deux preuves : un message Bond ecrit a l octet (chaque champ a son id, un champ absent vaut zero, aucune liste sans
// la structure 21), puis les films du parc contre les sorties du temoin libfilmshell (OpenSpartan, MIT) — la liste lue
// par ce decodeur egale celle du temoin, champ par champ, sur les 47 films des builds `HI_1_12_0` et `HI_1_13_0`, et
// elle est absente des films qui n en portent pas.

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/chattername"
	"github.com/JGtm/halo-infinite-film-decoder/internal/depottest"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// definitionEcrite ecrit une definition de vecteur : un champ a zero n est pas ecrit (valeur par defaut du jeu).
func definitionEcrite(d profile.DefinitionDEmplacement) func(*bondEcrit) {
	return func(e *bondEcrit) {
		if d.ID != 0 {
			e.entier32(idsDeChampDEmplacement[champEmplacementID], int32(d.ID)) //nolint:gosec // vecteur de test
		}
		if d.Base != 0 {
			e.entier32(idsDeChampDEmplacement[champEmplacementBase], int32(d.Base))
		}
		if d.Agregation != 0 {
			e.entier32(idsDeChampDEmplacement[champEmplacementAgregation], int32(d.Agregation))
		}
		if d.Tri != 0 {
			e.entier32(idsDeChampDEmplacement[champEmplacementTri], int32(d.Tri))
		}
		if d.Affichage != 0 {
			e.entier32(idsDeChampDEmplacement[champEmplacementAffichage], int32(d.Affichage))
		}
		if d.Nom != "" {
			e.chaine(idsDeChampDEmplacement[champEmplacementNom], d.Nom)
		}
		if d.Precision != 0 {
			e.entier32(idsDeChampDEmplacement[champEmplacementPrecision], int32(d.Precision))
		}
	}
}

// bondAvecEmplacements ecrit une variante dont la structure 3 porte, au champ 21, la liste de definitions `ds`.
func bondAvecEmplacements(ds []profile.DefinitionDEmplacement) bondEcrit {
	var es []func(*bondEcrit)
	for _, d := range ds {
		es = append(es, definitionEcrite(d))
	}
	var b bondEcrit
	b.structure(func(t *bondEcrit) {
		t.listeDeStructures(1, func(v *bondEcrit) {
			v.champStructure(3, func(x *bondEcrit) {
				x.champStructure(21, func(d *bondEcrit) { d.listeDeStructures(0, es...) })
			})
		})
	})
	return b
}

// Chaque champ d une definition est lu a son id ; un champ absent vaut zero ; l ordre de la liste est conserve.
// MUTATIONS — un id decale, le nom lu comme l identifiant, la definition suivante qui reprend les valeurs de la
// precedente : ROUGES.
func TestEmplacementsDuTableauSeLisentChampParChamp(t *testing.T) {
	ds := []profile.DefinitionDEmplacement{
		{Nom: "Score", ID: 1216646048, Base: 2, Agregation: 1, Tri: -1, Affichage: 2, Precision: 3},
		{Nom: "RoundsWon"},
		{ID: 7, Affichage: 1},
		{Nom: "AccuracyPercentage", ID: 99, Base: 3, Precision: 2},
	}
	got := infosDe(t, bondAvecEmplacements(ds))
	if !got.VarianteLue {
		t.Fatalf("variante non lue : %+v", got)
	}
	if !reflect.DeepEqual(got.Emplacements, ds) {
		t.Errorf("definitions %+v, attendues %+v", got.Emplacements, ds)
	}
}

// Une variante sans la liste ne porte aucune definition : la liste est absente, pas vide, et rien n est devine.
func TestEmplacementsDuTableauAbsentsSansLaStructure21(t *testing.T) {
	got := infosDe(t, bondDeLaVarianteDesInfos(uneVarianteEcrite{nom: "Slayer d essai", score: p32(50)}))
	if !got.VarianteLue || got.Emplacements != nil {
		t.Errorf("sans structure 21 : %+v", got.Emplacements)
	}
}

// Une liste vide de la structure 21 est absente comme une liste que le film n ecrit pas.
func TestEmplacementsDuTableauListeVide(t *testing.T) {
	if got := infosDe(t, bondAvecEmplacements(nil)); got.Emplacements != nil {
		t.Errorf("liste vide : %+v", got.Emplacements)
	}
}

// Un nom qui n est pas de l UTF-8 n est pas rendu : la definition reste, son nom est vide.
func TestEmplacementsDuTableauNomIllisible(t *testing.T) {
	got := infosDe(t, bondAvecEmplacements([]profile.DefinitionDEmplacement{{Nom: "\xff\xfe", ID: 5}}))
	if len(got.Emplacements) != 1 || got.Emplacements[0].Nom != "" || got.Emplacements[0].ID != 5 {
		t.Errorf("nom illisible : %+v", got.Emplacements)
	}
}

// lireLeTemoin lit `testdata/emplacements_temoin.tsv` : les definitions du temoin par film, dans l ordre des rangs, et
// les films des builds sans definition.
func lireLeTemoin(t *testing.T) (defs map[string][]profile.DefinitionDEmplacement, sans []string) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "emplacements_temoin.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	defs = map[string][]profile.DefinitionDEmplacement{}
	entier := func(s string) int64 {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			t.Fatalf("entier %q : %v", s, err)
		}
		return v
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		switch {
		case strings.HasPrefix(sc.Text(), "#") || len(c) < 2:
		case c[0] == "SANS":
			sans = append(sans, c[1])
		case len(c) == 9:
			if rang := int(entier(c[1])); rang != len(defs[c[0]]) {
				t.Fatalf("film %s : rang %d hors de l ordre", c[0], rang)
			}
			defs[c[0]] = append(defs[c[0]], profile.DefinitionDEmplacement{Nom: c[2], Base: entier(c[3]),
				Agregation: entier(c[4]), Tri: entier(c[5]), Affichage: entier(c[6]), Precision: entier(c[7]),
				ID: uint32(entier(c[8]))}) //nolint:gosec // identifiant de 32 bits
		default:
			t.Fatalf("ligne du temoin illisible : %q", sc.Text())
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return defs, sans
}

// infosDuFilm lit les infos de match du chunk 0 d un film du parc ; `ok` faux quand le film n est pas sur le poste.
func infosDuFilm(t *testing.T, racine, film string) (infos profile.InfosDeMatch, err error, ok bool) {
	t.Helper()
	dir := filepath.Join(racine, "data", "cache", "film_chunks", film)
	if _, e := os.Stat(dir); e != nil {
		return infos, nil, false
	}
	chunk0, err := ReadFilmChunk(dir, 0)
	if err != nil {
		t.Fatalf("film %s : chunk 0 illisible : %v", film, err)
	}
	id, err := ReadFilmIdentity(chunk0)
	return id.InfosDeMatch, err, true
}

// LA PREUVE SUR FILM, EN DEUX TEMPS. (1) Sur les 47 films des builds `HI_1_12_0` et `HI_1_13_0` du parc, la liste que ce
// decodeur lit egale celle du temoin, champ par champ. (2) Sur les films que le temoin ne lit pas (builds `HI_1_8_0` a
// `HI_1_11_0` : sa recherche de la liste n y aboutit pas), la liste lue est confrontee a ELLE-MEME : l identifiant de chaque
// definition est le murmur3 de son nom en minuscules, et les huit premiers emplacements portent partout les memes noms. Une liste lue a un
// mauvais endroit ne passerait pas cette verification. Saute hors depot hote.
func TestEmplacementsDuTableauContreLeTemoinSurLesFilms(t *testing.T) {
	racine := depottest.Racine(t)
	defs, sans := lireLeTemoin(t)
	lus := 0
	for film, attendu := range defs {
		infos, err, ok := infosDuFilm(t, racine, film)
		if !ok {
			continue
		}
		if err != nil {
			t.Errorf("film %s : identite illisible : %v", film, err)
			continue
		}
		lus++
		if !reflect.DeepEqual(infos.Emplacements, attendu) {
			t.Errorf("film %s : %d definitions lues, %d du temoin (premier ecart : %s)", film,
				len(infos.Emplacements), len(attendu), premierEcart(infos.Emplacements, attendu))
		}
	}
	horsTemoin := 0
	for _, film := range sans {
		infos, err, ok := infosDuFilm(t, racine, film)
		if !ok {
			continue
		}
		if errors.Is(err, ErrNoFilmIdentity) {
			continue // pas de section d identification : la variante n est pas lue
		}
		if err != nil {
			t.Errorf("film %s : %v", film, err)
			continue
		}
		lus++
		horsTemoin++
		verifierLaListeSeVerifieElleMeme(t, film, infos.Emplacements)
	}
	if lus == 0 {
		t.Skip("aucun film du temoin sur ce poste")
	}
	t.Logf("%d films confrontes au temoin, dont %d que le temoin ne lit pas", lus, horsTemoin)
}

// verifierLaListeSeVerifieElleMeme : chaque identifiant est le murmur3 du nom en minuscules, et la tete de liste est celle de toutes les
// variantes (`Score`, `RoundsWon`, `RoundsTied`, `PersonalScore`, `Kills`, `Deaths`, `Assists`, `KDA`).
func verifierLaListeSeVerifieElleMeme(t *testing.T, film string, ds []profile.DefinitionDEmplacement) {
	t.Helper()
	tete := []string{"Score", "RoundsWon", "RoundsTied", "PersonalScore", "Kills", "Deaths", "Assists", "KDA"}
	if len(ds) < len(tete) {
		t.Errorf("film %s : %d definitions, au moins %d attendues", film, len(ds), len(tete))
		return
	}
	for i, d := range ds {
		if d.Nom == "" || chattername.Hash(strings.ToLower(d.Nom)) != d.ID {
			t.Errorf("film %s, rang %d : l identifiant %d n est pas le murmur3 de %q en minuscules", film, i, d.ID, d.Nom)
			return
		}
	}
	for i, nom := range tete {
		if ds[i].Nom != nom {
			t.Errorf("film %s, rang %d : %q, attendu %q", film, i, ds[i].Nom, nom)
		}
	}
}

// premierEcart decrit la premiere definition qui differe.
func premierEcart(got, want []profile.DefinitionDEmplacement) string {
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			return "rang " + strconv.Itoa(i) + " : " + got[i].Nom + " contre " + want[i].Nom
		}
	}
	return "longueurs"
}
