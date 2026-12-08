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

// munitionsFilmsEnv nomme le dossier des films (un sous-dossier de chunks par film) que lit
// [TestLaPremiereVieDuFilmTemoinCompteSonRayon]. Hors integration continue : le film n est pas dans le depot.
const munitionsFilmsEnv = "PORTE_FILMS"

// TestLaPremiereVieDuFilmTemoinCompteSonRayon : sur le film temoin `31d5e7e7` (Fiesta, HI_1_13_0, carte Forbidden), les premieres vies
// n'ont pas de dotation de naissance lue ; les images-cles admises nomment l'arme de chaque emplacement, et un joueur nait avec le Rayon
// de Sentinelle. Sans ces images-cles, ses tirs de la premiere vie ne comptaient pas : 159 tirs du Rayon pour 452 dans le reste de
// l'API. Avec elles, 442.
//
//	PORTE_FILMS=<archive des films>/film_chunks go test ./replay/ -run '^TestLaPremiereVieDuFilmTemoinCompteSonRayon$' -count=1
func TestLaPremiereVieDuFilmTemoinCompteSonRayon(t *testing.T) {
	racine := os.Getenv(munitionsFilmsEnv)
	if racine == "" {
		t.Skipf("%s non defini : film temoin absent", munitionsFilmsEnv)
	}
	cat, err := profile.LoadMapQuantCatalog(bornesDeCartes(t))
	if err != nil {
		t.Fatal(err)
	}
	entry, err := cat.Lookup("forbidden")
	if err != nil {
		t.Fatal(err)
	}
	film, err := source.LoadDir(filepath.Join(racine, "31d5e7e7"), nil)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := BuildFromFilm(context.Background(), "temoin-rayon", "halo_infinite", film, Options{MapQuant: &entry})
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
	if len(rayon) == 0 || rayon[len(rayon)-1] != 442 {
		t.Fatalf("tirs exacts du Rayon par joueur %v : attendu 442 pour le joueur ne avec le Rayon (159 sans les images-cles)", rayon)
	}
}
