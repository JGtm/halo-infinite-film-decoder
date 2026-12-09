package replay

import "testing"

// Un candidat de socle (une seule apparition) porte ses occupations achevées, `Pad` étant l'index du
// candidat dans la liste : sans elles, un candidat que le serveur promeut perdait sa prise et son arme
// restait dessinée sur son socle.
func TestLesCandidatsDeSoclePortentLeursOccupations(t *testing.T) {
	clock := replayClock{origin: 0, step: 33_000, frames: 5000}
	pris := gwPickupObject{
		Appar:  gwPadApparition{TUS: 0, Class: gwClassSpawned},
		Bounds: gwPickupBounds{LowUS: 33_000 * 100, HighUS: 33_000 * 120},
		Status: gwPickupStatusDated,
	}
	autre := pris
	autre.Appar.TUS = 33_000 * 10
	cands, picks := gwPadCandidates(
		[]gwPadCluster{{TS: []uint64{0}}, {TS: []uint64{33_000 * 10}}}, []int{0, 1},
		[]gwPickupObject{pris, autre}, map[int][]int{0: {0}, 1: {1}}, clock)
	if len(cands) != 2 || len(picks) != 2 {
		t.Fatalf("%d candidats, %d occupations, 2 et 2 attendus", len(cands), len(picks))
	}
	if picks[0].Pad != 0 || picks[1].Pad != 1 || picks[0].TLow != 100 || picks[0].THigh != 120 {
		t.Errorf("occupations %+v : pad 0 puis 1, fenêtre 100..120 attendus", picks)
	}
}

// La datation des candidats se fait APRÈS celle des socles, sur les ramassages natifs que celle-ci a
// laissés libres : un ramassage qui date un socle ne date jamais un candidat.
func TestLaDatationDesCandidatsLaisseLesSoclesPrioritaires(t *testing.T) {
	const fam, autre = 0x11223344, 0x55667788
	pads := []WeaponPad{{Weapon: padWeaponForm(fam)}}
	cands := []WeaponPad{{Weapon: padWeaponForm(fam)}, {Weapon: padWeaponForm(autre)}}
	pickups := []Pickup{
		{T: 20, W: pickupWeaponForm(fam), Kind: PickupWeapon, XUID: "111"},
		{T: 50, W: pickupWeaponForm(autre), Kind: PickupWeapon, XUID: "222"},
	}
	picks := []PadPickup{{Pad: 0, TLow: 10, THigh: 30}}
	candPicks := []PadPickup{{Pad: 0, TLow: 10, THigh: 30}, {Pad: 1, TLow: 40, THigh: 60}}
	d := lireLesOccupations(pads, picks, pickups)
	d.trancherParLeCycle(nil)
	st := d.daterLesCandidats(cands, candPicks, nil)
	if picks[0].T == nil || *picks[0].T != 20 {
		t.Fatalf("le socle n'est pas daté par son ramassage : %+v", picks[0])
	}
	if candPicks[0].T != nil {
		t.Errorf("le candidat 0 est daté par le ramassage du socle : %+v", candPicks[0])
	}
	if candPicks[1].T == nil || *candPicks[1].T != 50 || candPicks[1].XUID == nil || *candPicks[1].XUID != "222" {
		t.Errorf("le candidat 1 n'est pas daté par le ramassage libre : %+v", candPicks[1])
	}
	if st.Dated != 1 {
		t.Errorf("stats des candidats %+v, une datation attendue", st)
	}
}
