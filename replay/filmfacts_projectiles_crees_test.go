package replay

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// TestLesProjectilesCreesFontLAllerRetourDesFaits : le drapeau de lecture, les comptes du canal et chaque champ d une creation (horodatage en delta,
// projectile, drapeaux, type, createur, ecart de la fin de vie) se relisent a l identique, dont les bornes ; une liste vide se relit nil.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : un drapeau, le tag, la generation du createur, l ecart de fin, un compte du canal.
func TestLesProjectilesCreesFontLAllerRetourDesFaits(t *testing.T) {
	cas := []struct {
		nom   string
		lus   []types.ProjectileCreation
		stats types.ProjectileCreationStats
	}{
		{"non lu", nil, types.ProjectileCreationStats{}},
		{"lu, aucune creation", nil, types.ProjectileCreationStats{Scanned: true, Frames: 9000}},
		{"creations", []types.ProjectileCreation{
			{TimestampUS: 4_517_903_000, Life: types.LifeKey{Slot: 1133, Gen: 1}, Tag: 0x8e6cdd9c, HasTag: true,
				Creator: types.LifeKey{Slot: 515, Gen: 1}, HasCreator: true, EndUS: 4_518_000_000, HasEnd: true},
			{TimestampUS: 4_517_903_000, Life: types.LifeKey{Slot: 8191, Gen: 3}, Tag: 0xffffffff, HasTag: true},
			{TimestampUS: 4_700_000_000, Life: types.LifeKey{Slot: 1133, Gen: 2}, Creator: types.LifeKey{Slot: 8191 + 512, Gen: 3},
				HasCreator: true},
			{TimestampUS: 4_800_000_000, Life: types.LifeKey{Slot: 0, Gen: 0}, EndUS: 4_800_000_000, HasEnd: true},
		}, types.ProjectileCreationStats{Scanned: true, Frames: 9000, UnreadFrames: 4, WideLocations: 5, Read: 4, Desynced: 2,
			WithCreator: 2, NoCreator: 2, NoTag: 2, Ended: 2}},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			w := &gwriter{}
			encodeProjectilesCrees(w, c.lus, c.stats)
			r := &greader{b: w.b}
			lus, stats := decodeProjectilesCrees(r)
			if r.err != nil || r.off != len(r.b) {
				t.Fatalf("relecture invalide : err %v, %d/%d octets", r.err, r.off, len(r.b))
			}
			if !reflect.DeepEqual(lus, c.lus) || stats != c.stats {
				t.Errorf("relu %+v %+v, attendu %+v %+v", lus, stats, c.lus, c.stats)
			}
		})
	}
}

// TestLeCodecDesProjectilesCreesRefuseUnCompteImpossible : un compte de creations que les octets restants ne peuvent pas porter est refuse, pas
// alloue.
func TestLeCodecDesProjectilesCreesRefuseUnCompteImpossible(t *testing.T) {
	w := &gwriter{}
	w.bool8(true)
	for range 9 {
		w.u(0)
	}
	w.u(1 << 40)
	r := &greader{b: w.b}
	decodeProjectilesCrees(r)
	if r.err == nil {
		t.Error("un compte de 2^40 creations sur quelques octets doit etre refuse")
	}
}
