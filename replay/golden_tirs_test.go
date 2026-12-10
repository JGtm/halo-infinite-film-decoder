package replay

import "testing"

// TestShotsCoverageEveryRecordIsAShot : LE CHIFFRE CENTRAL DU CHANTIER.
//
// 605 tirs publies sur 605 disponibles. Le denominateur compte autant que le numerateur : publier
// 605 sans dire 605 laisserait croire a l exhaustivite sans le montrer. Le rapport, la ventilation
// des rejets (tous a zero) et la ventilation des sources de position sont verifies ensemble.
// (589/605 jusqu au schema 151 : 16 enregistrements etaient rejetes sous noSlot ; 504/519 jusqu au
// 2026-11-22, 483/519 jusqu au lot 1.0 du 2026-09-14.) Depuis la reprise 7, un enregistrement de tir
// est toujours un tir : ce que les portes ne placent pas, le remplissage le place et le dit.
func TestShotsCoverageEveryRecordIsAShot(t *testing.T) {
	doc := buildGolden(t)
	c := doc.Coverage.Shots
	if c.Attached != wantShotsAttached || c.Available != wantShotsAvailable {
		t.Errorf("tirs : %d/%d, attendu %d/%d — le rattachement des tirs a bouge",
			c.Attached, c.Available, wantShotsAttached, wantShotsAvailable)
	}
	if !c.Balanced() {
		t.Errorf("tirs : %d rattaches + %d sansSlot + %d ambigus + %d horsFenetre + %d nonPublies "+
			"!= %d disponibles — un chemin de rejet ne compte plus",
			c.Attached, c.NoSlot, c.Ambiguous, c.OutOfWindow, c.Unpublished, c.Available)
	}
	if c.NoSlot+c.Ambiguous+c.OutOfWindow+c.Unpublished != 0 {
		t.Errorf("rejets %+v : plus aucun tir n est ecarte", c)
	}
	if doc.Coverage.Verdict["shots"] != VerdictNominal {
		t.Errorf("verdict des tirs : %q, attendu %q", doc.Coverage.Verdict["shots"], VerdictNominal)
	}
	if len(doc.Shots) != wantShotsAttached {
		t.Errorf("%d tirs publies pour %d rattaches : un tir publie n est pas compte, ou l inverse",
			len(doc.Shots), c.Attached)
	}
	p := c.Position
	if p == nil {
		t.Fatal("coverage.shots.position absente")
	}
	if p.Total() != wantShotsAttached {
		t.Errorf("sources de position %+v : somme %d, attendu %d tirs publies", *p, p.Total(), wantShotsAttached)
	}
	if got := p.Total() - p.Sample; got != wantShotsFilled {
		t.Errorf("%d tirs places par le remplissage ou la tenue, attendu %d (%+v)", got, wantShotsFilled, *p)
	}
	if p.LastKnown != 0 || p.None != 0 {
		t.Errorf("sources %+v : ce film ne devrait avoir ni tir en derniere position connue ni tir sans position", *p)
	}
}
