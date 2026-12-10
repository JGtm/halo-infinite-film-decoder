//go:build research

package replay

// concordance_categorie_mort_research_test.go — LA CATEGORIE DU DEGAT CONCORDE-T-ELLE AVEC CELLE DE LA MORT ?
//
// La categorie d'un message de degat (`hits[].category`, regle de la premiere categorie non nulle du groupe) est le modificateur de
// rapport de degat que le dead-state de la victime porte aussi pour un kill (`killsource.Kill.Source.Category`). Sur une TOUCHE FATALE,
// les deux devraient dire la meme chose. Cet instrument mesure l'accord, VENTILE PAR BUILD (version du jeu lue dans le film) : pour
// chaque build, les morts appariees, egales, differentes (tableau categorie du degat x categorie de la mort) et les morts sans touche
// appariee.
//
// Appariement : un kill du fil (tueur et victime HUMAINS, tous deux nommes au roster du film) est apparie a la DERNIERE touche
// publiee du meme tireur sur la meme victime dont l'instant, sur l'horloge du fil des morts (`originMs` + frame x pas), tombe dans
// [mort - 3 s ; mort + 0,5 s]. Les morts de bot ou sans tueur sont comptees a part, non evaluees.
//
// Il ne lit le parc que si DECODEUR_FILM_RACINE_DONNEES est posee (racine d'un depot qui porte `data/cache/film_chunks/<id>`,
// `data/cache/film_facts/halo_infinite/<id>.filmfacts.bin` et `data/titles/halo_infinite/reference/map_quant_bounds.json`). Un film sans
// faits cuits est compte et saute. Un film a la fois, sous le verrou de decodage et le plafond memoire. Sortie : le journal du test,
// sans xuid ni gamertag ; un film n'y figure que par son identifiant court (8 caracteres).
//
// CONCORDANCE_FILMS (optionnelle) : liste d'identifiants courts separes par des virgules ou des espaces ; seuls ces films sont lus
// (les 35 films de la mesure du genre 30, puis une vingtaine de recents). CONCORDANCE_MAX (optionnelle) borne le nombre de films lus.
//
//	DECODEUR_FILM_RACINE_DONNEES=<racine du depot de donnees> CGO_ENABLED=0 \
//	  go test -tags research -count=1 -timeout 7200s -v \
//	  -run '^TestConcordanceCategorieDegatCategorieMort$' ./replay/

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/decodelock"
	"github.com/JGtm/halo-infinite-film-decoder/internal/depottest"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/killsource"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/memguard"
)

const (
	fenetreAvantLaMortMS = 3000
	fenetreApresLaMortMS = 500
	categorieAucune      = "None"
)

// concordanceDuBuild : les comptes d'un build.
type concordanceDuBuild struct {
	films         int
	morts         int // morts du fil evaluables (tueur et victime humains, nommes au roster)
	nonEvaluables int // morts de bot, sans tueur, ou dont un nom n'est pas au roster
	sansTouche    int // evaluables, sans touche appariee
	appariees     int
	egales        int
	croisement    map[[2]string]int // [categorie du degat, categorie de la mort] -> morts
}

// nomsAuRoster : gamertag du film -> xuid (en memoire seulement, jamais ecrit).
func nomsAuRoster(roster []RosterEntry) map[string]string {
	out := map[string]string{}
	for _, e := range roster {
		if e.Name != "" && e.XUID != "" {
			out[e.Name] = e.XUID
		}
	}
	return out
}

// derniereToucheFatale rend la categorie de la derniere touche du tireur sur la victime dans la fenetre de la mort.
func derniereToucheFatale(doc *ReplayDocument, tireur, victime string, mortMS int64) (string, bool) {
	var (
		trouvee bool
		cat     string
		dernier int64
	)
	for _, h := range doc.Hits {
		if h.Shooter != tireur || h.Victim != victime {
			continue
		}
		ms := *doc.OriginMs + int64(h.T)*int64(doc.FrameIntervalMS)
		if ms < mortMS-fenetreAvantLaMortMS || ms > mortMS+fenetreApresLaMortMS || (trouvee && ms < dernier) {
			continue
		}
		trouvee, dernier, cat = true, ms, h.Category
	}
	if cat == "" {
		cat = categorieAucune
	}
	return cat, trouvee
}

func TestConcordanceCategorieDegatCategorieMort(t *testing.T) {
	if os.Getenv(depottest.EnvRacineDonnees) == "" {
		t.Skipf("%s absente : instrument saute, aucune lecture du parc", depottest.EnvRacineDonnees)
	}
	racine := depottest.Racine(t)
	cache := filepath.Join(racine, "data", "cache")
	films := filepath.Join(cache, "film_chunks")
	if v := os.Getenv("CONCORDANCE_CHUNKS"); v != "" { // dossier des chunks quand l'archive des films n'est pas sous la racine
		films = v
	}
	faits := filepath.Join(cache, "film_facts", "halo_infinite")
	cat, err := profile.LoadMapQuantCatalog(filepath.Join(racine, "data", "titles", "halo_infinite", "reference", "map_quant_bounds.json"))
	if err != nil {
		t.Fatalf("catalogue de bornes : %v", err)
	}
	entrees, err := os.ReadDir(films)
	if err != nil {
		t.Fatalf("dossier des films : %v", err)
	}
	filtre := map[string]bool{}
	for _, id := range strings.FieldsFunc(os.Getenv("CONCORDANCE_FILMS"), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		filtre[id] = true
	}
	limite := len(entrees)
	if v, err := strconv.Atoi(os.Getenv("CONCORDANCE_MAX")); err == nil && v > 0 {
		limite = v
	}
	decodelock.Prendre(t, cache, "concordance-categorie", "parc")
	decodelock.BaisserLaPriorite(t, "concordance-categorie")
	garde := memguard.Arm(t.Context(), "concordance-categorie", 3,
		func(pic uint64) { panic(fmt.Sprintf("plafond memoire franchi : %d", pic)) })
	defer garde.Disarm()

	parBuild := map[string]*concordanceDuBuild{}
	lus, horsFiltre, sansFaits, refuses, sansOrigine := 0, 0, 0, 0, 0
	for _, e := range entrees {
		if !e.IsDir() || lus >= limite {
			continue
		}
		id := e.Name()
		if len(filtre) > 0 && !filtre[idCourtDeConcordance(id)] && !filtre[id] {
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
			t.Logf("film %s : illisible", idCourtDeConcordance(id))
			continue
		}
		build := "(build illisible)"
		if reg, ok := grammar.FilmRegistryChunk(film); ok {
			if ident, err := grammar.ReadFilmIdentity(reg); err == nil && ident.Build != "" {
				build = ident.Build
			}
		}
		opts := killsource.DefaultOptions()
		opts.Carte = &entry
		res, err := killsource.Decode(context.Background(), id, film, &opts)
		if err != nil {
			refuses++
			t.Logf("film %s : decodage des kills refuse", idCourtDeConcordance(id))
			continue
		}
		doc, err := BuildFromFilm(context.Background(), id, "halo_infinite", film, Options{MapQuant: &entry})
		if err != nil || doc.OriginMs == nil || doc.FrameIntervalMS <= 0 {
			sansOrigine++
			t.Logf("film %s : document sans origine ou refuse", idCourtDeConcordance(id))
			continue
		}
		lus++
		c := parBuild[build]
		if c == nil {
			c = &concordanceDuBuild{croisement: map[[2]string]int{}}
			parBuild[build] = c
		}
		c.films++
		noms := nomsAuRoster(doc.Roster)
		for _, k := range res.Kills {
			tireur, okT := noms[k.Feed.Killer]
			victime, okV := noms[k.Victim]
			if !k.Feed.Present || k.Feed.Killer == "" || !okT || !okV {
				c.nonEvaluables++
				continue
			}
			c.morts++
			degat, trouvee := derniereToucheFatale(&doc, tireur, victime, int64(k.TimeMS))
			if !trouvee {
				c.sansTouche++
				continue
			}
			mort := k.Source.Category.Name()
			c.appariees++
			if degat == mort {
				c.egales++
			}
			c.croisement[[2]string{degat, mort}]++
		}
		t.Logf("film %s (%s) : %d kills du fil", idCourtDeConcordance(id), build, len(res.Kills))
	}
	t.Log(ecrireConcordance(parBuild, lus, horsFiltre, sansFaits, refuses, sansOrigine))
}

func idCourtDeConcordance(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// carteDuFilmConcordance : l'entree de catalogue de la carte d'un film, lue dans l'en-tete de ses faits cuits.
func carteDuFilmConcordance(cat *profile.MapQuantCatalog, faits, id string) (profile.MapQuantEntry, bool) {
	blob, err := os.ReadFile(filepath.Join(faits, id+".filmfacts.bin")) //nolint:gosec // mesure
	if err != nil {
		return profile.MapQuantEntry{}, false
	}
	module, ok := moduleDeCarteDesFaits(blob)
	if !ok {
		return profile.MapQuantEntry{}, false
	}
	for _, m := range cat.Maps {
		if m.Module == module {
			return m, true
		}
	}
	return profile.MapQuantEntry{}, false
}

// moduleDeCarteDesFaits lit le module de carte de l'en-tete des faits SANS exiger le schema courant : les faits cuits du parc sont
// ecrits par la version publiee du decodeur, et seule la carte sert aux instruments. L'en-tete garde la meme disposition d'un schema
// a l'autre (le schema decrit les sections qui suivent).
func moduleDeCarteDesFaits(blob []byte) (string, bool) {
	if len(blob) < len(magieFaitsDeFilm) || string(blob[:len(magieFaitsDeFilm)]) != magieFaitsDeFilm {
		return "", false
	}
	r := &greader{b: blob, off: len(magieFaitsDeFilm)}
	_, _, _ = r.u(), r.u(), r.u()
	_ = decodeCouvertureDuDecodeur(r)
	module := r.str()
	return module, r.err == nil && module != ""
}

// ecrireConcordance : un bloc par build, le tableau degat x mort du plus frequent au plus rare.
func ecrireConcordance(parBuild map[string]*concordanceDuBuild, lus, horsFiltre, sansFaits, refuses, sansOrigine int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\nfilms lus %d, hors filtre %d, sans faits cuits (saut) %d, refuses %d, sans origine %d\n", lus, horsFiltre, sansFaits, refuses, sansOrigine)
	builds := make([]string, 0, len(parBuild))
	for k := range parBuild {
		builds = append(builds, k)
	}
	slices.Sort(builds)
	for _, build := range builds {
		c := parBuild[build]
		fmt.Fprintf(&b, "\nbuild %s : %d film(s), %d mort(s) evaluable(s), %d non evaluable(s)\n", build, c.films, c.morts, c.nonEvaluables)
		fmt.Fprintf(&b, "  sans touche appariee %d ; appariees %d dont egales %d, differentes %d\n", c.sansTouche, c.appariees, c.egales, c.appariees-c.egales)
		cles := make([][2]string, 0, len(c.croisement))
		for k := range c.croisement {
			cles = append(cles, k)
		}
		slices.SortFunc(cles, func(x, y [2]string) int {
			return cmp.Or(cmp.Compare(c.croisement[y], c.croisement[x]), cmp.Compare(x[0], y[0]), cmp.Compare(x[1], y[1]))
		})
		fmt.Fprintf(&b, "  categorie du degat\tcategorie de la mort\tmorts\n")
		for _, k := range cles {
			marque := ""
			if k[0] != k[1] {
				marque = "  <- differente"
			}
			fmt.Fprintf(&b, "  %s\t%s\t%d%s\n", k[0], k[1], c.croisement[k], marque)
		}
	}
	return b.String()
}
