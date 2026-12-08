package grammar

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les familles des tests : le Rayon de Sentinelle (chargeur de 250 au catalogue des contenances) et une
// arme ordinaire, dont le chargeur tient sous l'enveloppe.
const (
	familleDuRayon    = 0xa0955e9e
	familleOrdinaire  = 0xc30d87c7
	slotDesTestsArmes = 600
)

// armesDeTest : le slot 600 nait a 1 000 us avec le Rayon a l'emplacement 0 et l'arme ordinaire a l'emplacement 1.
func armesDeTest() *ArmesDesEmplacements {
	return NouvellesArmesDesEmplacements(
		[]BipedCreation{{Slot: slotDesTestsArmes, Generation: 1, TimestampUS: 1_000}},
		[]types.BirthLoadout{{TimestampUS: 1_000, Slot: slotDesTestsArmes, Generation: 1, Weapons: []types.BirthWeapon{
			{Emplacement: 0, Family: familleDuRayon}, {Emplacement: 1, Family: familleOrdinaire}}}},
		nil, nil)
}

// lectureDeChargeur publie dans le scanner un chargeur lu a l'emplacement `k` du slot des tests, a l'instant `us`.
func lectureDeChargeur(sc *invDeltaScanner, k int, mag uint32, us uint64) types.InventoryDelta {
	sc.ammo = [invDeltaWeaponSlots]invDeltaAmmoAcc{}
	sc.ammo[k] = invDeltaAmmoAcc{Read: true, HasMag: true, Mag: mag}
	rec := types.InventoryDelta{Slot: slotDesTestsArmes, TimestampUS: us}
	sc.collectAmmo(&rec)
	return rec
}

// TestLaPorteDesMunitionsSuitLArmeDeLEmplacement fige la porte du canal des munitions : un chargeur au-dela de l'enveloppe
// n'est pas une contamination quand l'arme que le film ecrit pour son emplacement le porte (le Rayon de Sentinelle, 250) ; il en
// reste une sur une arme dont le chargeur tient sous l'enveloppe, au-dela de la contenance du Rayon, et quand l'arme de
// l'emplacement n'est pas connue.
func TestLaPorteDesMunitionsSuitLArmeDeLEmplacement(t *testing.T) {
	t.Run("chargeur plein du Rayon : publie, pas un depassement", func(t *testing.T) {
		sc := &invDeltaScanner{armes: armesDeTest()}
		rec := lectureDeChargeur(sc, 0, 250, 2_000)
		if len(rec.Ammo) != 1 || rec.Ammo[0].Mag == nil || *rec.Ammo[0].Mag != 250 {
			t.Fatalf("chargeur du Rayon non publie : %+v", rec.Ammo)
		}
		if sc.st.MagOutOfEnvelope != 0 || sc.st.MagCarriedAboveEnvelope != 1 {
			t.Fatalf("stats %+v, attendu MagOutOfEnvelope=0 MagCarriedAboveEnvelope=1", sc.st)
		}
	})
	t.Run("au-dela de la contenance du Rayon : depassement", func(t *testing.T) {
		sc := &invDeltaScanner{armes: armesDeTest()}
		if rec := lectureDeChargeur(sc, 0, 251, 2_000); len(rec.Ammo) != 0 {
			t.Fatalf("chargeur 251 publie sous le Rayon : %+v", rec.Ammo)
		}
		if sc.st.MagOutOfEnvelope != 1 {
			t.Fatalf("stats %+v, attendu MagOutOfEnvelope=1", sc.st)
		}
	})
	t.Run("arme ordinaire au-dela de l'enveloppe : depassement", func(t *testing.T) {
		sc := &invDeltaScanner{armes: armesDeTest()}
		if rec := lectureDeChargeur(sc, 1, 200, 2_000); len(rec.Ammo) != 0 {
			t.Fatalf("chargeur 200 publie sous une arme ordinaire : %+v", rec.Ammo)
		}
		if sc.st.MagOutOfEnvelope != 1 {
			t.Fatalf("stats %+v, attendu MagOutOfEnvelope=1", sc.st)
		}
	})
	t.Run("avant la naissance, arme inconnue : depassement", func(t *testing.T) {
		sc := &invDeltaScanner{armes: armesDeTest()}
		if rec := lectureDeChargeur(sc, 0, 250, 500); len(rec.Ammo) != 0 {
			t.Fatalf("chargeur 250 publie sans arme connue : %+v", rec.Ammo)
		}
		if sc.st.MagOutOfEnvelope != 1 {
			t.Fatalf("stats %+v, attendu MagOutOfEnvelope=1", sc.st)
		}
	})
	t.Run("sans armes ecrites : l'enveloppe seule", func(t *testing.T) {
		sc := &invDeltaScanner{}
		if rec := lectureDeChargeur(sc, 0, 250, 2_000); len(rec.Ammo) != 0 {
			t.Fatalf("chargeur 250 publie sans armes : %+v", rec.Ammo)
		}
	})
}

// TestUnFilmAuRayonPleinGardeSonCanal : un film dont tous les chargeurs au-dela de l'enveloppe sont ceux d'un Rayon de Sentinelle
// garde son canal des munitions ; le meme film, dont les memes lectures tombent sur une arme ordinaire, le perd en bloc (une
// marche qui a derive).
func TestUnFilmAuRayonPleinGardeSonCanal(t *testing.T) {
	for _, c := range []struct {
		nom    string
		k      int
		refuse bool
	}{{"lectures sous le Rayon", 0, false}, {"lectures sous une arme ordinaire", 1, true}} {
		t.Run(c.nom, func(t *testing.T) {
			sc := &invDeltaScanner{armes: armesDeTest()}
			for i := range invDeltaAmmoMinSample {
				mag := uint32(30)
				if i%2 == 0 {
					mag = 250 - uint32(i%100) //nolint:gosec // 0..99
				}
				if rec := lectureDeChargeur(sc, c.k, mag, uint64(2_000+i)); len(rec.Ammo) > 0 { //nolint:gosec // i >= 0
					sc.out = append(sc.out, rec)
				}
			}
			sc.refuseAmmoIfContaminated()
			if sc.st.AmmoRefused != c.refuse {
				t.Fatalf("canal refuse = %v, attendu %v (stats %+v)", sc.st.AmmoRefused, c.refuse, sc.st)
			}
		})
	}
}

// TestLesArmesDesEmplacementsSuiventLeFilm fige la lecture de l'arme d'un emplacement : le dernier etat ecrit a l'instant ou
// avant (naissance, changement d'arme, image-cle admise), remis a zero par la creation d'un corps sur le slot.
func TestLesArmesDesEmplacementsSuiventLeFilm(t *testing.T) {
	a := NouvellesArmesDesEmplacements(
		[]BipedCreation{{Slot: 7, Generation: 1, TimestampUS: 100}, {Slot: 7, Generation: 2, TimestampUS: 900}},
		[]types.BirthLoadout{{TimestampUS: 100, Slot: 7, Weapons: []types.BirthWeapon{{Emplacement: 0, Family: 0x11}}}},
		[]types.HeldWeaponChange{{TimestampUS: 300, Slot: 7, Emplacement: 0, Family: 0x22}},
		[]types.KeyframeLoadout{
			{TimestampUS: 500, Slot: 7, Families: []uint32{0x33, 0x44}, Emplacements: []int{0, 1}},
			{TimestampUS: 600, Slot: 7, Families: []uint32{0x55}}, // fenetre de bits : ne situe pas ses familles
		})
	for _, c := range []struct {
		emp  int
		us   uint64
		fam  uint32
		lue  bool
		quoi string
	}{
		{0, 50, 0, false, "avant toute ecriture"},
		{0, 100, 0x11, true, "a la naissance"},
		{0, 299, 0x11, true, "avant le changement"},
		{0, 300, 0x22, true, "au changement"},
		{1, 300, 0, false, "emplacement jamais ecrit"},
		{0, 700, 0x33, true, "image-cle admise"},
		{1, 700, 0x44, true, "image-cle admise, second emplacement"},
		{0, 900, 0, false, "nouveau corps sans dotation"},
	} {
		fam, lue := a.A(7, c.emp, c.us)
		if fam != c.fam || lue != c.lue {
			t.Errorf("%s : emplacement %d a %d us = (%#x, %v), attendu (%#x, %v)", c.quoi, c.emp, c.us, fam, lue, c.fam, c.lue)
		}
	}
	var rien *ArmesDesEmplacements
	if _, lue := rien.A(7, 0, 300); lue {
		t.Error("sans armes ecrites, aucune arme ne se lit")
	}
}
