package replay

// pad_familles_test.go : LES COMPTEURS DES SOCLES PAR FAMILLE retombent sur leurs totaux.
//
// MUTATION : compter l'occupation d'une famille sous la mauvaise ([padFamilleDe]) - ROUGE.

import "testing"

func TestPadFamilleDe(t *testing.T) {
	cas := map[string]padFamille{
		padWeaponForm(0x11223344): padFamilleArme,
		"powerup_overshield":      padFamillePowerup,
		"equipment_repulsor":      padFamilleEquipement,
		"":                        padFamilleEquipement,
	}
	for weapon, want := range cas {
		if got := padFamilleDe(weapon); got != want {
			t.Errorf("famille de %q = %v, attendu %v", weapon, got, want)
		}
	}
}

func TestDatationParFamille_LaSommeDesFamillesEstLeTotal(t *testing.T) {
	const fam = 0x11223344
	pads := []WeaponPad{
		{Weapon: padWeaponForm(fam)}, {Weapon: "powerup_overshield"}, {Weapon: "equipment_repulsor"}, {Weapon: "equipment_repulsor"},
	}
	pickups := []Pickup{
		{T: 20, W: pickupWeaponForm(fam), Kind: PickupWeapon, XUID: "111"},
		{T: 120, Family: "powerup_overshield", XUID: "222"},
	}
	picks := []PadPickup{
		{Pad: 0, TLow: 10, THigh: 30},   // arme : datee et nommee
		{Pad: 1, TLow: 110, THigh: 130}, // power-up : date et nomme
		{Pad: 2, TLow: 500, THigh: 520}, // equipement : aucun ramassage natif
		{Pad: 3, TLow: 600, THigh: 620}, // equipement : aucun ramassage natif
	}
	st := daterLesOccupations(pads, picks, pickups, nil)
	f := st.Families
	if f.Weapons.Occupations != 1 || f.Weapons.Dated != 1 || f.Weapons.Named != 1 {
		t.Errorf("armes = %+v, attendu 1 occupation datee et nommee", f.Weapons)
	}
	if f.Powerups.Occupations != 1 || f.Powerups.Dated != 1 || f.Powerups.Named != 1 {
		t.Errorf("power-ups = %+v, attendu 1 occupation datee et nommee", f.Powerups)
	}
	if f.Equipment.Occupations != 2 || f.Equipment.Uncovered != 2 || f.Equipment.Dated != 0 {
		t.Errorf("equipements = %+v, attendu 2 occupations non couvertes", f.Equipment)
	}
	somme := func(v func(PadDatingFamily) int) int { return v(f.Weapons) + v(f.Powerups) + v(f.Equipment) }
	for nom, c := range map[string]struct {
		total int
		v     func(PadDatingFamily) int
	}{
		"occupations": {st.Occupations, func(x PadDatingFamily) int { return x.Occupations }},
		"dated":       {st.Dated, func(x PadDatingFamily) int { return x.Dated }},
		"named":       {st.Named, func(x PadDatingFamily) int { return x.Named }},
		"ambiguous":   {st.Ambiguous, func(x PadDatingFamily) int { return x.Ambiguous }},
		"uncovered":   {st.Uncovered, func(x PadDatingFamily) int { return x.Uncovered }},
	} {
		if got := somme(c.v); got != c.total {
			t.Errorf("%s : somme des familles = %d, total = %d", nom, got, c.total)
		}
	}
}

func TestDatationParFamille_UneOccupationAmbigueSeCompteDansSaFamille(t *testing.T) {
	const fam = 0x11223344
	pads := []WeaponPad{{Weapon: padWeaponForm(fam)}, {Weapon: padWeaponForm(fam)}}
	pickups := []Pickup{{T: 20, W: pickupWeaponForm(fam), Kind: PickupWeapon, XUID: "111"}}
	picks := []PadPickup{{Pad: 0, TLow: 10, THigh: 30}, {Pad: 1, TLow: 15, THigh: 40}}
	st := daterLesOccupations(pads, picks, pickups, nil)
	if st.Ambiguous != 2 || st.Families.Weapons.Ambiguous != 2 || st.Families.Equipment.Ambiguous != 0 {
		t.Errorf("ambigues : total %d, armes %d, equipements %d, attendu 2, 2 et 0", st.Ambiguous,
			st.Families.Weapons.Ambiguous, st.Families.Equipment.Ambiguous)
	}
}

func TestGroundWeaponCoverage_FamiliesBalanced(t *testing.T) {
	c := GroundWeaponCoverage{Occupancies: 5, Dated: 3, Unknown: 1, Never: 1, Pads: 1, PowerupPads: 1}
	c.Families.Weapons = GroundWeaponFamily{Pads: 1, Occupancies: 3, Dated: 2, Unknown: 1}
	c.Families.Equipment = GroundWeaponFamily{Pads: 1, Occupancies: 2, Dated: 1, Never: 1}
	if !c.FamiliesBalanced() {
		t.Fatal("ventilation juste jugee desequilibree")
	}
	c.Families.Equipment.Dated = 2 // une occupation comptee deux fois
	if c.FamiliesBalanced() {
		t.Fatal("ventilation fausse jugee equilibree")
	}
}
