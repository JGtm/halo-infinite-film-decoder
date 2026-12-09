package replay

import (
	"context"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

func jaugeDe(v float32) *float32 { return &v }

// TestMarkChargedShots_Release reproduit la lecture que le client documente sur un film réel
// (Pistolet à plasma) : une série de lectures de jauge qui montent d'exactement un quantum, puis une
// lecture qui saute de plus (le coût du tir chargé), avec un tir à l'instant de cette lecture.
// Forme confirmée : lectures espacées d'au plus 50 ms, un quantum chacune, au moins minDrainSteps,
// puis un saut à la milliseconde du tir.
func TestMarkChargedShots_Release(t *testing.T) {
	const slot = uint32(603)
	base := float32(0.1)
	drainMs := []int64{441400, 441417, 441434, 441451, 441468, 441485, 441502}
	var reads []AmmoRead
	for i, ms := range drainMs {
		reads = append(reads, AmmoRead{Slot: slot, W: 0, Ms: int(ms), Gauge: jaugeDe(base + float32(i)*gaugeQuantumF32)})
	}
	releaseMs := int64(441519)
	reads = append(reads, AmmoRead{Slot: slot, W: 0, Ms: int(releaseMs), Gauge: jaugeDe(base + float32(len(drainMs))*gaugeQuantumF32 + 5*gaugeQuantumF32)})

	shots := []Shot{
		{Slot: slot, tUS: uint64(releaseMs) * uint64(fullRateTimeUnitUS)}, // le relâchement chargé
		{Slot: slot, tUS: 100_000 * uint64(fullRateTimeUnitUS)},           // un tir ordinaire, sans rapport
	}
	markChargedShots(shots, reads, 0)

	if !shots[0].Charged {
		t.Errorf("le tir à l'instant du relâchement de la jauge doit être Charged")
	}
	if shots[1].Charged {
		t.Errorf("un tir loin de tout relâchement de jauge ne doit pas être Charged")
	}
}

// TestMarkChargedShots_NoDrain : aucun tir n'est marqué quand la jauge ne montre aucune charge tenue
// (arme sans jauge, ou tir au coup par coup sans montée avant) : le négatif que le décodeur ne doit
// jamais inventer.
func TestMarkChargedShots_NoDrain(t *testing.T) {
	const slot = uint32(604)
	shots := []Shot{{Slot: slot, tUS: 50_000 * uint64(fullRateTimeUnitUS)}}
	markChargedShots(shots, nil, 0)
	if shots[0].Charged {
		t.Errorf("un tir sans aucune lecture de munitions ne doit pas être Charged")
	}
}

// TestMarkChargedShots_ShortRunIgnored : une montée plus courte que minDrainSteps (bruit, ou lecture
// de changement d'arme) ne marque jamais un relâchement.
func TestMarkChargedShots_ShortRunIgnored(t *testing.T) {
	const slot = uint32(605)
	base := float32(0.1)
	reads := []AmmoRead{
		{Slot: slot, W: 0, Ms: 1000, Gauge: jaugeDe(base)},
		{Slot: slot, W: 0, Ms: 1017, Gauge: jaugeDe(base + gaugeQuantumF32)},
		{Slot: slot, W: 0, Ms: 1034, Gauge: jaugeDe(base + 10*gaugeQuantumF32)}, // saut après un seul pas
	}
	shots := []Shot{{Slot: slot, tUS: 1034 * uint64(fullRateTimeUnitUS)}}
	markChargedShots(shots, reads, 0)
	if shots[0].Charged {
		t.Errorf("un saut après moins de minDrainSteps lectures d'un quantum n'est pas un relâchement de charge")
	}
}

// TestLaPoseDesMunitionsMarqueLesTirsCharges : la cuisson marque les tirs avec les lectures de jauge
// qu'elle vient de publier, sur l'axe du document (origine du film retranchée).
func TestLaPoseDesMunitionsMarqueLesTirsCharges(t *testing.T) {
	const origine = uint64(1_000_000)
	var deltas []types.InventoryDelta
	ajouter := func(us uint64, fracQ uint32) {
		deltas = append(deltas, types.InventoryDelta{TimestampUS: us, Slot: 3,
			Ammo: []types.InventoryDeltaAmmo{{WeaponSlot: 1, FracQ: &fracQ}}})
	}
	for i := range 8 { // huit lectures d'un quantum, 17 ms d'écart
		ajouter(origine+uint64(17_000*(i+1)), 100+uint32(i))
	}
	relache := origine + 17_000*9
	ajouter(relache, 100+7+5) // le saut du tir chargé : plus d'un quantum
	a := &assemblage{ctx: context.Background(), origin: origine, step: 100_000}
	a.doc.FrameCount = 20
	a.doc.Coverage = &Coverage{}
	a.doc.Tracks = []Track{{Slot: 3}}
	a.doc.Shots = []Shot{{Slot: 3, tUS: relache}, {Slot: 3, tUS: origine + 1_900_000}}
	a.opt.Inventory, a.opt.InventoryDeltas = []types.KeyframeInventory{}, deltas
	a.poserLesMunitions()
	if !a.doc.Shots[0].Charged || a.doc.Shots[1].Charged {
		t.Errorf("tirs = %+v : attendu seul le tir du relâchement marqué", a.doc.Shots)
	}
}
