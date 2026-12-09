package replay

import (
	"testing"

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
	wantHits := []string{"Headshot", "HeadshotMultiplier", ""}
	wantLignes := []string{"Headshot", "HeadshotMultiplier", ""}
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
