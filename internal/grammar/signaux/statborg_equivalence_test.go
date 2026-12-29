package signaux

// statborg_equivalence_test.go — le balayage du statborg rend la meme chose que sa forme sans rejet
// rapide, gardee ici seulement : sur des octets aleatoires, sur des enregistrements valides poses a
// chaque decalage de bit et sur des tampons courts.

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

func ancienScanFrame(pay []byte, slotMax int) ([]types.StatRecord, LectureDuStatborg) {
	var out []types.StatRecord
	var c LectureDuStatborg
	for b := 1; b < len(pay)*8-statTailBits; b++ {
		slot, idx, at, ok := matchRecordHeader(pay, b, slotMax)
		if !ok {
			continue
		}
		comps, figees, round, arrete := lireLesComposants(pay, at, idx)
		if len(comps) == 0 || !statCountersInDomain(comps) {
			c.EnregistrementsAbandonnes++
			continue
		}
		if arrete {
			c.ComposantsArretes++
		}
		out = append(out, types.StatRecord{TimeMS: 5, Slot: slot, Round: round, Comps: comps, Frozen: figees})
	}
	return out, c
}

// verifierLeStatborg compare les deux formes et rend le nombre d en-tetes reconnus.
func verifierLeStatborg(t *testing.T, pay []byte, slotMax int) (entetes int) {
	t.Helper()
	var c LectureDuStatborg
	nouveau := scanFrameAvecReplis(pay, 5, slotMax, &c)
	ancien, ca := ancienScanFrame(pay, slotMax)
	if !reflect.DeepEqual(ancien, nouveau) || !reflect.DeepEqual(ca, c) {
		t.Fatalf("statborg sur %x (slot max %d) : %+v %+v, ancien %+v %+v", pay, slotMax, nouveau, c, ancien, ca)
	}
	for b := 1; b < len(pay)*8-statTailBits; b++ {
		if _, _, _, ok := matchRecordHeader(pay, b, slotMax); ok {
			entetes++
		}
	}
	return entetes
}

func TestStatborgEgalALaFormeAncienne(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	alea := func(n int) []byte {
		d := make([]byte, n)
		for i := range d {
			d[i] = byte(r.Uint32())
		}
		return d
	}
	entetes := 0
	for n := range 17 {
		verifierLeStatborg(t, make([]byte, n), StatborgSlotMax)
		verifierLeStatborg(t, alea(n), StatborgSlotMax)
	}
	for range 300 {
		verifierLeStatborg(t, alea(1+r.IntN(1500)), StatborgSlotMax)
	}
	vecteurs := []statVector{vecRound0, vecRound1, vecDense}
	for decalage := range 64 {
		for _, v := range vecteurs {
			for _, queue := range []int{0, 8, 40} {
				// L enregistrement reel, deplace de `decalage` bits, entoure de bruit.
				d := alea((decalage+len(v.data)*8+7)/8 + queue)
				for i := range len(v.data) * 8 {
					d = setBitsBE(d, decalage+i, 1, uint64(v.data[i/8]>>(7-i%8)&1))
				}
				entetes += verifierLeStatborg(t, d, StatborgSlotBandeSure)
				entetes += verifierLeStatborg(t, d, StatborgSlotMax)
			}
		}
		// Un en-tete seul a chaque position, jusqu au bord de la marge de fin, et chaque slot limite.
		for _, slot := range []uint64{4, 6, 7, 8, 24, 26, 100, 102, 16382} {
			for _, plus := range []int{3, 9, 12, 16, 40} {
				n := decalage/8 + plus
				d := make([]byte, n)
				d = setBitsBE(d, decalage, 1, 1)
				d = setBitsBE(d, decalage+1, statIDBits, slot)
				d = setBitsBE(d, decalage+1+statIDBits, statGenBits, statGenValue)
				verifierLeStatborg(t, d, StatborgSlotBandeSure)
				verifierLeStatborg(t, d, StatborgSlotMax)
			}
		}
	}
	if entetes < 300 {
		t.Fatalf("%d en-tetes reconnus : les entrees ne prouvent rien", entetes)
	}
}

func FuzzStatborg(f *testing.F) {
	f.Add(vecRound0.data)
	f.Add(vecDense.data)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, pay []byte) {
		if len(pay) > 2048 {
			t.Skip("entree hors du domaine borne du harnais")
		}
		verifierLeStatborg(t, pay, StatborgSlotBandeSure)
		verifierLeStatborg(t, pay, StatborgSlotMax)
	})
}
