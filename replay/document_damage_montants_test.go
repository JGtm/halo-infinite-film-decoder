package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// TestLesMontantsDuMessageSePublientSansToucherLesPoints : la ligne `damage[]` porte les deux codes signes du message,
// sante puis bouclier ; les points et les totaux restent ceux de la table des effets.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : echanger les deux montants ; perdre le signe ; tirer `shield` ou `body` des montants.
func TestLesMontantsDuMessageSePublientSansToucherLesPoints(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	d := degatDeTest(instantDeLaFrame(3), effetArme, 0, 5)
	d.Sante, d.Bouclier = -4, 9
	_, lignes, _, _, _ := buildHits(HitInput{Read: true, Messages: []grammar.DegatLu{d}, Points: []PointsDeDegat{{Bouclier: 100}},
		Stats: grammar.StatsDegats{Trames: 100, Terminees: 100}}, nil, rosterDesActions(), pistes, axe)
	if len(lignes) != 1 || lignes[0].Amounts != [2]int8{-4, 9} || lignes[0].Shield != 10 || lignes[0].Body != 0 {
		t.Fatalf("lignes %+v, attendu les montants -4 et 9, dix points de bouclier", lignes)
	}
}
