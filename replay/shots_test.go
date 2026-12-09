package replay

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// grilleDeTest est la grille des tests de tirs : origine à 1 s, frames de 100 ms.
var grilleDeTest = replayClock{origin: 1_000_000, step: 100_000}

// posAt fabrique un échantillon de position portant un cap de visée i21.
func posAt(slot uint32, tUS uint64, x, y float32, headingDeg float64) grammar.BipedPosition {
	p := grammar.BipedPosition{Slot: slot, TimestampUS: tUS, X: x, Y: y, HasWorld: true}
	p.HasYaw = true
	// AimHeadingDeg = 360*(q+0.5)/4096 : on inverse pour poser le cap voulu.
	p.YawRaw = uint32(headingDeg/360*4096 - 0.5)
	return p
}

func fireAt(tUS uint64, playerIdx int, headingDeg float64) grammar.FireEvent {
	e := grammar.FireEvent{TimestampUS: tUS, FilmIndex: playerIdx, WeaponID: 0x6ACDC44D42C9679F}
	code, ok := grammar.EncodeAimVector(unitFromHeading(headingDeg), grammar.FireAimBits)
	if !ok {
		panic("largeur de visée refusée")
	}
	v, ok := grammar.DecodeAimVectorChecked(code, grammar.FireAimBits)
	if !ok {
		panic("visée non décodable")
	}
	e.HasAim, e.Aim = true, v
	return e
}

func unitFromHeading(deg float64) [3]float32 {
	r := deg * math.Pi / 180
	return [3]float32{float32(math.Cos(r)), float32(math.Sin(r)), 0}
}

// TestBuildShots_PlacesShotOnItsOwnerSlot : le tir est posé à la position du slot que le pont
// désigne pour son auteur.
//
// LE PONT EST FOURNI EXPLICITEMENT, et c'est plus honnête qu'avant : ce test portait sur
// `voteSlotOwners`, qui construisait le pont en faisant élire un propriétaire par la visée.
// Cette fonction est supprimée. La construction du pont est testée là où elle vit désormais
// (lives_test.go, à partir du fil des morts) ; ici on teste ce que buildShots en fait.
func TestBuildShots_PlacesShotOnItsOwnerSlot(t *testing.T) {
	var pos []grammar.BipedPosition
	for i := range uint64(20) {
		ts := 1_000_000 + i*50_000
		pos = append(pos, posAt(10, ts, 1, 1, 90))  // slot 10 regarde vers +Y
		pos = append(pos, posAt(11, ts, 5, 5, 270)) // slot 11 regarde vers -Y
	}
	events := []grammar.FireEvent{
		surUnite(fireAt(1_200_000, 3, 90), 10),
		surUnite(fireAt(1_300_000, 3, 90), 10),
		{TimestampUS: 1_400_000, FilmIndex: 3, WeaponID: 1, Unit: grammar.UnitRef{Present: true, Slot: 10, Gen: 1}}, // sans visée lue dans le record
	}
	shots, _, cov := buildShots(indexBySlot(pos), events, grilleDeTest, occupantsPlats(map[uint32]int{10: 3}), nouveauViseur(pos, nil, nil))
	// L'invariant de couverture vaut AUSSI sur le cas nominal : tout ce qui existait est
	// soit rattache, soit rejete sous une cause nommee.
	if !cov.Balanced() {
		t.Errorf("fuite dans la couverture : %+v", cov)
	}
	if len(shots) != 3 {
		t.Fatalf("tirs publiés = %d, attendu 3 : %+v", len(shots), shots)
	}
	for _, s := range shots {
		if s.Slot != 10 {
			t.Errorf("tir rattaché au slot %d, attendu 10", s.Slot)
		}
		if s.X != 1 || s.Y != 1 {
			t.Errorf("origine = (%v, %v), attendu la position du tireur (1, 1)", s.X, s.Y)
		}
	}
	if shots[0].Weapon != "0x6ACDC44D42C9679F" {
		t.Errorf("arme = %q, attendu l'identifiant 64 bits en hexadécimal", shots[0].Weapon)
	}
	// La direction est la visée i21 du tireur, que le record porte la sienne ou non.
	for i, s := range shots {
		if s.H != 90 {
			t.Errorf("tir %d : cap %v, attendu 90 (la visée i21 du slot 10)", i, s.H)
		}
	}
}

// TestBuildShots_AmbiguPoseSurLeSlotLePlusProche : deux bipeds du même joueur répliquent au même
// instant. Aucun n'est désigné par la visée (vote supprimé), mais le tir n'est plus écarté : il se
// pose sur le slot dont l'échantillon est le plus proche dans le temps (à égalité, le plus petit) et
// il est marqué `position.ambiguous`.
func TestBuildShots_AmbiguPoseSurLeSlotLePlusProche(t *testing.T) {
	var pos []grammar.BipedPosition
	for i := range uint64(20) {
		ts := 1_000_000 + i*50_000
		pos = append(pos, posAt(10, ts, 1, 1, 90))
		pos = append(pos, posAt(11, ts, 5, 5, 90)) // même cap : ambigu
	}
	// L'unité nomme un corps (slot 12) qui ne tient aucune position à ces instants : le tir passe par le pont, qui en trouve deux.
	pos = append(pos, posAt(12, 90_000_000, 0, 0, 0))
	events := []grammar.FireEvent{surUnite(fireAt(1_200_000, 3, 90), 12), surUnite(fireAt(1_300_000, 3, 90), 12)}
	shots, orphans, cov := buildShots(indexBySlot(pos), events, grilleDeTest, occupantsPlats(map[uint32]int{10: 3, 11: 3}), nouveauViseur(pos, nil, nil))
	if len(shots) != len(events) || len(orphans) != 0 {
		t.Fatalf("tirs = %+v, orphelins = %+v ; attendu %d tirs posés, aucun orphelin", shots, orphans, len(events))
	}
	for i, s := range shots {
		if s.Slot != 10 {
			t.Errorf("tir %d sur le slot %d, attendu 10 (écart égal : le plus petit)", i, s.Slot)
		}
	}
	if cov.Position.Ambiguous != len(events) || cov.Attached != len(events) || cov.Ambiguous != 0 {
		t.Errorf("couverture %+v, position %+v : attendu %d tirs ambigus, tous rattachés", cov, cov.Position, len(events))
	}
	if !cov.Balanced() {
		t.Errorf("fuite dans la couverture : %+v", cov)
	}
}

// TestUnTirTronqueAvecUniteSurUnePisteSortDansLesTirsSansArme : un record de tir dont l'en-tete deborde du paquet
// ([grammar.FireEvent.Truncated]) mais dont la reference d'unite tient est un tir qui a eu lieu et dont l'instant est lu. Quand
// l'unite a une piste, il est publie comme les autres tirs de l'unite : une ligne `shots[]`, SANS arme, comptee rattachee par
// l'unite dans `coverage.shots`. Sans piste pour son unite, il est ecarte et compte comme tout tir sans slot. DECISION ACCEPTEE
// (revue de c023896 et edb1b3b) : l'effet est voulu, il est fige ici.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ecarter les tirs tronques de buildShots ; leur poser l'arme d'un autre tir.
func TestUnTirTronqueAvecUniteSurUnePisteSortDansLesTirsSansArme(t *testing.T) {
	pos := []grammar.BipedPosition{posAt(10, 1_000_000, 1, 1, 90)}
	tronque := func(slot uint32) grammar.FireEvent {
		return grammar.FireEvent{TimestampUS: 1_000_000, FilmIndex: -1, Truncated: true,
			Unit: grammar.UnitRef{Present: true, Slot: slot}}
	}
	horloge := replayClock{origin: 1_000_000, step: 100_000}

	shots, _, cov := buildShots(indexBySlot(pos), []grammar.FireEvent{tronque(10)}, horloge, occupantsPlats(map[uint32]int{10: 3}), nouveauViseur(pos, nil, nil))
	if len(shots) != 1 || shots[0].Slot != 10 || shots[0].Weapon != "" {
		t.Fatalf("tirs %+v : attendu une ligne du slot 10 sans arme", shots)
	}
	if cov.Available != 1 || cov.ByUnit != 1 || !cov.Balanced() {
		t.Errorf("couverture %+v : attendu 1 tir disponible, rattache par l'unite, bilan juste", cov)
	}

	shots, _, cov = buildShots(indexBySlot(pos), []grammar.FireEvent{tronque(99)}, horloge, occupantsPlats(map[uint32]int{10: 3}), nouveauViseur(pos, nil, nil))
	if len(shots) != 0 || cov.NoSlot != 1 || !cov.Balanced() {
		t.Errorf("unite sans piste : tirs %+v couverture %+v, attendu aucun tir et un tir sans slot", shots, cov)
	}
}

// surUnite donne à un enregistrement de tir l'unité (référence 0) du corps `slot` : un enregistrement
// sans unité n'est pas un tir.
func surUnite(e grammar.FireEvent, slot uint32) grammar.FireEvent {
	e.Unit = grammar.UnitRef{Present: true, Slot: slot, Gen: 1}
	return e
}
