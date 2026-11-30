package source

import (
	"encoding/binary"
	"math/rand/v2"
	"testing"
)

// TestU64BEEgaleLaLectureDeBitsAt : le mot rendu par U64BE est celui que BitsAt amene en tete dans son cas dominant,
// a chaque octet de depart d'un tampon pseudo-aleatoire (graine fixe), dernier mot lisible compris.
func TestU64BEEgaleLaLectureDeBitsAt(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 11))
	d := make([]byte, 67)
	for i := range d {
		d[i] = byte(r.UintN(256))
	}
	for off := 0; off+8 <= len(d); off++ {
		want := binary.BigEndian.Uint64(d[off : off+8])
		if got := U64BE(d, off); got != want {
			t.Fatalf("U64BE(off=%d) = %#x, attendu %#x", off, got, want)
		}
		if got := BitsAt(d, off*8, 64); got != U64BE(d, off) {
			t.Fatalf("BitsAt(%d, 64) = %#x, U64BE = %#x", off*8, got, U64BE(d, off))
		}
	}
}

// TestU64BEPremierOctetEnTete : l'octet a l'offset est celui des poids forts.
func TestU64BEPremierOctetEnTete(t *testing.T) {
	d := []byte{0xAB, 1, 2, 3, 4, 5, 6, 0xCD, 0xEE}
	if got, want := U64BE(d, 0), uint64(0xAB010203040506CD); got != want {
		t.Fatalf("U64BE(0) = %#x, attendu %#x", got, want)
	}
	if got, want := U64BE(d, 1), uint64(0x010203040506CDEE); got != want {
		t.Fatalf("U64BE(1) = %#x, attendu %#x", got, want)
	}
}
