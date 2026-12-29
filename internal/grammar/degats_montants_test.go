package grammar

import (
	"os"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
)

// degats_montants_test.go — les deux montants du message `damage_aftermath` et leur signe se gardent, sans qu un bit
// se lise autrement.

// TestLesMontantsDuDegatSeGardent : la sante puis le bouclier, codes de 0 a 31, et le bit qui les rend tous deux
// negatifs ; la zone et l os qui suivent, puis le terminateur, se lisent a leur place.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : echanger les deux montants ; ignorer le signe, ou ne l appliquer qu a l un ;
// lire le signe avant les montants.
func TestLesMontantsDuDegatSeGardent(t *testing.T) {
	for _, c := range []struct {
		ecrits          montantsEcrits
		sante, bouclier int8
	}{
		{montantsEcrits{}, 0, 0},
		{montantsEcrits{sante: 17}, 17, 0},
		{montantsEcrits{bouclier: 9}, 0, 9},
		{montantsEcrits{sante: 31, bouclier: 1}, 31, 1},
		{montantsEcrits{sante: 4, bouclier: 2, signe: 1}, -4, -2},
	} {
		var w bitWriter
		w.bit(1)
		w.ecrireDegatAvecMontants(valeur(7), valeur(3), 15, 4, 3, valeur(61), c.ecrits)
		w.bit(0) // terminateur
		w.bits(0, 16)
		a := lireSous(w.buf, grammaireRecente())
		if !a.Porte || len(a.Degats) != 1 {
			t.Fatalf("montants %+v : vue A %+v", c.ecrits, a)
		}
		d := a.Degats[0]
		if d.Sante != c.sante || d.Bouclier != c.bouclier || d.Zone != 3 || d.Os != 61 || modificateurDuDegat(d) != 4 {
			t.Errorf("montants %+v : lu %+v, attendu %d et %d", c.ecrits, d, c.sante, c.bouclier)
		}
		k := nouveauCanalDesDegats()
		var p lecture.Paquet
		rangerLaVueA(&p, &a)
		k.Tete(&p)
		if len(k.lus) != 1 || k.lus[0].Sante != c.sante || k.lus[0].Bouclier != c.bouclier {
			t.Errorf("montants %+v : le canal rend %+v", c.ecrits, k.lus)
		}
	}
}

// TestLesMontantsDUnDegatReel : le degat de deux paquets reels (provenance : testdata/vue_a_films_anciens.PROVENANCE.txt).
func TestLesMontantsDUnDegatReel(t *testing.T) {
	for _, c := range []struct {
		film, paquet    string
		sante, bouclier int8
	}{
		{"a521164d", "a521164d_5_400", 1, 0},
		{"60ae07c4", "60ae07c4_14_2142", 0, 3},
	} {
		pay, err := os.ReadFile("testdata/vue_a_" + c.paquet + ".bin")
		if err != nil {
			t.Fatal(err)
		}
		fc := NewFilmContext(bobineFilm(t, c.film))
		a := lireLaVueA(pay, 1, fc.ProfilDeBalayage(), fc.grammaireDeLaVueA())
		if !a.Porte || len(a.Degats) != 1 {
			t.Fatalf("%s : %+v", c.paquet, a)
		}
		if d := a.Degats[0]; d.Sante != c.sante || d.Bouclier != c.bouclier {
			t.Errorf("%s : montants %d et %d, attendu %d et %d", c.paquet, d.Sante, d.Bouclier, c.sante, c.bouclier)
		}
	}
}
