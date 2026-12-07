package grammar

import (
	"reflect"
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// canalDeCreationsDeTest rend un canal dont le lecteur d etat de creation est remplace : le type et le createur d une creation sont ceux de la
// table `nees`, indexee par instant.
func canalDeCreationsDeTest(nees map[uint64]naissanceDeProjectile) *canalDesProjectilesCrees {
	c := nouveauCanalDesProjectilesCrees(nil)
	c.naissance = func(p *lecture.Paquet, _ *FrameRecord) naissanceDeProjectile { return nees[p.TS] }
	return c
}

func enregistrementDeCreation(typ int, ti, slot, gen uint32, desalignement int) FrameRecord {
	return FrameRecord{Type: typ, ID: gen<<30 | slot, Slot: slot, TypeIndex: ti, DesyncAt: desalignement}
}

// TestLeCanalDesProjectilesCreesRendTouteCreationAvecSonTypeSonCreateurEtSaFin : la creation de TOUT projectile est rendue (collee ou non), avec
// le type et le createur que l etat de creation donne, et sa fin quand le slot est supprime ou repris. Un record desaligne est ecarte et
// compte ; un autre archetype n est pas une creation, mais il finit la vie du slot. MUTATIONS : la fin ignoree a la suppression, la creation
// suivante qui ne finit pas la vie, la garde du desalignement retiree, un autre archetype lu -> ROUGE.
func TestLeCanalDesProjectilesCreesRendTouteCreationAvecSonTypeSonCreateurEtSaFin(t *testing.T) {
	unite := types.LifeKey{Slot: parentHandleBase + 5, Gen: 2}
	c := canalDeCreationsDeTest(map[uint64]naissanceDeProjectile{
		100: {tag: 0x8e6cdd9c, aTag: true, createur: unite, aCreateur: true},
		150: {tag: 0x95c04ef6, aTag: true},
		300: {},
	})
	lire := func(ts uint64, r FrameRecord) { c.lire(&lecture.Paquet{TS: ts}, &r) }

	lire(100, enregistrementDeCreation(recNew, ProjectileTypeIndex, 1100, 1, -1))
	lire(150, enregistrementDeCreation(recNew, ProjectileTypeIndex, 1101, 3, -1))
	lire(180, enregistrementDeCreation(recNew, ProjectileTypeIndex, 1102, 0, 12)) // desalignee : ecartee
	lire(200, enregistrementDeCreation(recDel, 0, 1100, 1, -1))                   // la vie de 1100 finit
	lire(300, enregistrementDeCreation(recNew, ProjectileTypeIndex, 1101, 0, -1)) // reprend le slot 1101 : la vie de 150 finit
	lire(350, enregistrementDeCreation(recDelta, ProjectileTypeIndex, 1101, 0, -1))
	lire(400, enregistrementDeCreation(recNew, BipedTypeIndex, 1101, 1, -1)) // un autre type reprend le slot : la vie de 300 finit
	lire(500, enregistrementDeCreation(recNew, BipedTypeIndex, 1500, 1, -1)) // un autre archetype ailleurs : aucune creation
	c.Clore(BilanDeMarche{})

	want := []types.ProjectileCreation{
		{TimestampUS: 100, Life: types.LifeKey{Slot: 1100, Gen: 1}, Tag: 0x8e6cdd9c, HasTag: true, Creator: unite, HasCreator: true,
			EndUS: 200, HasEnd: true},
		{TimestampUS: 150, Life: types.LifeKey{Slot: 1101, Gen: 3}, Tag: 0x95c04ef6, HasTag: true, EndUS: 300, HasEnd: true},
		{TimestampUS: 300, Life: types.LifeKey{Slot: 1101, Gen: 0}, EndUS: 400, HasEnd: true},
	}
	if !slices.Equal(c.out, want) {
		t.Errorf("creations %+v, attendu %+v", c.out, want)
	}
	attendu := types.ProjectileCreationStats{Scanned: true, Read: 3, Desynced: 1, WithCreator: 1, NoCreator: 2, NoTag: 1, Ended: 3}
	if c.st != attendu {
		t.Errorf("comptes %+v, attendu %+v", c.st, attendu)
	}
}

// TestLeCanalDesProjectilesCreesTrieParInstant : la sortie est dans l ordre des instants.
func TestLeCanalDesProjectilesCreesTrieParInstant(t *testing.T) {
	c := canalDeCreationsDeTest(nil)
	lire := func(ts uint64, slot uint32) {
		r := enregistrementDeCreation(recNew, ProjectileTypeIndex, slot, 0, -1)
		c.lire(&lecture.Paquet{TS: ts}, &r)
	}
	lire(30, 3)
	lire(10, 1)
	lire(20, 2)
	c.Clore(BilanDeMarche{})
	if got := []uint64{c.out[0].TimestampUS, c.out[1].TimestampUS, c.out[2].TimestampUS}; !slices.Equal(got, []uint64{10, 20, 30}) {
		t.Errorf("instants %v, attendus 10 20 30", got)
	}
}

// TestLaMarcheDesTramesRendLesMemesProjectilesCreesAUnEtAQuatreFils : sur la bobine de la marche, le canal est joue, ses comptes sont coherents
// avec ses lectures, chaque collage lu a sa creation, et un fil comme quatre rendent les memes creations.
func TestLaMarcheDesTramesRendLesMemesProjectilesCreesAUnEtAQuatreFils(t *testing.T) {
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
		st := m.ProjectileCreationStats
		if !st.Scanned || st.Read != len(m.ProjectileCreations) || st.WithCreator+st.NoCreator != st.Read || st.Ended > st.Read {
			t.Errorf("%d fils : comptes %+v pour %d creations", n, st, len(m.ProjectileCreations))
		}
		if n == 1 {
			ref = m
			t.Logf("bobine de la marche : %+v", st)
			continue
		}
		if !reflect.DeepEqual(m.ProjectileCreations, ref.ProjectileCreations) || m.ProjectileCreationStats != ref.ProjectileCreationStats {
			t.Errorf("%d fils : creations differentes de celles d un fil", n)
		}
	}
	if ref.ProjectileCreationStats.Read == 0 {
		t.Error("la bobine porte des projectiles et aucune creation n est rendue")
	}
	// Chaque collage lu naissait dans une creation que ce canal rend, avec le meme type et le meme createur.
	vues := map[types.LifeKey][]types.ProjectileCreation{}
	for _, cr := range ref.ProjectileCreations {
		vues[cr.Life] = append(vues[cr.Life], cr)
	}
	for _, l := range ref.ProjectileAttaches {
		if !l.HasBirth {
			continue
		}
		trouve := slices.ContainsFunc(vues[l.Life], func(cr types.ProjectileCreation) bool {
			return cr.TimestampUS == l.BornUS && cr.Tag == l.Tag && cr.HasTag == l.HasTag && cr.Creator == l.Creator && cr.HasCreator == l.HasCreator
		})
		if !trouve {
			t.Errorf("le collage %+v n a pas sa creation parmi les creations rendues", l)
		}
	}
}
