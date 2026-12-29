package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Une arme de socle créée au repos puis délogée plus tard reste sur son socle jusqu'au premier échantillon
// de sa piste ; une arme lâchée, ou une piste qui commence avec la création, ne se repose jamais d'abord.
func TestGwRestUntilArmeDeSocleDelogeePlusTard(t *testing.T) {
	const t0 = 1_000_000
	track := func(first uint64) types.ProjectileTrack {
		return types.ProjectileTrack{Pts: []types.ProjectileSample{{TimestampUS: first}, {TimestampUS: first + 500_000}}}
	}
	if got := gwRestUntil(gwClassSpawned, t0, track(75_000_000), true); got != 75_000_000 {
		t.Fatalf("arme de socle délogée : RestUntil = %d, 75000000 attendu", got)
	}
	if got := gwRestUntil(gwClassSpawned, t0, track(t0+gwPickupTrackTolUS), true); got != 0 {
		t.Fatalf("piste dans la tolérance de création : RestUntil = %d, 0 attendu", got)
	}
	if got := gwRestUntil(gwClassDropped, t0, track(75_000_000), true); got != 0 {
		t.Fatalf("arme lâchée : RestUntil = %d, 0 attendu", got)
	}
	if got := gwRestUntil(gwClassSpawned, t0, types.ProjectileTrack{}, false); got != 0 {
		t.Fatalf("jamais bougé : RestUntil = %d, 0 attendu", got)
	}
}

// L'occupation d'une arme de socle délogée finit à son premier mouvement avec une fenêtre OUVERTE
// (tLow < tHigh) : une fenêtre écrasée est la sentinelle des lecteurs « jamais vidé » et dessinait le
// socle plein jusqu'à la fin.
func TestGwBuildPadFenetreDUneArmeDelogeeResteOuverte(t *testing.T) {
	clock := replayClock{origin: 0, step: 33_000, frames: 5000}
	o := gwPickupObject{
		Appar:       gwPadApparition{TUS: 0, Class: gwClassSpawned, HasDelta: true},
		RestUntilUS: 2283 * 33_000,
		Bounds:      gwPickupBounds{NeverPicked: true},
		Status:      gwPickupStatusNever,
	}
	pad, picks := gwBuildPad(gwPadCluster{TS: []uint64{0}}, []gwPickupObject{o}, []int{0}, clock, &GroundWeaponCoverage{}, gwPreuves{})
	p := pad.Presence[0]
	if p.THigh != 2283 || p.TLow != 2282 {
		t.Fatalf("présence = %+v, tLow 2282 et tHigh 2283 attendus", p)
	}
	if len(picks) != 1 || picks[0].TLow != 2282 || picks[0].THigh != 2283 {
		t.Fatalf("occupations = %+v, une occupation achevée 2282..2283 attendue", picks)
	}
}

// Une arme au sol qui a bougé publie sa piste de vie comme son vol, tous les échantillons du film gardés.
func TestLesArmesAuSolPubliantLeurVol(t *testing.T) {
	clock := replayClock{origin: 0, step: 33_000, frames: 5000}
	life := types.ProjectileTrack{Pts: []types.ProjectileSample{
		{TimestampUS: 75_340_000, X: -14.9, Y: -7.9, Z: 80.6},
		{TimestampUS: 75_357_000, X: -15.1, Y: -7.8, Z: 80.8},
		{TimestampUS: 75_390_000, X: -15.5, Y: -7.6, Z: 80.9},
		{TimestampUS: 75_420_000, X: -15.9, Y: -7.4, Z: 80.8},
	}}
	o := gwPickupObject{
		Appar: gwPadApparition{TUS: 0, Class: gwClassSpawned, HasDelta: true},
		Pos:   [3]float32{-15.9, -7.4, 80.8}, Moved: true, RestUntilUS: 75_340_000, Life: life,
		Bounds: gwPickupBounds{NeverPicked: true}, DropperSlot: -1,
	}
	items, _ := buildGroundWeaponItems([]gwPickupObject{o}, nil, nil, clock)
	if len(items) != 1 || items[0].Flight == nil {
		t.Fatalf("armes = %+v, une arme avec un vol attendue", items)
	}
	f := items[0].Flight
	if f.T0 != items[0].T0 || len(f.P) < 2 || len(f.Z) != len(f.P) {
		t.Fatalf("vol = %+v, t0 %d et des points de grille avec hauteurs attendus", f, items[0].T0)
	}
	if f.FullRate == nil || len(f.FullRate.T) != len(life.Pts) {
		t.Fatalf("fullRate = %+v, les %d échantillons attendus", f.FullRate, len(life.Pts))
	}
	o.Life, o.Moved, o.Appar.HasDelta = types.ProjectileTrack{}, false, true
	if items, _ = buildGroundWeaponItems([]gwPickupObject{o}, nil, nil, clock); items[0].Flight != nil {
		t.Fatalf("sans piste de vie : vol = %+v, aucun attendu", items[0].Flight)
	}
}

// La couche des armes au sol commence un objet reposé puis déplacé à son premier mouvement, pas à sa
// création ; la chaîne des socles le compte au repos.
func TestLesArmesAuSolCommencentAuPremierMouvement(t *testing.T) {
	clock := replayClock{origin: 0, step: 1_000_000 / 30, frames: 30 * 200}
	o := gwPickupObject{
		Appar:       gwPadApparition{TUS: 1_000_000, Class: gwClassSpawned, HasDelta: true},
		Pos:         [3]float32{-17.5, -6.5, 80.7},
		Moved:       true,
		RestUntilUS: 75_000_000,
		Bounds:      gwPickupBounds{NeverPicked: true},
		DropperSlot: -1,
	}
	items, _ := buildGroundWeaponItems([]gwPickupObject{o}, nil, nil, clock)
	if len(items) != 1 || items[0].T0 != clock.frame(75_000_000) {
		t.Fatalf("armes = %+v, une arme commençant à la frame %d attendue", items, clock.frame(75_000_000))
	}
	var n padChainCounts
	if app, _ := gwAtRestOf([]gwPickupObject{o}, &n); len(app) != 1 || n.atRest != 1 {
		t.Fatalf("gwAtRestOf garde %d (au repos %d), l'objet reposé attendu", len(app), n.atRest)
	}
}
