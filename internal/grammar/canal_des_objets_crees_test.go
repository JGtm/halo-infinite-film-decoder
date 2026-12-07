package grammar

import (
	"reflect"
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// canalDObjetsDeTest rend un canal dont le lecteur du mot de type est remplace : le type d une creation est celui de la table `mots`, indexee
// par instant ; un instant absent de la table ne rend pas de mot.
func canalDObjetsDeTest(mots map[uint64]uint32) *canalDesObjetsCrees {
	c := nouveauCanalDesObjetsCrees(nil)
	c.motDeType = func(p *lecture.Paquet, _ *FrameRecord) (uint32, bool) {
		m, ok := mots[p.TS]
		return m, ok
	}
	return c
}

// TestLeCanalDesObjetsCreesRendLaCreationDesArchetypesATypeAvecSonMot : une creation d un archetype suivi est rendue avec son archetype et son
// mot de type ; un mot non lu est compte ; un record desaligne est ecarte et compte ; un projectile, un bipede, une suppression et un delta ne
// sont pas des creations d objet. MUTATIONS : la garde du desalignement retiree, un projectile lu, le mot non lu compte comme lu -> ROUGE.
func TestLeCanalDesObjetsCreesRendLaCreationDesArchetypesATypeAvecSonMot(t *testing.T) {
	c := canalDObjetsDeTest(map[uint64]uint32{100: 0xe9e7ff79, 200: 0x12db937c, 400: 0x0f5716ff})
	lire := func(ts uint64, r FrameRecord) { c.lire(&lecture.Paquet{TS: ts}, &r) }

	lire(100, enregistrementDeCreation(recNew, GroundWeaponTypeIndex, 1639, 1, -1))
	lire(200, enregistrementDeCreation(recNew, 38, 1432, 1, -1))
	lire(250, enregistrementDeCreation(recNew, EquipmentTypeIndex, 1700, 2, -1)) // mot non lu
	lire(300, enregistrementDeCreation(recNew, VehicleTypeIndex, 1800, 0, 9))    // desaligne : ecarte
	lire(350, enregistrementDeCreation(recNew, ProjectileTypeIndex, 1900, 0, -1))
	lire(360, enregistrementDeCreation(recNew, BipedTypeIndex, 1901, 0, -1))
	lire(370, enregistrementDeCreation(recDel, 0, 1639, 1, -1))
	lire(380, enregistrementDeCreation(recDelta, 38, 1432, 1, -1))
	lire(400, enregistrementDeCreation(recNew, 42, 1500, 3, -1))
	c.Clore(BilanDeMarche{})

	want := []types.ObjectCreation{
		{TimestampUS: 100, Life: types.LifeKey{Slot: 1639, Gen: 1}, Archetype: GroundWeaponTypeIndex, Tag: 0xe9e7ff79, HasTag: true},
		{TimestampUS: 200, Life: types.LifeKey{Slot: 1432, Gen: 1}, Archetype: 38, Tag: 0x12db937c, HasTag: true},
		{TimestampUS: 250, Life: types.LifeKey{Slot: 1700, Gen: 2}, Archetype: EquipmentTypeIndex},
		{TimestampUS: 400, Life: types.LifeKey{Slot: 1500, Gen: 3}, Archetype: 42, Tag: 0x0f5716ff, HasTag: true},
	}
	if !slices.Equal(c.out, want) {
		t.Errorf("creations %+v, attendu %+v", c.out, want)
	}
	attendu := types.ObjectCreationStats{Scanned: true, Read: 4, Desynced: 1, NoTag: 1}
	if c.st != attendu {
		t.Errorf("comptes %+v, attendu %+v", c.st, attendu)
	}
}

// TestLeCanalDesObjetsCreesTrieParInstant : la sortie est dans l ordre des instants, l ordre du flux tenant pour deux creations du meme instant.
func TestLeCanalDesObjetsCreesTrieParInstant(t *testing.T) {
	c := canalDObjetsDeTest(nil)
	lire := func(ts uint64, slot uint32) {
		r := enregistrementDeCreation(recNew, GroundWeaponTypeIndex, slot, 0, -1)
		c.lire(&lecture.Paquet{TS: ts}, &r)
	}
	lire(30, 3)
	lire(10, 1)
	lire(10, 2)
	c.Clore(BilanDeMarche{})
	if got := []uint32{c.out[0].Life.Slot, c.out[1].Life.Slot, c.out[2].Life.Slot}; !slices.Equal(got, []uint32{1, 2, 3}) {
		t.Errorf("ordre des slots %v, attendu 1 2 3", got)
	}
}

// TestLaMarcheDesTramesRendLesMemesObjetsCreesAUnEtAQuatreFils : sur la bobine de la marche, le canal est joue, ses comptes sont coherents avec
// ses lectures, et un fil comme quatre rendent les memes creations.
func TestLaMarcheDesTramesRendLesMemesObjetsCreesAUnEtAQuatreFils(t *testing.T) {
	film, err := source.LoadDir(bobineMarcheDir(), nil)
	if err != nil {
		t.Fatalf("bobine illisible : %v", err)
	}
	var ref MarcheDesTrames
	for _, n := range []int{1, 4} {
		fc := NewFilmContext(film)
		fc.PoserFils(n)
		m, err := ScanMarcheDesTramesAvec(fc, LecturesDeLaMarche{})
		if err != nil {
			t.Fatalf("%d fils : %v", n, err)
		}
		st := m.ObjectCreationStats
		if !st.Scanned || len(m.ObjectCreations) < st.Read || len(m.ObjectCreations) > st.Read+st.KeyframeRead || st.NoTag > st.Read {
			t.Errorf("%d fils : comptes %+v pour %d creations", n, st, len(m.ObjectCreations))
		}
		if n == 1 {
			ref = m
			t.Logf("bobine de la marche : %+v", st)
			continue
		}
		if !reflect.DeepEqual(m.ObjectCreations, ref.ObjectCreations) || m.ObjectCreationStats != ref.ObjectCreationStats {
			t.Errorf("%d fils : creations differentes de celles d un fil", n)
		}
	}
	if ref.ObjectCreationStats.Read == 0 {
		t.Error("la bobine porte des objets du monde et aucune creation n est rendue")
	}
}

// TestLeCanalDesObjetsCreesRendLesObjetsQueLImageCleMontreSansCreation : une image-cle rend, marquee `FromKeyframe`, la cle qu aucune creation des
// trames ne precede, avec son mot ; une cle montree deux fois avec le meme mot ne se rend qu une fois, avec un autre mot elle se rend de nouveau ;
// une image-cle qui reconfirme une creation des trames (meme cle, meme mot) ne rend rien ; un archetype non suivi et un mot non lu ne rendent rien.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : le dedoublement des images-cles retire, le retrait des reconfirmations retire, le mot d une autre cle pris.
func TestLeCanalDesObjetsCreesRendLesObjetsQueLImageCleMontreSansCreation(t *testing.T) {
	mots := map[types.LifeKey]uint32{{Slot: 700, Gen: 1}: 0xaaaaaaaa, {Slot: 701, Gen: 1}: 0xbbbbbbbb, {Slot: 702, Gen: 1}: 0xcccccccc}
	c := nouveauCanalDesObjetsCrees(nil)
	c.motImageCle = func(_ *lecture.Paquet, r *lecture.Record) (uint32, bool) {
		m, ok := mots[r.Vie]
		return m, ok
	}
	c.motDeType = func(*lecture.Paquet, *FrameRecord) (uint32, bool) { return 0xbbbbbbbb, true }
	image := func(ts uint64, recs ...lecture.Record) { c.ImageCle(&lecture.Paquet{TS: ts, Records: recs}, nil) }
	rec := func(slot uint32, ti int16) lecture.Record {
		return lecture.Record{TI: ti, Vie: types.LifeKey{Slot: slot, Gen: 1}}
	}
	image(10, rec(700, 38), rec(701, 38), rec(702, BipedTypeIndex), rec(703, 38)) // 702 : archetype non suivi ; 703 : mot non lu
	image(20, rec(700, 38), rec(701, 38))                                         // deja montrees avec le meme mot
	mots[types.LifeKey{Slot: 700, Gen: 1}] = 0xdddddddd
	image(30, rec(700, 38)) // meme cle, autre mot
	// une creation des trames de la cle 701, avant l image-cle 10 : l image-cle la reconfirme
	r := enregistrementDeCreation(recNew, 38, 701, 1, -1)
	c.lire(&lecture.Paquet{TS: 5}, &r)
	c.Clore(BilanDeMarche{})

	want := []types.ObjectCreation{
		{TimestampUS: 5, Life: types.LifeKey{Slot: 701, Gen: 1}, Archetype: 38, Tag: 0xbbbbbbbb, HasTag: true},
		{TimestampUS: 10, Life: types.LifeKey{Slot: 700, Gen: 1}, Archetype: 38, Tag: 0xaaaaaaaa, HasTag: true, FromKeyframe: true},
		{TimestampUS: 30, Life: types.LifeKey{Slot: 700, Gen: 1}, Archetype: 38, Tag: 0xdddddddd, HasTag: true, FromKeyframe: true},
	}
	if !slices.Equal(c.out, want) {
		t.Errorf("creations %+v, attendu %+v", c.out, want)
	}
	if c.st.KeyframeRead != 3 || c.st.Read != 1 {
		t.Errorf("comptes %+v, attendu 3 lectures d image-cle et 1 de trame", c.st)
	}
}
