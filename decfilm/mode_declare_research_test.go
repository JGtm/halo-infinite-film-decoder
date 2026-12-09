//go:build research

package decfilm_test

// mode_declare_research_test.go — GATE DE LA DECISION D-16 : LE MODE DECLARE CONTRE LES SCRIPTS DU FILM.
//
// Le verdict « film de drapeau » est celui des scripts du film (un script d'evenements de drapeau, `...flagevents.lua`).
// Le mode declare (options de la variante du film, `decfilm.DeclaredModeOf`) est publie et ne decide rien. Cet instrument
// compte, sur le parc, les films dont les options de variante nomment le drapeau et que les scripts ne reconnaissent pas,
// et l'inverse ; il ecrit leur identifiant court. Une difference est un rapport a l'utilisateur (decision de jeu), jamais
// un changement de regle.
//
// Il compte aussi les films dont les options ne nomment aucun mode, et la repartition par mode declare : c'est la
// remesure, sur ce parc, de la table d'options que le mode declare lit (mesuree ailleurs sur 54 films).
//
// LA GameVariantCategory N'EST PAS LUE : elle vient des statistiques de match, que le film ne porte pas. Le mode compte ici
// est donc celui des seules options de la variante ([decfilm.DeclaredModeOf] avec la categorie 0).
//
// Il ne lit le parc que si DECODEUR_FILM_RACINE_DONNEES est posee (racine qui porte `data/cache/film_chunks/<id>`). Un film
// a la fois, sous le verrou de decodage et le plafond memoire. Sortie : le journal du test, un film n'y figure que par son
// identifiant court (8 caracteres).
//
//	DECODEUR_FILM_RACINE_DONNEES=<racine du depot de donnees> CGO_ENABLED=0 \
//	  go test -tags research -count=1 -timeout 7200s -v \
//	  -run '^TestModeDeclareContreScriptsDuFilm$' ./decfilm/
//
// MODE_DECLARE_MAX (optionnelle) borne le nombre de films lus, pour un essai.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/internal/decodelock"
	"github.com/JGtm/halo-infinite-film-decoder/internal/depottest"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/memguard"
)

func idCourt(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func TestModeDeclareContreScriptsDuFilm(t *testing.T) {
	if os.Getenv(depottest.EnvRacineDonnees) == "" {
		t.Skipf("%s absente : instrument saute, aucune lecture du parc", depottest.EnvRacineDonnees)
	}
	racine := depottest.Racine(t)
	cache := filepath.Join(racine, "data", "cache")
	films := filepath.Join(cache, "film_chunks")
	if v := os.Getenv("MODE_DECLARE_CHUNKS"); v != "" { // dossier des chunks quand l'archive des films n'est pas sous la racine
		films = v
	}
	entrees, err := os.ReadDir(films)
	if err != nil {
		t.Fatalf("dossier des films : %v", err)
	}
	limite := len(entrees)
	if v, err := strconv.Atoi(os.Getenv("MODE_DECLARE_MAX")); err == nil && v > 0 {
		limite = v
	}
	decodelock.Prendre(t, cache, "mode-declare", "parc")
	decodelock.BaisserLaPriorite(t, "mode-declare")
	garde := memguard.Arm(t.Context(), "mode-declare", 3,
		func(pic uint64) { panic(fmt.Sprintf("plafond memoire franchi : %d", pic)) })
	defer garde.Disarm()

	parMode := map[string]int{}
	var ctfSansScript, scriptSansCtf, sansChunk0, refuses []string
	lus := 0
	for _, e := range entrees {
		if !e.IsDir() || lus >= limite {
			continue
		}
		id := e.Name()
		dir := filepath.Join(films, id)
		chunk0, err := decfilm.ReadFilmChunk(dir, 0)
		if err != nil {
			sansChunk0 = append(sansChunk0, idCourt(id))
			continue
		}
		film, err := source.LoadDir(dir, nil)
		if err != nil {
			refuses = append(refuses, idCourt(id))
			continue
		}
		lus++
		mode := decfilm.DeclaredModeOf(0, chunk0)
		nom := mode.Mode
		if nom == "" {
			nom = "(aucun)"
		}
		parMode[nom]++
		scriptDeDrapeau := false
		for _, s := range grammar.ScanScriptsDuFilm(film) {
			if strings.HasSuffix(s, "flagevents.lua") {
				scriptDeDrapeau = true
			}
		}
		switch ctf := mode.Mode == decfilm.ModeCTF; {
		case ctf && !scriptDeDrapeau:
			ctfSansScript = append(ctfSansScript, idCourt(id))
		case !ctf && scriptDeDrapeau:
			scriptSansCtf = append(scriptSansCtf, fmt.Sprintf("%s(%s)", idCourt(id), nom))
		}
		t.Logf("film %s : mode des options %s, script de drapeau %v", idCourt(id), nom, scriptDeDrapeau)
	}
	slices.Sort(ctfSansScript)
	slices.Sort(scriptSansCtf)
	var b strings.Builder
	fmt.Fprintf(&b, "\nfilms lus %d, chunk 0 illisible %d, refuses %d\nrepartition par mode des options :\n", lus, len(sansChunk0), len(refuses))
	modes := make([]string, 0, len(parMode))
	for m := range parMode {
		modes = append(modes, m)
	}
	slices.Sort(modes)
	for _, m := range modes {
		fmt.Fprintf(&b, "  %-14s %d\n", m, parMode[m])
	}
	fmt.Fprintf(&b, "drapeau par les options, pas par les scripts : %d %v\n", len(ctfSansScript), ctfSansScript)
	fmt.Fprintf(&b, "drapeau par les scripts, pas par les options : %d %v\n", len(scriptSansCtf), scriptSansCtf)
	t.Log(b.String())
}
