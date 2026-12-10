package replay

// lives_unites_test.go — LE TIR DU MEME CORPS CONTREDIT LA COUPURE D'UN TROU (lives_unites.go).
//
// Mutations qui font rougir : ne pas exiger que les générations informent ; comparer le slot sans la
// génération ; ne pas compter la coupure contredite ; relâcher la marge de fin (frame de la vie suivante).

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

func tirDeUnite(t uint64, slot, gen uint32) FireEventRef {
	return FireEventRef{FilmIndex: 1, TimestampUS: t, Unit: grammar.UnitRef{Present: true, Slot: slot, Gen: gen}}
}

// creationsDeTest : le corps du slot 100 est créé avant son premier séjour ; `informatives` ajoute un autre
// slot qui porte deux générations.
func creationsDeTest(informatives bool) []grammar.BipedCreation {
	out := []grammar.BipedCreation{{Slot: 100, Generation: 1, TimestampUS: 500_000}}
	if informatives {
		out = append(out, grammar.BipedCreation{Slot: 200, Generation: 1, TimestampUS: 600_000},
			grammar.BipedCreation{Slot: 200, Generation: 2, TimestampUS: 9_000_000})
	}
	return out
}

func faitsSansMortAvecTirs(fb *fallback.Compteur, informatives bool, tirs ...FireEventRef) (faitsQuiBornentUneVie, *int) {
	n := 0
	return faitsQuiBornentUneVie{
		unites:      nouvellesUnitesDesTirs(creationsDeTest(informatives), tirs),
		contredites: &n,
		fb:          fb,
	}, &n
}

func TestUnTirDuMemeCorpsDansLeTrouEvitelaCoupure(t *testing.T) {
	fb := fallback.NouveauCompteur()
	in, n := faitsSansMortAvecTirs(fb, true, tirDeUnite(trouDebutUS+2_000_000, 100, 1))
	got := decouperAuxFaitsEcrits(deuxSejoursDUnCorps(), in)
	if len(got) != 1 || *n != 1 {
		t.Fatalf("%d vie(s), %d coupure(s) contredite(s) : attendu 1 vie et 1 contredite", len(got), *n)
	}
	if fb.Compte(fallback.NomVieCoupeeAuTrouDeReplication) != 0 {
		t.Error("le repli ne se declenche pas quand un tir contredit la coupure")
	}
}

func TestSurUnFilmDeGenerationsConstantesLeTirNeContreditRien(t *testing.T) {
	fb := fallback.NouveauCompteur()
	in, n := faitsSansMortAvecTirs(fb, false, tirDeUnite(trouDebutUS+2_000_000, 100, 1))
	got := decouperAuxFaitsEcrits(deuxSejoursDUnCorps(), in)
	if len(got) != 2 || *n != 0 || fb.Compte(fallback.NomVieCoupeeAuTrouDeReplication) != 1 {
		t.Fatalf("%d vie(s), %d contredite(s) : attendu 2 vies, 0 contredite, repli compte", len(got), *n)
	}
}

func TestUnTirDUneAutreGenerationNeContreditPasLaCoupure(t *testing.T) {
	fb := fallback.NouveauCompteur()
	in, n := faitsSansMortAvecTirs(fb, true, tirDeUnite(trouDebutUS+2_000_000, 100, 2))
	got := decouperAuxFaitsEcrits(deuxSejoursDUnCorps(), in)
	if len(got) != 2 || *n != 0 {
		t.Fatalf("%d vie(s), %d contredite(s) : attendu 2 vies, 0 contredite", len(got), *n)
	}
}

// Après le dernier point, un tir du même corps allonge la fin de la vie jusqu'à lui ; la marge est celle de la
// mort écrite (avant la vie suivante, dans le film), et un film aux générations constantes n'allonge rien.
func TestUnTirDuMemeCorpsAllongeLaFinDeLaVie(t *testing.T) {
	cible := tirDeUnite(1_000_000+30*100_000, 100, 1)
	autre := tirDeUnite(1_000_000+40*100_000, 100, 2)
	l := lifeSpan{slot: 100, from: 1_000_000, to: 1_000_000 + 10*100_000, cause: CauseVieFinFilm}
	cloture := func(informatives bool, tirs ...FireEventRef) clotureParMort {
		c := clotureParMort{origin: 1_000_000, step: 100_000, frames: 100}
		return c.avecLesTirs(creationsDeTest(informatives), tirs)
	}
	if f, motif := cloture(true, cible, autre).fin(l, 10); f != 30 || motif != finParTir {
		t.Errorf("fin %d (%v), attendu 30 par le tir du corps (celui d'une autre génération est ignoré)", f, motif)
	}
	if f, _ := cloture(false, cible).fin(l, 10); f != 10 {
		t.Errorf("fin %d, attendu 10 : les générations ne varient pas, le tir ne prouve rien", f)
	}
	hors := cloture(true, tirDeUnite(1_000_000+200*100_000, 100, 1))
	if f, _ := hors.fin(l, 10); f != 10 {
		t.Errorf("fin %d, attendu 10 : un tir hors du film ne prolonge pas", f)
	}
	suivante := cloture(true, cible)
	suivante.debutsParSlot = map[uint32][]int64{100: {1_000_000, 1_000_000 + 20*100_000}}
	if f, _ := suivante.fin(l, 10); f != 10 {
		t.Errorf("fin %d, attendu 10 : le tir tombe apres l'ouverture de la vie suivante", f)
	}
}
