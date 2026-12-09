package replay

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/filmcache"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// TestLeGhostDuFilmTemoinRetrouveSesTours : sur le film temoin `0e809d10` (Team Slayer, HI_1_12_0, carte High Ground), deux joueurs tirent au
// Ghost, qui n'ecrit aucun tir ; chacun perd un tour de 256 dans sa numerotation avant la derniere ecriture du compteur de tirs du tableau
// des scores, qui le lit. Leur bilan passe de 494 et 260 tirs a 750 et 516 (l'API : 751 et 602), avec 256 tirs exacts sur la ligne du Ghost.
// Les tirs d'avant le premier tir ecrit, quand une rafale du Ghost le precede, vont ensuite au Ghost (2026-12-09) : le joueur a 516 passe a
// 602, et un troisieme joueur, de 174 a 274 (l'API : 274), toujours exacts.
// Le film est charge avec son manifeste (le tableau des scores se date par lui) et le statborg passe en entree, comme le fait l'hote.
//
//	PORTE_FILMS=<archive des films>/film_chunks go test ./replay/ -run '^TestLeGhostDuFilmTemoinRetrouveSesTours$' -count=1
func TestLeGhostDuFilmTemoinRetrouveSesTours(t *testing.T) {
	racine := os.Getenv(munitionsFilmsEnv)
	if racine == "" {
		t.Skipf("%s non defini : film temoin absent", munitionsFilmsEnv)
	}
	cat, err := profile.LoadMapQuantCatalog(bornesDeCartes(t))
	if err != nil {
		t.Fatal(err)
	}
	entry, err := cat.Lookup("High Ground")
	if err != nil {
		t.Fatal(err)
	}
	film, _, err := filmcache.LoadFilmDir(filepath.Join(racine, "0e809d10"))
	if err != nil {
		t.Fatal(err)
	}
	recs, _, _, _ := objectives.StatRecordsAvecReplis(film, "0e809d10")
	doc, err := BuildFromFilm(context.Background(), "temoin-ghost", "halo_infinite", film, Options{MapQuant: &entry, Score: &ScoreInput{Records: recs}})
	if err != nil {
		t.Fatal(err)
	}
	ghost := strings.ToUpper(VehicleWeaponKey(tagGhost)[2:])
	var totaux []int
	for _, s := range doc.ShotStats {
		for _, w := range s.Weapons {
			if strings.ToUpper(strings.TrimPrefix(w.Weapon, "0x")) == ghost {
				if w.ShotsApprox != 0 {
					t.Errorf("ligne du Ghost %+v : tirs exacts attendus", w)
				}
				totaux = append(totaux, s.Shots)
			}
		}
	}
	slices.Sort(totaux)
	if !slices.Equal(totaux, []int{274, 602, 750}) {
		t.Fatalf("tirs des joueurs au Ghost %v : attendu [274 602 750] (sans les tours : 260 et 494 ; sans les tirs d'avant : 174 et 516 ; l'API : 274, 602 et 751)", totaux)
	}
}

// TestLeFilmTemoinNeComptePasLeMessageDUneArmeInconnue : sur le film temoin `9b3b9c1a` (carte Thunderhead), un joueur tire 38 coups de
// Ghost avant son premier tir ecrit (numero 38), puis un message de tir d'une arme que le jeu ne connait pas (haut de l'identifiant a zero)
// porte le numero 80 entre ses tirs 42 et 43 d'un fusil. Compte, il ajoutait 38 tirs a cette arme et le tir 44 se lisait ensuite comme un
// tour de 220 : 621 tirs. Ecarte, le bilan rend 365 (l'API : 365), les 38 tirs du Ghost gardes et exacts.
//
//	PORTE_FILMS=<archive des films>/film_chunks go test ./replay/ -run '^TestLeFilmTemoinNeComptePasLeMessageDUneArmeInconnue$' -count=1
func TestLeFilmTemoinNeComptePasLeMessageDUneArmeInconnue(t *testing.T) {
	racine := os.Getenv(munitionsFilmsEnv)
	if racine == "" {
		t.Skipf("%s non defini : film temoin absent", munitionsFilmsEnv)
	}
	cat, err := profile.LoadMapQuantCatalog(bornesDeCartes(t))
	if err != nil {
		t.Fatal(err)
	}
	entry, err := cat.Lookup("Thunderhead")
	if err != nil {
		t.Fatal(err)
	}
	film, _, err := filmcache.LoadFilmDir(filepath.Join(racine, "9b3b9c1a"))
	if err != nil {
		t.Fatal(err)
	}
	recs, _, _, _ := objectives.StatRecordsAvecReplis(film, "9b3b9c1a")
	doc, err := BuildFromFilm(context.Background(), "temoin-arme-inconnue", "halo_infinite", film,
		Options{MapQuant: &entry, Score: &ScoreInput{Records: recs}})
	if err != nil {
		t.Fatal(err)
	}
	ghost := strings.ToUpper(VehicleWeaponKey(tagGhost)[2:])
	var totaux []int
	for _, s := range doc.ShotStats {
		for _, w := range s.Weapons {
			if strings.ToUpper(strings.TrimPrefix(w.Weapon, "0x")) == ghost && w.Shots == 38 && w.ShotsApprox == 0 {
				totaux = append(totaux, s.Shots)
			}
		}
	}
	if !slices.Equal(totaux, []int{365}) {
		t.Fatalf("joueurs a 38 tirs exacts de Ghost : tirs %v, attendu [365] (en comptant le message : 621 ; l'API : 365)", totaux)
	}
}
