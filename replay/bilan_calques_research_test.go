//go:build research

package replay

// bilan_calques_research_test.go — COMBIEN DE CHAQUE CALQUE PUBLIE UN FILM, POUR COMPARER DEUX VERSIONS DU DECODEUR.
//
// Pour chaque film du parc, le test cuit le document de rejeu et compte, SANS dependre des types du paquet (il se
// compile donc aussi sur une version plus ancienne du decodeur) : chaque liste de premier niveau du document (tirs,
// touches, morts neutres, gestes, recharges, grenades, postures, usages d'equipement, objectifs, socles, pings,
// objets pousses, lignes de grappin, ...), et les tirs par source de position (`ps`, vide = echantillon du tireur).
// Une ligne par film, ses comptes en `cle=valeur` triees, puis une ligne de total. Le film n'est designe que par son
// identifiant court (8 caracteres) ; aucun xuid ni gamertag n'est ecrit.
//
// Il ne lit le parc que si DECODEUR_FILM_RACINE_DONNEES est posee (racine d'un depot qui porte
// `data/cache/film_chunks/<id>`, `data/cache/film_facts/halo_infinite/<id>.filmfacts.bin` et
// `data/titles/halo_infinite/reference/map_quant_bounds.json`). Un film sans faits cuits est compte et saute.
// Variables optionnelles :
//
//	BILAN_CALQUES_CHUNKS : dossier des chunks, quand il differe de `<racine>/data/cache/film_chunks`.
//	BILAN_CALQUES_FACTS  : dossier des faits cuits, quand il differe de `<racine>/data/cache/film_facts/halo_infinite`.
//	BILAN_CALQUES_FILMS  : identifiants courts separes par des virgules ou des espaces ; seuls ces films sont lus.
//	BILAN_CALQUES_MAX    : nombre maximal de films lus.
//
// METHODE DE COMPARAISON : deux lancements, la meme commande, sur deux arbres de travail (la version courante, puis le
// commit ed2b8b0 = v1.9.4 ou ce fichier est copie), sorties redirigees dans deux fichiers, puis `diff` des lignes
// `film ...`. Sur la version ancienne, une cle absente du document vaut 0.
//
//	DECODEUR_FILM_RACINE_DONNEES=<racine du depot de donnees> CGO_ENABLED=0 \
//	  go test -tags research -count=1 -timeout 7200s -v \
//	  -run '^TestBilanDesCalquesParFilm$' ./replay/ > bilan-<version>.txt

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/decodelock"
	"github.com/JGtm/halo-infinite-film-decoder/internal/depottest"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/memguard"
)

// comptesDuDocument : le nombre d'elements de chaque liste de premier niveau, et les tirs par source de position
// (cle `shots.ps=<source>`, `shots.ps=` pour l'echantillon du tireur).
func comptesDuDocument(t *testing.T, doc *ReplayDocument) map[string]int {
	t.Helper()
	octets, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("serialisation du document : %v", err)
	}
	var haut map[string]json.RawMessage
	if err := json.Unmarshal(octets, &haut); err != nil {
		t.Fatalf("relecture du document : %v", err)
	}
	out := map[string]int{}
	for cle, brut := range haut {
		var liste []json.RawMessage
		if json.Unmarshal(brut, &liste) == nil {
			out[cle] = len(liste)
		}
	}
	var tirs []struct {
		Ps string `json:"ps"`
	}
	if json.Unmarshal(haut["shots"], &tirs) == nil {
		for _, s := range tirs {
			out["shots.ps="+s.Ps]++
		}
	}
	return out
}

func ligneDeComptes(c map[string]int) string {
	cles := make([]string, 0, len(c))
	for k := range c {
		cles = append(cles, k)
	}
	slices.Sort(cles)
	parts := make([]string, 0, len(cles))
	for _, k := range cles {
		parts = append(parts, fmt.Sprintf("%s=%d", k, c[k]))
	}
	return strings.Join(parts, " ")
}

func TestBilanDesCalquesParFilm(t *testing.T) {
	if os.Getenv(depottest.EnvRacineDonnees) == "" {
		t.Skipf("%s absente : instrument saute, aucune lecture du parc", depottest.EnvRacineDonnees)
	}
	racine := depottest.Racine(t)
	cache := filepath.Join(racine, "data", "cache")
	films := cmpOr(os.Getenv("BILAN_CALQUES_CHUNKS"), filepath.Join(cache, "film_chunks"))
	faits := cmpOr(os.Getenv("BILAN_CALQUES_FACTS"), filepath.Join(cache, "film_facts", "halo_infinite"))
	cat, err := profile.LoadMapQuantCatalog(filepath.Join(racine, "data", "titles", "halo_infinite", "reference", "map_quant_bounds.json"))
	if err != nil {
		t.Fatalf("catalogue de bornes : %v", err)
	}
	entrees, err := os.ReadDir(films)
	if err != nil {
		t.Fatalf("dossier des films : %v", err)
	}
	filtre := map[string]bool{}
	for _, id := range strings.FieldsFunc(os.Getenv("BILAN_CALQUES_FILMS"), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		filtre[id] = true
	}
	limite := len(entrees)
	if v, err := strconv.Atoi(os.Getenv("BILAN_CALQUES_MAX")); err == nil && v > 0 {
		limite = v
	}
	decodelock.Prendre(t, cache, "bilan-calques", "parc")
	decodelock.BaisserLaPriorite(t, "bilan-calques")
	garde := memguard.Arm(t.Context(), "bilan-calques", 3,
		func(pic uint64) { panic(fmt.Sprintf("plafond memoire franchi : %d", pic)) })
	defer garde.Disarm()

	total := map[string]int{}
	lus, horsFiltre, sansFaits, refuses := 0, 0, 0, 0
	for _, e := range entrees {
		if !e.IsDir() || lus >= limite {
			continue
		}
		id := e.Name()
		court := idCourtDeConcordance(id)
		if len(filtre) > 0 && !filtre[court] && !filtre[id] {
			horsFiltre++
			continue
		}
		entry, ok := carteDuFilmConcordance(cat, faits, id)
		if !ok {
			sansFaits++
			continue
		}
		film, err := source.LoadDir(filepath.Join(films, id), nil)
		if err != nil {
			refuses++
			t.Logf("film %s : illisible", court)
			continue
		}
		doc, err := BuildFromFilm(context.Background(), id, "halo_infinite", film, Options{MapQuant: &entry})
		if err != nil {
			refuses++
			t.Logf("film %s : document refuse", court)
			continue
		}
		lus++
		c := comptesDuDocument(t, &doc)
		for k, v := range c {
			total[k] += v
		}
		t.Logf("film %s : %s", court, ligneDeComptes(c))
	}
	t.Logf("films lus %d, hors filtre %d, sans faits cuits (saut) %d, refuses %d", lus, horsFiltre, sansFaits, refuses)
	t.Logf("total : %s", ligneDeComptes(total))
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
