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

// TestColonnesAjoutees : touches_impact reste a sa place, les six colonnes de la mesure physique la suivent, dans l'en-tete
// et dans la ligne.
func TestColonnesAjoutees(t *testing.T) {
	cols := strings.Split(entete, "	")
	fin := []string{"touches_impact", "touches_projectile_sans_arcs", "touches_projectile_avec_arcs", "touches_projectile_par_effet",
		"projectile_applique", "touches_projectile_vehicules", "touches_projectile_objets"}
	if len(cols) != 23 || strings.Join(cols[16:], ",") != strings.Join(fin, ",") {
		t.Fatalf("en-tete : %d colonnes, fin %v", len(cols), cols[16:])
	}
	champs := strings.Split(ligneTSV(replay.LigneJordan{TouchesImpact: 7, TouchesProjetSansArcs: 1, TouchesProjetAvecArcs: 2,
		TouchesProjetParEffet: 3, ProjetApplique: true, TouchesProjetVehicules: 4, TouchesProjetObjets: 5}), "	")
	if len(champs) != 23 || strings.Join(champs[16:], ",") != "7,1.00,2.00,3.00,1,4,5" {
		t.Errorf("ligne : %d champs, fin %v", len(champs), champs[16:])
	}
}
