package replay

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// TestLesObjetsCreesFontLAllerRetourDesFaits : le drapeau de lecture, les comptes du canal et chaque champ d une creation (horodatage en delta, cle,
// archetype, drapeaux, type) se relisent a l identique, dont les bornes ; une liste vide se relit nil.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : un drapeau, le type, l archetype, un compte du canal.
func TestLesObjetsCreesFontLAllerRetourDesFaits(t *testing.T) {
	cas := []struct {
		nom   string
		lus   []types.ObjectCreation
		stats types.ObjectCreationStats
	}{
		{"non lu", nil, types.ObjectCreationStats{}},
		{"lu, aucune creation", nil, types.ObjectCreationStats{Scanned: true, Frames: 9000}},
		{"creations", []types.ObjectCreation{
			{TimestampUS: 0, Life: types.LifeKey{Slot: 1400, Gen: 1}, Archetype: 38, Tag: 0x50dd8126, HasTag: true, FromKeyframe: true},
			{TimestampUS: 4_517_903_000, Life: types.LifeKey{Slot: 1639, Gen: 1}, Archetype: 42, Tag: 0xe9e7ff79, HasTag: true},
			{TimestampUS: 4_517_903_000, Life: types.LifeKey{Slot: 8191, Gen: 3}, Archetype: 63, Tag: 0xffffffff, HasTag: true},
			{TimestampUS: 4_700_000_000, Life: types.LifeKey{Slot: 1700, Gen: 2}, Archetype: 37},
		}, types.ObjectCreationStats{Scanned: true, Frames: 9000, UnreadFrames: 4, WideLocations: 5, Read: 3, Desynced: 2, NoTag: 1,
			KeyframeRead: 6}},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			w := &gwriter{}
			encodeObjetsCrees(w, c.lus, c.stats)
			r := &greader{b: w.b}
			lus, stats := decodeObjetsCrees(r)
			if r.err != nil || r.off != len(r.b) {
				t.Fatalf("relecture invalide : err %v, %d/%d octets", r.err, r.off, len(r.b))
			}
			if !reflect.DeepEqual(lus, c.lus) || stats != c.stats {
				t.Errorf("relu %+v %+v, attendu %+v %+v", lus, stats, c.lus, c.stats)
			}
		})
	}
}

// TestLeCodecDesObjetsCreesRefuseUnCompteImpossible : un compte de creations que les octets restants ne peuvent pas porter est refuse, pas alloue.
func TestLeCodecDesObjetsCreesRefuseUnCompteImpossible(t *testing.T) {
	w := &gwriter{}
	w.bool8(true)
	for range 7 {
		w.u(0)
	}
	w.u(1 << 40)
	r := &greader{b: w.b}
	decodeObjetsCrees(r)
	if r.err == nil {
		t.Error("un compte de 2^40 creations sur quelques octets doit etre refuse")
	}
}
