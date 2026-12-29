package replay

// ground_weapon_pads_apercus_test.go — l'APERÇU HOLOGRAPHIQUE d'un socle : environ 30 s avant l'arme,
// le film crée le même objet au même endroit ; il n'est pas l'arme et ne se prend pas.

import (
	"testing"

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
	if armes, apercus := gwSeparerLesApercus(objs, []int{0, 1}, []uint64{31_000_000}); len(armes) != 2 || len(apercus) != 0 {
		t.Fatalf("aucun aperçu attendu : armes %v, aperçus %v", armes, apercus)
	}
	if _, apercus := gwSeparerLesApercus(objs, []int{0, 1}, nil); len(apercus) != 1 {
		t.Fatalf("sans remise de manche, un aperçu attendu : %v", apercus)
	}
}
