package replay

import (
	"testing"
)

func mag(v uint32) *uint32     { return &v }
func jauge(v float32) *float32 { return &v }

func assemblageDeMunitions(creationsLues bool, reads []AmmoRead, armes []WeaponStat) *assemblage {
	a := &assemblage{}
	a.opt.ProjectileCreations.Stats.Scanned = creationsLues
	a.doc.Tracks = []Track{{Slot: 600, XUID: xuidA}}
	k := 0
	a.doc.Loadouts = []Loadout{{T: 0, Slot: 600, W: []string{"a0955e9e", "841ac5e5"}, K: []int{0, 1}, Src: "birth"}}
	a.doc.WeaponChanges = []WeaponChange{{T: 50, Slot: 600, Kind: WeaponSwapped, W: "48c19d2d", K: &k}}
	a.doc.AmmoReads = reads
	a.doc.Coverage = &Coverage{Hits: &HitCoverage{Frames: 1000}}
	a.doc.ShotStats = []ShotStat{{XUID: xuidA, Shots: 10, ShotEvents: 10, Hits: 5, Messages: 5, Weapons: armes}}
	return a
}

// TestLesBaissesDuChargeurDuRayonSontSesTirs : sur les trames delta, chaque baisse du chargeur pendant que l'emplacement tient le Rayon est un
// tir exact ; une remontee (rechargement) n'en est pas un ; apres l'echange d'arme, les baisses ne sont plus au Rayon ; sans lecture delta,
// le repli du bilan reste.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter les remontees ; compter les baisses d'une autre arme ; compter les lectures d'images-cles ;
// ecraser le repli sans lecture.
func TestLesBaissesDuChargeurDuRayonSontSesTirs(t *testing.T) {
	rayon := "0xA0955E9E42C9679F"
	repli := func() []WeaponStat { return []WeaponStat{{Weapon: rayon, Shots: 7, ShotsApprox: 7}} }
	reads := []AmmoRead{
		{T: 10, Ms: 100, Slot: 600, W: 0, Mag: mag(100), Src: GrenadeSrcDelta}, {T: 12, Ms: 120, Slot: 600, W: 0, Mag: mag(97), Src: GrenadeSrcDelta},
		{T: 14, Ms: 140, Slot: 600, W: 0, Mag: mag(90), Src: GrenadeSrcDelta}, {T: 20, Ms: 200, Slot: 600, W: 0, Mag: mag(100), Src: GrenadeSrcDelta},
		{T: 22, Ms: 220, Slot: 600, W: 0, Mag: mag(98), Src: GrenadeSrcDelta},
		{T: 60, Ms: 600, Slot: 600, W: 0, Mag: mag(30), Src: GrenadeSrcDelta}, {T: 62, Ms: 620, Slot: 600, W: 0, Mag: mag(25), Src: GrenadeSrcDelta},
	}
	a := assemblageDeMunitions(true, reads, repli())
	a.ajusterLesTirsParLesMunitions()
	s := a.doc.ShotStats[0]
	if len(s.Weapons) != 1 || s.Weapons[0].Shots != 3+7+2 || s.Weapons[0].ShotsApprox != 0 || s.Shots != 12 {
		t.Errorf("bilan %+v : 12 tirs exacts attendus (3, 7, 2)", s)
	}
	a = assemblageDeMunitions(true, []AmmoRead{{T: 10, Slot: 600, W: 0, Mag: mag(100), Src: GrenadeSrcKeyframe}, {T: 12, Slot: 600, W: 0, Mag: mag(40), Src: GrenadeSrcKeyframe}}, repli())
	a.ajusterLesTirsParLesMunitions()
	if w := a.doc.ShotStats[0].Weapons[0]; w.Shots != 7 || w.ShotsApprox != 7 {
		t.Errorf("sans lecture delta : %+v, le repli (7, approximatif) devait rester", w)
	}
}

// TestLeRepliDuMarteauParLaBatterie : sans couche de projectiles crees, un dixieme de batterie use vaut un coup, soit 21 tirs, approximatifs ; avec
// la couche lue, le compte des projectiles fait foi et la batterie n'y touche pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : appliquer le repli quand la couche est lue ; oublier le marquage ; ne pas multiplier par 21.
func TestLeRepliDuMarteauParLaBatterie(t *testing.T) {
	marteau := "0x841AC5E542C9679F"
	reads := []AmmoRead{
		{T: 10, Ms: 100, Slot: 600, W: 1, Gauge: jauge(0), Src: GrenadeSrcDelta}, {T: 12, Ms: 120, Slot: 600, W: 1, Gauge: jauge(0.10), Src: GrenadeSrcDelta},
		{T: 14, Ms: 140, Slot: 600, W: 1, Gauge: jauge(0.30), Src: GrenadeSrcDelta}, {T: 16, Ms: 160, Slot: 600, W: 1, Gauge: jauge(0.31), Src: GrenadeSrcDelta},
	}
	arme := func(a *assemblage) *WeaponStat {
		for i, w := range a.doc.ShotStats[0].Weapons {
			if w.Weapon == marteau {
				return &a.doc.ShotStats[0].Weapons[i]
			}
		}
		return nil
	}
	a := assemblageDeMunitions(false, reads, nil)
	a.ajusterLesTirsParLesMunitions()
	if w := arme(a); w == nil || w.Shots != 3*21 || w.ShotsApprox != 3*21 {
		t.Errorf("repli : %+v, attendu 63 tirs approximatifs (trois coups : +0,10 puis +0,20)", w)
	}
	a = assemblageDeMunitions(true, reads, nil)
	a.ajusterLesTirsParLesMunitions()
	if w := arme(a); w != nil {
		t.Errorf("couche lue : %+v, la batterie ne doit pas compter", w)
	}
}

// TestLesMunitionsApresLaFinDuMatchNeComptentPas : comme les tirs ecrits et les touches, une lecture du chargeur ou de la batterie faite a
// partir de la fin du match ([axeDeFrames.finDuMatchUS], la queue du film retranchee) n'est pas comptee : l'API ne compte rien apres elle.
// Axe de 300 frames de 33 ms : la fin du match tombe a la frame 71 ; le Rayon baisse de 3 avant elle et de 50 apres, le Marteau use un
// dixieme de batterie avant elle et deux apres.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter les baisses ou les coups apres la fin ; compter une lecture apres la fin comme une lecture
// du Rayon (un joueur qui n'a lu son Rayon qu'apres la fin perdrait son repli).
func TestLesMunitionsApresLaFinDuMatchNeComptentPas(t *testing.T) {
	rayon, marteau := "0xA0955E9E42C9679F", "0x841AC5E542C9679F"
	reads := []AmmoRead{
		{T: 10, Ms: 330, Slot: 600, W: 0, Mag: mag(100), Src: GrenadeSrcDelta}, {T: 12, Ms: 396, Slot: 600, W: 0, Mag: mag(97), Src: GrenadeSrcDelta},
		{T: 72, Ms: 2376, Slot: 600, W: 0, Mag: mag(77), Src: GrenadeSrcDelta}, {T: 80, Ms: 2640, Slot: 600, W: 0, Mag: mag(47), Src: GrenadeSrcDelta},
		{T: 10, Ms: 330, Slot: 600, W: 1, Gauge: jauge(0), Src: GrenadeSrcDelta}, {T: 12, Ms: 396, Slot: 600, W: 1, Gauge: jauge(0.10), Src: GrenadeSrcDelta},
		{T: 75, Ms: 2475, Slot: 600, W: 1, Gauge: jauge(0.30), Src: GrenadeSrcDelta},
	}
	assemble := func(reads []AmmoRead, armes []WeaponStat) *assemblage {
		a := assemblageDeMunitions(false, reads, armes)
		a.doc.WeaponChanges = nil // le Rayon reste en main jusqu a la fin du film
		a.origin, a.step, a.doc.FrameCount = 0, 33_000, 300
		a.ajusterLesTirsParLesMunitions()
		return a
	}
	tirs := func(a *assemblage, id string) (int, int, bool) {
		for _, w := range a.doc.ShotStats[0].Weapons {
			if w.Weapon == id {
				return w.Shots, w.ShotsApprox, true
			}
		}
		return 0, 0, false
	}
	a := assemble(reads, nil)
	if n, _, _ := tirs(a, rayon); n != 3 {
		t.Errorf("Rayon : %d tirs, attendu 3 (les 50 baisses apres la fin ne comptent pas)", n)
	}
	if n, _, _ := tirs(a, marteau); n != 21 {
		t.Errorf("Marteau : %d tirs, attendu 21 (un coup avant la fin, deux apres)", n)
	}
	a = assemble(reads[2:4], []WeaponStat{{Weapon: rayon, Shots: 7, ShotsApprox: 7}})
	if n, approx, _ := tirs(a, rayon); n != 7 || approx != 7 {
		t.Errorf("Rayon lu seulement apres la fin : %d tirs (%d approximatifs), le repli (7, approximatif) devait rester", n, approx)
	}
}
