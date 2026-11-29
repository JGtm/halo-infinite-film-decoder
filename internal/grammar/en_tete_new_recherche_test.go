package grammar

import (
	"math/rand"
	"testing"
)

// prochaineEnTeteNEWBitABit est la definition : la reconnaissance a chaque position.
func prochaineEnTeteNEWBitABit(pay []byte, p, haut int, ti uint32) int {
	for ; p <= haut; p++ {
		if lu, ok := archetypeDeLEnTeteNEW(pay, p); ok && lu == ti {
			return p
		}
	}
	return haut + 1
}

// TestProchaineEnTeteNEWEgaleLeBalayageBitABit : sur des payloads aleatoires (dont des en-tetes poses a des decalages de
// tout rang), toutes longueurs de queue, tous departs et toutes bornes, la recherche par mots rend la position du balayage bit
// a bit, et le parcours complet rend la meme suite de candidats.
func TestProchaineEnTeteNEWEgaleLeBalayageBitABit(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for essai := 0; essai < 400; essai++ {
		n := 1 + rng.Intn(70)
		pay := make([]byte, n)
		rng.Read(pay)
		for k := 0; k < 6; k++ { // des en-tetes `001 <slot> <gen> 100011` poses a des bits quelconques
			if n*8 < woNewHeaderBits+1 {
				break
			}
			at := rng.Intn(n*8 - woNewHeaderBits)
			poser(pay, at, 0b001, 3)
			poser(pay, at+3+woNewSlotBits+woNewGenBits, BipedTypeIndex, woNewTIBits)
		}
		haut := n*8 - woNewHeaderBits
		if haut < 0 {
			continue
		}
		for _, ti := range []uint32{BipedTypeIndex, 0, 63, uint32(rng.Intn(64))} {
			var vus, attendus []int
			for p := prochaineEnTeteNEW(pay, 0, haut, ti); p <= haut; p = prochaineEnTeteNEW(pay, p+1, haut, ti) {
				vus = append(vus, p)
			}
			for p := prochaineEnTeteNEWBitABit(pay, 0, haut, ti); p <= haut; p = prochaineEnTeteNEWBitABit(pay, p+1, haut, ti) {
				attendus = append(attendus, p)
			}
			if len(vus) != len(attendus) {
				t.Fatalf("n=%d ti=%d : %v, attendu %v", n, ti, vus, attendus)
			}
			for i := range vus {
				if vus[i] != attendus[i] {
					t.Fatalf("n=%d ti=%d : %v, attendu %v", n, ti, vus, attendus)
				}
			}
			for k := 0; k < 5; k++ {
				d := rng.Intn(haut + 1)
				h := d + rng.Intn(haut-d+1)
				if got, want := prochaineEnTeteNEW(pay, d, h, ti), prochaineEnTeteNEWBitABit(pay, d, h, ti); got != want {
					t.Fatalf("n=%d ti=%d [%d,%d] : %d, attendu %d", n, ti, d, h, got, want)
				}
			}
		}
	}
}

// poser ecrit les `n` bits de poids faible de `v` a la position de bit `at`, bit de tete d abord.
func poser(pay []byte, at int, v uint32, n int) {
	for k := 0; k < n; k++ {
		bit := byte(v >> (n - 1 - k) & 1)
		i, sh := (at+k)>>3, uint(7-(at+k)&7)
		pay[i] = pay[i]&^(1<<sh) | bit<<sh
	}
}
