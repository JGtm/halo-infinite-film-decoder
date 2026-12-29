package replay

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

const (
	slotTest    uint32 = 513
	br75        uint32 = 0x2b1824d5 // un coup sort son porteur de la lunette
	sansReglage uint32 = 0x00000042 // une arme hors de la table
	s                  = uint64(1_000_000)
)

// scene est un porteur ne avec `arme` en main a t = 1 s et vivant ensuite.
func scene(arme uint32, zooms ...grammar.ZoomEvent) FilmInputs {
	return FilmInputs{
		ZoomEvents: zooms,
		BirthLoadouts: []types.BirthLoadout{{TimestampUS: s, Slot: slotTest,
			Weapons: []types.BirthWeapon{{Emplacement: 0, Family: arme}, {Emplacement: 1, Family: br75}}}},
	}
}

func zoom(ts uint64, niveau int) grammar.ZoomEvent {
	return grammar.ZoomEvent{TimestampUS: ts, Slot: slotTest, Level: niveau}
}

func coup(ts uint64) grammar.DegatLu {
	return grammar.DegatLu{TS: ts, AVictime: true, Victime: uint16(slotTest - decalageDesSlotsDUnite), Bouclier: 5}
}

func reduire(in FilmInputs) (func(uint32, uint64) int, ScopeCoverage) {
	vies := []lifeSpan{{slot: slotTest, from: int64(s), to: math.MaxInt64}}
	look, cov := buildScopedLookup(in.ZoomEvents, vies, scopeCutsOf(in, vies), zoomHoldUS)
	return look, cov
}

// finDeLunette controle que la lunette tient juste avant `fin` et pas a `fin`.
func finDeLunette(t *testing.T, look func(uint32, uint64) int, fin uint64) {
	t.Helper()
	if look(slotTest, fin-1) == 0 {
		t.Errorf("lunette tombee avant %d", fin)
	}
	if n := look(slotTest, fin); n != 0 {
		t.Errorf("lunette encore levee a %d (palier %d)", fin, n)
	}
}

func TestLunetteFinitALInstantDeLaSortieEcrite(t *testing.T) {
	look, cov := reduire(scene(br75, zoom(10*s, 1), zoom(12*s, 0)))
	finDeLunette(t, look, 12*s)
	if cov.ByExit != 1 || cov.Published != 1 {
		t.Errorf("couverture %+v", cov)
	}
}

func TestLunetteEntreeEcriteDeuxFoisSurUnTick(t *testing.T) {
	look, cov := reduire(scene(br75, zoom(10*s, 1), zoom(10*s, 1), zoom(11*s, 0)))
	finDeLunette(t, look, 11*s)
	if cov.Published != 1 {
		t.Errorf("couverture %+v", cov)
	}
}

func TestLunetteCoupRecu(t *testing.T) {
	cas := []struct {
		nom    string
		arme   uint32
		modif  func(*grammar.DegatLu)
		finSec uint64 // 0 : le coup ne change rien, le plafond ferme
	}{
		{"arme de la table", br75, nil, 11},
		{"arme hors de la table", sansReglage, nil, 0},
		{"rien retire", br75, func(d *grammar.DegatLu) { d.Bouclier, d.Sante = 0, -3 }, 0},
		{"degat qui laisse la lunette", br75, func(d *grammar.DegatLu) { d.ATag, d.Tag = true, 0x7e6a7461 }, 0},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			in := scene(c.arme, zoom(10*s, 1))
			d := coup(11 * s)
			if c.modif != nil {
				c.modif(&d)
			}
			in.Damages = []grammar.DegatLu{d}
			look, cov := reduire(in)
			if c.finSec == 0 {
				finDeLunette(t, look, 10*s+zoomHoldUS)
				return
			}
			finDeLunette(t, look, c.finSec*s)
			if cov.ByHit != 1 {
				t.Errorf("couverture %+v", cov)
			}
		})
	}
}

func TestLunetteSortieEcriteApresUnCoupPrime(t *testing.T) {
	in := scene(br75, zoom(10*s, 1), zoom(12*s, 0))
	in.Damages = []grammar.DegatLu{coup(11 * s)}
	look, cov := reduire(in)
	finDeLunette(t, look, 12*s)
	if cov.ByExit != 1 || cov.ByHit != 0 {
		t.Errorf("couverture %+v", cov)
	}
}

func TestLunetteArmeInconnueTrancheeParLaBasculeSuivante(t *testing.T) {
	in := FilmInputs{ZoomEvents: []grammar.ZoomEvent{zoom(10*s, 1)}, Damages: []grammar.DegatLu{coup(11 * s)}}
	look, _ := reduire(in)
	finDeLunette(t, look, 10*s+zoomHoldUS) // rien ne prouve la sortie
	in.ZoomEvents = append(in.ZoomEvents, zoom(12*s, 1))
	look, cov := reduire(in)
	if look(slotTest, 11*s) != 0 || look(slotTest, 12*s) != 1 || cov.ByHit != 1 {
		t.Errorf("la seconde entree prouve la sortie au coup : %+v", cov)
	}
}

func TestLunetteChangementDArme(t *testing.T) {
	in := scene(br75, zoom(10*s, 1))
	in.DrawnWeapons = []types.DrawnWeaponRead{{TimestampUS: 11 * s, Slot: slotTest, Principal: 1}}
	look, cov := reduire(in)
	finDeLunette(t, look, 11*s)
	if cov.ByWeaponChange != 1 {
		t.Errorf("couverture %+v", cov)
	}

	in = scene(br75, zoom(10*s, 1))
	in.WeaponChanges = []types.HeldWeaponChange{{TimestampUS: 11 * s, Slot: slotTest, Emplacement: 0, Family: br75}}
	look, _ = reduire(in)
	finDeLunette(t, look, 10*s+zoomHoldUS) // la meme arme reannoncee n est pas un changement
	in.WeaponChanges[0].Family = sansReglage
	look, _ = reduire(in)
	finDeLunette(t, look, 11*s)
}

func TestLunetteFinitALaMortEcrite(t *testing.T) {
	in := scene(sansReglage, zoom(10*s, 1), zoom(13*s, 0))
	in.Vitals = []VitalRead{{TimestampUS: 11 * s, Slot: slotTest, Health: 0}}
	look, cov := reduire(in)
	finDeLunette(t, look, 11*s)
	if cov.ByDeath != 1 {
		t.Errorf("couverture %+v", cov)
	}
}

func TestViesDeLaLunette(t *testing.T) {
	spans := []lifeSpan{
		{slot: 513, from: 1, to: 10}, {slot: 513, from: 20, to: 30}, {slot: 513, from: 50, to: 60},
		{slot: 514, from: 1, to: 10}, {slot: 514, from: 20, to: 30},
	}
	got := scopeLives(spans, []grammar.BipedCreation{{Slot: 513, TimestampUS: 1}, {Slot: 513, TimestampUS: 45}})
	want := []lifeSpan{
		{slot: 513, from: 1, to: 44},             // le trou sans naissance ne coupe pas
		{slot: 513, from: 50, to: math.MaxInt64}, // la derniere vie n a pas de fin ecrite
		{slot: 514, from: 1, to: 19},             // aucune naissance lue : le trou reste une fin
		{slot: 514, from: 20, to: math.MaxInt64},
	}
	if len(got) != len(want) {
		t.Fatalf("vies %+v", got)
	}
	for i := range want {
		if got[i].slot != want[i].slot || got[i].from != want[i].from || got[i].to != want[i].to {
			t.Errorf("vie %d : %+v, attendu %+v", i, got[i], want[i])
		}
	}
}
