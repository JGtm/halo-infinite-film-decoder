package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// TestMesureProjectile : impact, detonation et surcombinaison au meme instant sur la meme victime = une touche sans arcs comme avec
// arcs, trois par effet ; un arc sur une autre victime compte avec arcs et par effet, pas sans arcs ; le degat continu ne compte
// jamais ; une arme hors de la mesure garde la regle actuelle.
func TestMesureProjectile(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(0, 1, secondes(1.0), armeDisrupteur)}
	degats := []grammar.DegatLu{
		degatDeTest(secondes(1.2), effetDisrupteurD, 0, 5),
		degatDeTest(secondes(1.2), 0xeea85c26, 0, 5),  // detonation du meme projectile
		degatDeTest(secondes(1.2), 0xd1e01803, 0, 5),  // surcombinaison declenchee par ce coup
		degatDeTest(secondes(1.45), 0xffebe84e, 0, 6), // arc sur une autre victime
		degatDeObjet(secondes(1.5), effetDegatContinu, 5, 99),
		degatDeObjet(secondes(1.6), effetDegatContinu, 5, 99),
	}
	stats := []ShotStat{{XUID: xuidA, Sufficient: true, Weapons: []WeaponStat{
		{Weapon: "0x84BD29ED42C9679F", Shots: 1, Hits: 2.5},
	}}}
	l, ok := mesureDeTest(fire, degats, stats)[xuidA+"/84bd29ed"]
	if !ok {
		t.Fatal("pas de ligne du Disrupteur")
	}
	if !l.ProjetApplique || l.TouchesProjetSansArcs != 1 || l.TouchesProjetAvecArcs != 2 || l.TouchesProjetParEffet != 4 {
		t.Errorf("Disrupteur : applique %v, sans arcs %v (1), avec arcs %v (2), par effet %v (4)", l.ProjetApplique,
			l.TouchesProjetSansArcs, l.TouchesProjetAvecArcs, l.TouchesProjetParEffet)
	}
	ma := mesureDeTest(nil, []grammar.DegatLu{degatDeTest(secondes(1.0), effetMA40, 0, 5)},
		[]ShotStat{{XUID: xuidA, Weapons: []WeaponStat{{Weapon: "0x48C19D2D00000000", Shots: 3, Hits: 7}}}})[xuidA+"/48c19d2d"]
	if ma.ProjetApplique || ma.TouchesProjetSansArcs != 7 || ma.TouchesProjetAvecArcs != 7 || ma.TouchesProjetParEffet != 7 {
		t.Errorf("MA40 : la regle actuelle (7) attendue, lu applique %v, %v / %v / %v", ma.ProjetApplique, ma.TouchesProjetSansArcs,
			ma.TouchesProjetAvecArcs, ma.TouchesProjetParEffet)
	}
}
