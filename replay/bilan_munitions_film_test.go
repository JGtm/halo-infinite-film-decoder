package replay

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
)

// munitionsFilmsEnv nomme le dossier des films (un sous-dossier de chunks par film) que lisent les tests de ce fichier. Hors integration
// continue : les films ne sont pas dans le depot.
const munitionsFilmsEnv = "PORTE_FILMS"

// tirsExactsDuRayon assemble le film `film` sur la carte `carte` et rend, tries, les tirs exacts du Rayon de Sentinelle de chaque joueur.
// Sans PORTE_FILMS, le test est saute.
func tirsExactsDuRayon(t *testing.T, film, carte string) []int {
	t.Helper()
	racine := os.Getenv(munitionsFilmsEnv)
	if racine == "" {
		t.Skipf("%s non defini : film temoin absent", munitionsFilmsEnv)
	}
	cat, err := profile.LoadMapQuantCatalog(bornesDeCartes(t))
	if err != nil {
		t.Fatal(err)
	}
	entry, err := cat.Lookup(carte)
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := source.LoadDir(filepath.Join(racine, film), nil)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := BuildFromFilm(context.Background(), "temoin-rayon", "halo_infinite", chunks, Options{MapQuant: &entry})
	if err != nil {
		t.Fatal(err)
	}
	var rayon []int
	for _, s := range doc.ShotStats {
		for _, w := range s.Weapons {
			if strings.HasPrefix(w.Weapon, "0xA0955E9E") && w.ShotsApprox == 0 {
				rayon = append(rayon, w.Shots)
			}
		}
	}
	slices.Sort(rayon)
	return rayon
}

// TestLaPremiereVieDuFilmTemoinCompteSonRayon : sur le film temoin `31d5e7e7` (Fiesta, HI_1_13_0, carte Forbidden), les premieres vies
// n'ont pas de dotation de naissance lue ; les images-cles admises nomment l'arme de chaque emplacement, et un joueur nait avec le Rayon
// de Sentinelle. Sans ces images-cles, ses tirs de la premiere vie ne comptaient pas : 159 tirs du Rayon pour 452 dans le reste de
// l'API. Avec elles, 442.
//
//	PORTE_FILMS=<archive des films>/film_chunks go test ./replay/ -run '^TestLaPremiereVieDuFilmTemoinCompteSonRayon$' -count=1
func TestLaPremiereVieDuFilmTemoinCompteSonRayon(t *testing.T) {
	rayon := tirsExactsDuRayon(t, "31d5e7e7", "forbidden")
	if len(rayon) == 0 || rayon[len(rayon)-1] != 442 {
		t.Fatalf("tirs exacts du Rayon par joueur %v : attendu 442 pour le joueur ne avec le Rayon (159 sans les images-cles)", rayon)
	}
}

// TestLeRayonDuFilmTemoinSArreteALaFinDuMatch : sur le film temoin `f447bb2d` (carte Forge sur la base Argyle), un joueur tire au Rayon
// pendant la queue du film, apres la fin du match : 220 baisses du chargeur. L'API ne les compte pas (1 331 tirs dans le reste de l'API) ;
// avec elles, le bilan en donnait 1 543.
//
//	PORTE_FILMS=<archive des films>/film_chunks go test ./replay/ -run '^TestLeRayonDuFilmTemoinSArreteALaFinDuMatch$' -count=1
func TestLeRayonDuFilmTemoinSArreteALaFinDuMatch(t *testing.T) {
	rayon := tirsExactsDuRayon(t, "f447bb2d", "argyle")
	if !slices.Contains(rayon, 1323) || slices.Contains(rayon, 1543) {
		t.Fatalf("tirs exacts du Rayon par joueur %v : attendu 1 323 pour le joueur qui tire apres la fin (1 543 avec la queue du film)", rayon)
	}
}
