package replay

// ground_weapon_pads_apercus_test.go — l'APERÇU HOLOGRAPHIQUE d'un socle : environ 30 s avant l'arme,
// le film crée le même objet au même endroit ; il n'est pas l'arme et ne se prend pas.

import (
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// apercuScan : une création à 1 s, l'arme au même endroit `suivanteUS` plus tard, recensées par les
// images-clés données.
func apercuScan(t *testing.T, suivanteUS uint64, vuesA, vuesB []uint64) WorldObjectScan {
	t.Helper()
	fam := gwTestFamily(t, 0)
	return WorldObjectScan{
		Scanned: true,
		Stats:   types.EquipmentCreationStats{Slots: 4, Anchors: 8, Accepted: 2},
		Creations: []types.EquipmentCreation{
			gwTestCreation(10, 0, 1_000_000, fam, 10, 10),
			gwTestCreation(11, 0, 1_000_000+suivanteUS, fam, 10, 10),
		},
		Keyframes: grammar.WorldObjectKeyframes{
			TimesUS: []uint64{0, 20_000_000, 40_000_000, 60_000_000, 80_000_000},
			SeenUS:  map[types.LifeKey][]uint64{{Slot: 10}: vuesA, {Slot: 11}: vuesB},
		},
	}
}

func TestUnApercuDeSocleNEstPasUneOccupation(t *testing.T) {
	// Aperçu à 1 s, arme à 31,1 s ; un joueur qui attend au socle passe à 25 s : ce passage ne prouve rien.
	scan := apercuScan(t, 30_100_000, []uint64{20_000_000}, []uint64{40_000_000})
	pads, picks, cov, _ := buildWeaponPads(PadScans{Weapons: scan},
		gwTestPositions([]uint64{25_000_000, 45_000_000}, 10, 10), gwTestClock(), padCatalogs{})
	if len(pads) != 1 || len(pads[0].Presence) != 1 || pads[0].Presence[0].T0 != 311 {
		t.Fatalf("un socle à une seule occupation (frame 311) attendu : %+v", pads)
	}
	if got := pads[0].Previews; len(got) != 1 || got[0] != (PadPreview{T0: 10, T1: 311}) {
		t.Fatalf("aperçu [10, 311] attendu, obtenu %+v", got)
	}
	if len(picks) != 1 || cov.Occupancies != 1 || !cov.Balanced() {
		t.Fatalf("une occupation achevée attendue : picks %+v, couverture %+v", picks, cov)
	}
}

func TestUneArmePriseDesSonApparitionResteUneOccupation(t *testing.T) {
	// Même écart, mais l'image-clé de 20 s ne recense déjà plus la première arme : disparition prouvée.
	scan := apercuScan(t, 30_100_000, nil, []uint64{40_000_000})
	pads, _, _, _ := buildWeaponPads(PadScans{Weapons: scan},
		gwTestPositions([]uint64{5_000_000}, 10, 10), gwTestClock(), padCatalogs{})
	if len(pads) != 1 || len(pads[0].Presence) != 2 || len(pads[0].Previews) != 0 {
		t.Fatalf("deux occupations et aucun aperçu attendus : %+v", pads)
	}
}

func TestUnEcartDeCycleNEstPasUnApercu(t *testing.T) {
	// 45 s entre les deux, première arme prise entre-temps : deux occupations.
	scan := apercuScan(t, 45_000_000, []uint64{20_000_000}, []uint64{60_000_000})
	pads, _, _, _ := buildWeaponPads(PadScans{Weapons: scan},
		gwTestPositions([]uint64{25_000_000}, 10, 10), gwTestClock(), padCatalogs{})
	if len(pads) != 1 || len(pads[0].Presence) != 2 || len(pads[0].Previews) != 0 {
		t.Fatalf("deux occupations et aucun aperçu attendus : %+v", pads)
	}
}

func TestLaRemiseDeMancheNEstPasUnApercu(t *testing.T) {
	// La suivante tombe sur une remise de manche : la première arme est réelle.
	objs := []gwPickupObject{
		{Appar: gwPadApparition{TUS: 1_000_000}, Status: gwPickupStatusNever},
		{Appar: gwPadApparition{TUS: 31_100_000}, Status: gwPickupStatusNever},
	}
	if armes, apercus := gwSeparerLesApercus(objs, []int{0, 1}, gwPreuves{resetsUS: []uint64{31_000_000}}); len(armes) != 2 || len(apercus) != 0 {
		t.Fatalf("aucun aperçu attendu : armes %v, aperçus %v", armes, apercus)
	}
	if _, apercus := gwSeparerLesApercus(objs, []int{0, 1}, gwPreuves{}); len(apercus) != 1 {
		t.Fatalf("sans remise de manche, un aperçu attendu : %v", apercus)
	}
}

// TestLesRemisesDeMancheSePlacentSurLAxeDesCreations : l'instant d'une manche, en millisecondes de l'horloge des
// enregistrements, devient un instant du film. MUTATIONS — signe de l'origine, facteur mille, liste vide : ROUGES.
func TestLesRemisesDeMancheSePlacentSurLAxeDesCreations(t *testing.T) {
	recs := deuxManchesFixture(false)
	debuts := objectives.ResolveRoundBounds(recs).Starts()
	if len(debuts) != 1 {
		t.Fatalf("une frontière de manche attendue : %v", debuts)
	}
	origine := int64(3_000)
	attendu := uint64(50_000_000 + (int64(debuts[0])-origine)*1000) //nolint:gosec // positif par construction
	if got := gwRemisesDeManche(recs, &origine, 50_000_000); !slices.Equal(got, []uint64{attendu}) {
		t.Fatalf("remises %v, attendu [%d]", got, attendu)
	}
	if got := gwRemisesDeManche(recs, nil, 50_000_000); got != nil {
		t.Fatalf("sans origine, aucune remise attendue : %v", got)
	}
}

func TestUneArmePriseAuSoclePendantLIntervalleNEstPasUnApercu(t *testing.T) {
	// L'arme d'un râtelier prise 15 s avant la suivante : l'écart des créations tombe dans la fenêtre, et seul
	// le ramassage fait au socle dit qu'il y avait bien une arme.
	scan := apercuScan(t, 30_100_000, []uint64{20_000_000}, []uint64{40_000_000})
	arme := formatWeaponFamily(gwTestFamily(t, 0))
	for _, c := range []struct {
		nom         string
		x           float32
		tUS         uint64
		occupations int
	}{
		{"au socle pendant l'intervalle", 10, 21_000_000, 2},
		{"loin du socle", 20, 21_000_000, 1},
		{"après la création de l'arme", 10, 32_000_000, 1},
	} {
		preuves := gwPreuves{priseAuSocle: gwPrisesAuSocle(
			[]Pickup{{Kind: PickupWeapon, W: arme[2:], tUS: c.tUS}},
			func(Pickup) ([3]float32, bool) { return [3]float32{c.x, 10, 0}, true })}
		got := buildPadsAndCandidates(PadScans{Weapons: scan},
			gwTestPositions([]uint64{25_000_000, 45_000_000}, 10, 10), gwTestClock(), padCatalogs{}, preuves)
		if len(got.Pads) != 1 || len(got.Pads[0].Presence) != c.occupations {
			t.Errorf("%s : %+v, attendu %d occupation(s)", c.nom, got.Pads, c.occupations)
		}
	}
}
