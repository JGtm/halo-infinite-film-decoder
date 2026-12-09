//go:build research

package replay

// ventilation_source_victime_research_test.go — QUELS TAGS PORTENT LES LIGNES `source-victime` ET
// `source-autre-joueur` ?
//
// La source de la victime lue au paquet de la ligne du fil admet tout tag du catalogue des degats
// (`killsource.selfSourceAuPaquet`), y compris sous 0x10000 ; seuls deux tags de cette zone sont
// justifies par une mesure. Cet instrument ventile, sur le parc, les lignes publiees des deux
// origines par tag de la source retenue et par classe de `damagetag/data/labels.tsv`, pour decider
// s il faut resserrer le test.
//
// Il ne lit le parc que si DECODEUR_FILM_RACINE_DONNEES est posee (racine d un depot qui porte
// `data/cache/film_chunks/<id>`, `data/cache/film_facts/halo_infinite/<id>.filmfacts.bin` et
// `data/titles/halo_infinite/reference/map_quant_bounds.json`). La carte de chaque film vient de
// l en-tete de ses faits cuits (module de la carte) : un film sans faits est compte et saute, pas
// decode sans carte. Un film a la fois, sous le verrou de decodage et le plafond memoire.
//
// Sortie : le journal du test, sans xuid ni gamertag ; un film n y figure que par son identifiant
// court. Les lignes sont ecrites a la fin ; un compte par film est ecrit au fil de l eau.
//
//	DECODEUR_FILM_RACINE_DONNEES=<racine du depot de donnees> CGO_ENABLED=0 \
//	  go test -tags research -count=1 -timeout 7200s -v \
//	  -run '^TestVentilationSourceVictimeParTag$' ./replay/
//
// KS_VENTIL_MAX (optionnelle) borne le nombre de films lus, pour un essai.
// KS_VENTIL_FILMS (optionnelle) designe le dossier des chunks quand l archive des films n est pas
// sous la racine (reglage `film_archive_dir` de l hote).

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

	"github.com/JGtm/halo-infinite-film-decoder/damagetag"
	"github.com/JGtm/halo-infinite-film-decoder/internal/decodelock"
	"github.com/JGtm/halo-infinite-film-decoder/internal/depottest"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/killsource"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/memguard"
)

// ventilCle : une ligne du tableau final.
type ventilCle struct {
	origine killsource.Origin
	tag     uint32
}

// ventilCompte : lignes publiees et films distincts pour une cle.
type ventilCompte struct {
	lignes int
	films  map[string]bool
}

// classeDuTag : la classe de `labels.tsv`, ou HORS_TABLE quand le tag n y figure pas.
func classeDuTag(tag uint32) string {
	if l, ok := damagetag.Lookup(tag); ok {
		return string(l.Class)
	}
	return "HORS_TABLE"
}

// carteDuFilm : l entree de catalogue de la carte d un film, lue dans l en-tete de ses faits cuits.
func carteDuFilm(cat *profile.MapQuantCatalog, faits, id string) (profile.MapQuantEntry, bool) {
	blob, err := os.ReadFile(filepath.Join(faits, id+".filmfacts.bin")) //nolint:gosec // mesure
	if err != nil {
		return profile.MapQuantEntry{}, false
	}
	entete, err := DecodeFilmFactsEntete(blob)
	if err != nil {
		return profile.MapQuantEntry{}, false
	}
	for _, m := range cat.Maps {
		if m.Module == entete.MapModule {
			return m, true
		}
	}
	return profile.MapQuantEntry{}, false
}

func TestVentilationSourceVictimeParTag(t *testing.T) {
	if os.Getenv(depottest.EnvRacineDonnees) == "" {
		t.Skipf("%s absente : instrument saute, aucune lecture du parc", depottest.EnvRacineDonnees)
	}
	racine := depottest.Racine(t)
	cache := filepath.Join(racine, "data", "cache")
	films := filepath.Join(cache, "film_chunks")
	if v := os.Getenv("KS_VENTIL_FILMS"); v != "" {
		films = v
	}
	faits := filepath.Join(cache, "film_facts", "halo_infinite")
	cat, err := profile.LoadMapQuantCatalog(filepath.Join(racine, "data", "titles", "halo_infinite",
		"reference", "map_quant_bounds.json"))
	if err != nil {
		t.Fatalf("catalogue de bornes : %v", err)
	}
	entrees, err := os.ReadDir(films)
	if err != nil {
		t.Fatalf("dossier des films : %v", err)
	}
	limite := len(entrees)
	if v, err := strconv.Atoi(os.Getenv("KS_VENTIL_MAX")); err == nil && v > 0 {
		limite = v
	}
	decodelock.Prendre(t, cache, "ventilation-source-victime", "parc")
	decodelock.BaisserLaPriorite(t, "ventilation-source-victime")
	garde := memguard.Arm(t.Context(), "ventilation-source-victime", 3,
		func(pic uint64) { panic(fmt.Sprintf("plafond memoire franchi : %d", pic)) })
	defer garde.Disarm()

	tableau := map[ventilCle]*ventilCompte{}
	lus, sansCarte, refuses := 0, 0, 0
	for _, e := range entrees {
		if !e.IsDir() || lus >= limite {
			continue
		}
		id := e.Name()
		entry, ok := carteDuFilm(cat, faits, id)
		if !ok {
			sansCarte++
			continue
		}
		film, err := source.LoadDir(filepath.Join(films, id), nil)
		if err != nil {
			refuses++
			t.Logf("film %s : illisible", id)
			continue
		}
		opts := killsource.DefaultOptions()
		opts.Carte = &entry
		res, err := killsource.Decode(context.Background(), id, film, &opts)
		if err != nil {
			refuses++
			t.Logf("film %s : decodage refuse", id)
			continue
		}
		lus++
		n := 0
		for _, k := range res.Kills {
			o := k.Read.Origin
			if o != killsource.OriginSelfSource && o != killsource.OriginOtherSource {
				continue
			}
			n++
			c := ventilCle{o, k.Source.Tag}
			if tableau[c] == nil {
				tableau[c] = &ventilCompte{films: map[string]bool{}}
			}
			tableau[c].lignes++
			tableau[c].films[id] = true
		}
		t.Logf("film %s : %d lignes des deux origines", id, n)
	}
	t.Log(ecrireVentilation(tableau, lus, sansCarte, refuses))
}

// ecrireVentilation : le tableau tag -> classe -> lignes, par origine, du plus frequent au plus rare.
func ecrireVentilation(tableau map[ventilCle]*ventilCompte, lus, sansCarte, refuses int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\nfilms decodes %d, sans carte (saut) %d, refuses %d\n", lus, sansCarte, refuses)
	for _, origine := range []killsource.Origin{killsource.OriginSelfSource, killsource.OriginOtherSource} {
		var cles []ventilCle
		total := 0
		for c, v := range tableau {
			if c.origine == origine {
				cles = append(cles, c)
				total += v.lignes
			}
		}
		slices.SortFunc(cles, func(a, c ventilCle) int {
			return cmp.Or(cmp.Compare(tableau[c].lignes, tableau[a].lignes), cmp.Compare(a.tag, c.tag))
		})
		fmt.Fprintf(&b, "\norigine %s : %d lignes\ntag\t\tzone\t\tclasse\t\t\tlignes\tfilms\n", origine, total)
		for _, c := range cles {
			zone := "sous 0x10000"
			if damagetag.Strong(c.tag) {
				zone = "fort"
			}
			fmt.Fprintf(&b, "%08x\t%s\t%s\t\t%d\t%d\n", c.tag, zone, classeDuTag(c.tag),
				tableau[c].lignes, len(tableau[c].films))
		}
	}
	return b.String()
}
