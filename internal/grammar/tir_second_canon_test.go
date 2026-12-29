package grammar

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
)

// tir_second_canon_test.go — le bit de canon du message de tir (`[0x1d]`, le premier des deux R(1) qui suivent l arme) se
// garde, que le tir soit en tete de trame ou derriere un autre message.

// TestLeSecondCanonSeGardeEnTeteEtApres : quatre tirs d une meme trame, canons 1 et 0 en tete puis derriere.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : lire le second des deux drapeaux ; ne garder le canon que d un des deux chemins.
func TestLeSecondCanonSeGardeEnTeteEtApres(t *testing.T) {
	for _, tete := range []uint64{0, 1} {
		var w bitWriter
		w.bit(1)
		canons := []uint64{tete, 1 - tete, 1, 0}
		for i, c := range canons {
			tirCourtDuCanon(&w, 0x0F1, uint64(5+i), 4, 0x6ACDC44D, 0x42C9679F, c)
		}
		w.bit(0)
		w.bits(0, 16)
		var p lecture.Paquet
		p.Payload = w.buf
		rangerLaTete(&p, ProfilDeBalayageParDefaut(), grammaireRecente())
		k := &canalDesTirs{}
		k.Tete(&p)
		if len(k.out) != len(canons) {
			t.Fatalf("%d tirs, attendu %d", len(k.out), len(canons))
		}
		for i, e := range k.out {
			if e.SecondBarrel != (canons[i] == 1) || e.FireNumber != uint8(5+i) { //nolint:gosec // petit indice
				t.Errorf("tete %d, tir %d : %+v, attendu le canon %d", tete, i, e, canons[i])
			}
		}
	}
}
