package filmshell

import "testing"

// NOTE F12 : GetTiming (et la table WeaponTiming*) sont RELOCALISABLES vers
// la brique film au chantier K (F12). Ce test suit la fonction —
// déplacer avec elle le cas échéant.

func TestGetTiming_KnownReturnsTableEntry(t *testing.T) {
	// Cherche une arme dont le timing DIFFÈRE du défaut : garantit que la table
	// est réellement consultée (pas un fallback silencieux sur defaultTiming).
	var id uint64
	var want WeaponTiming
	found := false
	for wid, tm := range weaponTimingByID {
		if tm != defaultTiming {
			id, want, found = wid, tm, true
			break
		}
	}
	if !found {
		t.Fatal("weaponTimingByID ne contient aucune arme au timing != défaut (table vide ?)")
	}
	if got := GetTiming(id); got != want {
		t.Errorf("GetTiming(%d) = %+v, want %+v (table)", id, got, want)
	}
}

func TestGetTiming_UnknownReturnsDefault(t *testing.T) {
	const improbableID uint64 = 0xFFFFFFFFFFFFFFFF
	if got := GetTiming(improbableID); got != defaultTiming {
		t.Errorf("GetTiming(inconnu) = %+v, want defaultTiming %+v", got, defaultTiming)
	}
}

// Le Stalker Rifle a deux familles d'identifiant : la seconde est nommee, fusionnee vers la premiere et minutee comme
// elle. Sans son entree, l'arme tirait sous un identifiant inconnu du catalogue.
func TestStalkerRifleSecondeFamille(t *testing.T) {
	const premiere, seconde uint64 = 0xdaf193c742c9679f, 0xadb7822542c9679f
	nom, ok := NomDArme(seconde)
	if !ok || nom != "Stalker Rifle (standard)" {
		t.Fatalf("NomDArme(seconde) = %q, %v ; attendu %q", nom, ok, "Stalker Rifle (standard)")
	}
	if canon, ok := NomCanonique(nom); !ok || canon != "Stalker Rifle" {
		t.Errorf("NomCanonique(%q) = %q, %v ; attendu Stalker Rifle", nom, canon, ok)
	}
	if canon, ok := IDCanonique(seconde); !ok || canon != premiere {
		t.Errorf("IDCanonique(seconde) = %#x, %v ; attendu %#x", canon, ok, premiere)
	}
	if !EstUneArme(seconde) || !EstOctetsDArme(BytesFromID(seconde)) {
		t.Error("la seconde famille n'est pas reconnue comme arme")
	}
	if GetTiming(seconde) != GetTiming(premiere) || GetTiming(seconde) == defaultTiming {
		t.Errorf("minutage de la seconde famille %+v, de la premiere %+v", GetTiming(seconde), GetTiming(premiere))
	}
}
