package replay

// skull_carries_deux_lachers_test.go — un porteur qui lache le crane, le reprend en moins d'un
// trou de fermeture puis le perd dans la meme fenetre : le portage finit au lacher que PERSONNE ne
// suit d'une reprise, pas au premier de la fenetre.

import "testing"

// TestSkullDropAfterDeuxLachersDansLaFenetre : le lacher suivi d'une reprise du meme porteur avant
// le dernier tic n'est pas la fin du portage ; le lacher suivant l'est.
func TestSkullDropAfterDeuxLachersDansLaFenetre(t *testing.T) {
	// Train 1000..6000 ; lacher 3200, reprise 4500 (tics jusqu'a 6000), lacher 6200.
	drops := []int{3200, 6200}
	takes := []int{800, 4500}
	if got, ok := skullDropAfter(drops, takes, 1000, 6000, skullNoNext); !ok || got != 6200 {
		t.Errorf("lacher de fin = %d, %v ; attendu 6200 (3200 est suivi d'une reprise a 4500)", got, ok)
	}
	// Sans reprise datee apres le premier lacher, celui-ci reste la fin.
	if got, ok := skullDropAfter(drops, []int{800}, 1000, 6000, skullNoNext); !ok || got != 3200 {
		t.Errorf("sans reprise, lacher de fin = %d, %v ; attendu 3200", got, ok)
	}
	// Une reprise APRES le dernier tic ouvre un autre portage : elle ne disculpe pas le lacher.
	if got, ok := skullDropAfter([]int{6200}, []int{800, 6400}, 1000, 6000, skullNoNext); !ok || got != 6200 {
		t.Errorf("reprise posterieure au dernier tic : lacher = %d, %v ; attendu 6200", got, ok)
	}
	// Deux lachers internes, chacun repris : le dernier lacher ferme.
	if got, ok := skullDropAfter([]int{2000, 3500, 6100}, []int{900, 2600, 4000}, 1000, 6000, skullNoNext); !ok || got != 6100 {
		t.Errorf("deux lachers repris : lacher = %d, %v ; attendu 6100", got, ok)
	}
	// Tous les lachers sont repris : aucune fin datee, le repli par les tics s'applique.
	if got, ok := skullDropAfter([]int{3200}, []int{800, 4500}, 1000, 6000, skullNoNext); ok {
		t.Errorf("lacher repris retenu comme fin : %d", got)
	}
}

// TestSkullCarriesDeuxLachersFinissentAuDernier : de bout en bout, le train de tics 1000..4000 du
// porteur A (fixture) contient un lacher a 2500 repris a 3100 ; le portage finit au lacher de 4063.
func TestSkullCarriesDeuxLachersFinissentAuDernier(t *testing.T) {
	recs, deaths := skullFixture()
	scan := skullTestScan(recs, deaths)
	scan.Takes = map[string][]int{"A": {800, 3100, 8900}}
	scan.Drops = map[string][]int{"A": {2500, 4063, 9500}}
	carries, _ := buildSkullCarries(scan, matchClock{origin: 0, step: 1000, frames: 100000}, presenceInconnue())
	var a []SkullCarry
	for _, c := range carries {
		if c.XUID == "A" {
			a = append(a, c)
		}
	}
	if len(a) != 2 {
		t.Fatalf("portages de A = %d, attendu 2", len(a))
	}
	if a[0].T0 != 800 || a[0].T1 != 4063 {
		t.Errorf("premier portage de A = [%d, %d], attendu [800, 4063]", a[0].T0, a[0].T1)
	}
	if a[1].T0 != 8900 || a[1].T1 != 9500 {
		t.Errorf("second portage de A = [%d, %d], attendu [8900, 9500]", a[1].T0, a[1].T1)
	}
}
