package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/killsource"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// TestLaCategorieDuDegatSePublieSurLaLigneEtSurLaTouche : le modificateur de rapport de degat d'un message sort sous son nom
// moteur sur sa ligne `damage[]` et sur sa touche `hits[]` ; `None` (zero) ne sort pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne poser la categorie que sur l'un des deux ; la poser sur un message sans categorie ;
// confondre deux noms de l'enum (Headshot et HeadshotMultiplier).
func TestLaCategorieDuDegatSePublieSurLaLigneEtSurLaTouche(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	roster := rosterDesActions()
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	avec := func(d grammar.DegatLu, categorie uint8) grammar.DegatLu { d.Categorie = categorie; return d }
	messages := []grammar.DegatLu{
		avec(degatDeTest(instantDeLaFrame(3), effetArme, 0, 5), 1),
		avec(degatDeTest(instantDeLaFrame(4), effetArme, 0, 5), 2),
		avec(degatDeTest(instantDeLaFrame(5), effetArme, 0, 5), 0),
	}
	points := []PointsDeDegat{{Bouclier: 100}, {Bouclier: 100}, {Bouclier: 100}}
	hits, lignes, _, _, _ := buildHits(HitInput{Read: true, Messages: messages, Points: points, Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}},
		nil, roster, pistes, axe)
	wantHits := []string{killsource.CategoryHeadshot.Name(), killsource.CategoryHeadshotMultiplier.Name(), ""}
	wantLignes := []string{killsource.CategoryHeadshot.Name(), killsource.CategoryHeadshotMultiplier.Name(), ""}
	if len(hits) != 3 || len(lignes) != 3 {
		t.Fatalf("%d touche(s) et %d ligne(s), attendu 3 et 3", len(hits), len(lignes))
	}
	for i := range wantHits {
		if hits[i].Category != wantHits[i] {
			t.Errorf("touche %d : categorie %q, attendu %q", i, hits[i].Category, wantHits[i])
		}
		if lignes[i].Category != wantLignes[i] {
			t.Errorf("ligne %d : categorie %q, attendu %q", i, lignes[i].Category, wantLignes[i])
		}
	}
}

// TestLaTouchePrendLaPremiereCategorieNonNulleDeSonGroupe : plusieurs messages de degat du meme auteur sur la meme victime au
// meme instant forment UNE touche. Sa categorie est la PREMIERE non nulle du groupe, dans l'ordre du film : elle ne depend pas
// de l'ordre des messages quand l'un d'eux n'en porte pas, et la premiere gagne quand deux categories differentes se suivent.
// Les lignes `damage[]` gardent chacune la leur.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : la categorie du premier message seul (cas « sans puis Headshot ») ; la derniere
// non nulle au lieu de la premiere (cas « deux categories ») ; une categorie lue sur un message hors du groupe.
func TestLaTouchePrendLaPremiereCategorieNonNulleDeSonGroupe(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	roster := rosterDesActions()
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	cas := []struct {
		nom        string
		categories []uint8
		want       string
	}{
		{"sans puis Headshot", []uint8{0, 1}, killsource.CategoryHeadshot.Name()},
		{"Headshot puis sans", []uint8{1, 0}, killsource.CategoryHeadshot.Name()},
		{"deux categories, la premiere gagne", []uint8{2, 1}, killsource.CategoryHeadshotMultiplier.Name()},
		{"sans categorie", []uint8{0, 0}, ""},
	}
	for _, c := range cas {
		var messages []grammar.DegatLu
		var points []PointsDeDegat
		for _, cat := range c.categories {
			d := degatDeTest(instantDeLaFrame(3), effetArme, 0, 5)
			d.Categorie = cat
			messages = append(messages, d)
			points = append(points, PointsDeDegat{Bouclier: 100})
		}
		hits, lignes, _, _, _ := buildHits(HitInput{Read: true, Messages: messages, Points: points, Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}},
			nil, roster, pistes, axe)
		if len(hits) != 1 {
			t.Fatalf("%s : %d touche(s), attendu 1 (un groupe)", c.nom, len(hits))
		}
		if hits[0].Category != c.want {
			t.Errorf("%s : categorie de la touche %q, attendu %q", c.nom, hits[0].Category, c.want)
		}
		if len(lignes) != len(c.categories) {
			t.Fatalf("%s : %d ligne(s) damage, attendu %d", c.nom, len(lignes), len(c.categories))
		}
	}
}
