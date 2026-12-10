package killsource

import "testing"

// tag_faible_admis_test.go — sous 0x10000, la source de la victime au paquet et le temps 3b
// n'admettent que les tags justifies : `0000005f`, et les classes ARME et GRENADE du catalogue. Un tag
// faible de classe DEGAT_GLOBAL ou INCONNU (autre que `0000005f`) est refuse sur les deux chemins.
//
// Mutations qui rougissent : remplacer [tagAdmisAuPaquet] par `isCatalogued` seul (les deux refus
// publient), ou le faire rendre faux pour un tag faible (les deux admissions ne publient plus).

func TestTagFaibleAdmis_ParChemin(t *testing.T) {
	const (
		inconnuJustifie = 0x0000005f // INCONNU, justifie
		arme            = 0x0000d57e // ARME
		grenade         = 0x0000d627 // GRENADE
		degatGlobal     = 0x00000027 // DEGAT_GLOBAL
		inconnuAutre    = 0x0000b2a5 // INCONNU, non justifie
	)
	for _, tag := range []uint32{inconnuJustifie, arme, grenade, degatGlobal, inconnuAutre} {
		if !isCatalogued(tag) {
			t.Fatalf("temoin sans valeur : %08x n est pas au catalogue", tag)
		}
	}
	for _, cas := range []struct {
		tag     uint32
		admis   bool
		libelle string
	}{
		{inconnuJustifie, true, "INCONNU justifie"},
		{arme, true, "ARME faible"},
		{grenade, true, "GRENADE faible"},
		{degatGlobal, false, "DEGAT_GLOBAL faible"},
		{inconnuAutre, false, "INCONNU faible non justifie"},
	} {
		t.Run(cas.libelle, func(t *testing.T) {
			// Chemin 1 : source de la victime (victime == tueur), au paquet de la ligne du fil.
			soi := candidate{chunk: 1, pidx: 5, bit: 10, ms: 1000, victim: 1, killer: 1, tag: cas.tag}
			if _, ok := passeAutreSource(t, []candidate{soi}, ligneDuFeed()).byTime[1000]; ok != cas.admis {
				t.Errorf("source de la victime : publiee = %v ; attendu %v", ok, cas.admis)
			}
			// Chemin 2 : temps 3b, la source est un tiers.
			tiers := candidate{chunk: 1, pidx: 5, bit: 10, ms: 1000, victim: 1, killer: 2, tag: cas.tag}
			if _, ok := passeAutreSource(t, []candidate{tiers}, ligneDuFeed()).byTime[1000]; ok != cas.admis {
				t.Errorf("temps 3b : publiee = %v ; attendu %v", ok, cas.admis)
			}
		})
	}
}
