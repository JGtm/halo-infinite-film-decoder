package main

import (
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func TestLireSpec(t *testing.T) {
	cas := []struct {
		arg  string
		want specDeFilm
		err  bool
	}{
		{"12345678-aaaa|Aquarius", specDeFilm{id: "12345678-aaaa", carte: "Aquarius"}, false},
		{"12345678-aaaa|Aquarius|1", specDeFilm{id: "12345678-aaaa", carte: "Aquarius", aleatoires: true}, false},
		{"12345678-aaaa|Aquarius|0", specDeFilm{id: "12345678-aaaa", carte: "Aquarius"}, false},
		{"12345678-aaaa|Aquarius|2", specDeFilm{}, true},
		{"1234|Aquarius", specDeFilm{}, true},
		{"12345678-aaaa", specDeFilm{}, true},
	}
	for _, c := range cas {
		got, err := lireSpec(c.arg)
		if (err != nil) != c.err || got != c.want {
			t.Errorf("%q : %+v, %v", c.arg, got, err)
		}
	}
}

// TestLigneTSVALesColonnesDeLEntete : la ligne et l'en-tete ont le meme nombre de colonnes.
func TestLigneTSVALesColonnesDeLEntete(t *testing.T) {
	l := replay.LigneJordan{MatchID: "m", XUID: "9990000000000001", Arme: "84bd29ed", ArmeNom: "Disruptor", TirsFilm: 3, TouchesActuelle: 1.5,
		JordanApplique: true, Suffisant: true}
	if a, b := strings.Count(ligneTSV(l), "\t"), strings.Count(entete, "\t"); a != b {
		t.Errorf("%d separateurs dans la ligne, %d dans l'en-tete", a, b)
	}
}
