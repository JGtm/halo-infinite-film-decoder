package grammar

import (
	"os"
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// TestLesGenresOuvertsSurLesFilmsAnciens : sur quatre paquets reels des builds HI_1_8_0, HI_1_9_0 et HI_1_10_0
// (provenance : testdata/vue_a_genres_ouverts.PROVENANCE.txt), la vue A traverse les messages de genre 12, 14, 27 et 106 et
// finit au bit d ou la vue B ferme le paquet. MUTATIONS — la ligne d un de ces builds retiree de
// [profile.EcritureDuBuildPour], une largeur de charge changee d un bit : ROUGE.
func TestLesGenresOuvertsSurLesFilmsAnciens(t *testing.T) {
	for _, c := range []struct {
		paquet, bobine, carte string
		genres                []int
		fin                   int
	}{
		{"8c12fd58_4_1952", "111fa685", "", []int{27, 15, 15, 109}, 399},
		{"b0590dea_13_1102", "111fa685", "Fragmentation", []int{14, 1, 75, 0, 14, 0}, 624},
		{"11de8353_20_340", "11de8353", "Thunderhead", []int{1, 75, 0, 1, 75, 0, 12, 12, 0}, 1102},
		{"60ae07c4_23_1682", "60ae07c4", "Live Fire - Ranked", []int{106, 1, 75, 0}, 375},
	} {
		pay, err := os.ReadFile("testdata/vue_a_" + c.paquet + ".bin")
		if err != nil {
			t.Fatal(err)
		}
		var entree *profile.MapQuantEntry
		if c.carte != "" {
			e := entreeCatalogue(t, c.carte)
			entree = &e
		}
		fc := NewFilmContextForMap(bobineFilm(t, c.bobine), entree, nil)
		a := lireLaVueA(pay, 1, fc.ProfilDeBalayage(), fc.grammaireDeLaVueA())
		if !a.Porte || a.Fin != c.fin || !slices.Equal(a.Genres, c.genres) {
			t.Errorf("%s : portee %v, fin %d, genres %v ; attendu %d et %v", c.paquet, a.Porte, a.Fin, a.Genres, c.fin, c.genres)
		}
	}
}
