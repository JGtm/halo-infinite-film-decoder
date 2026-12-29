package replay

// lives_decoupe_meme_corps_test.go — un joueur nommé sans aucune mort écrite garde UNE vie à travers
// un silence de réplication quand le film écrit la création de son corps avant le trou et aucune dans
// le trou : il n'a ni mort ni corps neuf, il est immobile.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// faitsSansMortDuJoueur : le corps du slot 100 est créé avant sa première position, rien n'est créé
// dans le trou, et le fil ne porte que la mort d'un autre joueur.
func faitsSansMortDuJoueur(fb *fallback.Compteur) faitsQuiBornentUneVie {
	return faitsQuiBornentUneVie{
		creations: []grammar.BipedCreation{
			{Slot: 100, Generation: 1, TimestampUS: 900_000, HasIndex: true},
		},
		mortsParJoueur: map[uint64][]int64{222: {trouDebutUS + 1_000_000}},
		fb:             fb,
	}
}

func TestUnJoueurImmobileSansMortGardeSaVie(t *testing.T) {
	fb := fallback.NouveauCompteur()
	vies := decouperAuxFaitsEcrits(deuxSejoursDUnCorps(), faitsSansMortDuJoueur(fb))
	if len(vies) != 1 {
		t.Fatalf("%d vies, attendu 1 : ni mort ni corps neuf écrit dans le trou", len(vies))
	}
	if vies[0].from != 1_000_000 || vies[0].to != finFilmUS {
		t.Errorf("vie = [%d, %d], attendu [1000000, %d]", vies[0].from, vies[0].to, finFilmUS)
	}
	if n := fb.Compte(fallback.NomVieCoupeeAuTrouDeReplication); n != 0 {
		t.Errorf("repli de coupure déclenché %d fois, attendu 0", n)
	}
}

// Mêmes figures où la règle ne doit PAS s'appliquer.
func TestLaRegleDuMemeCorpsSArrete(t *testing.T) {
	cas := []struct {
		nom     string
		altérer func(vies []lifeSpan, in *faitsQuiBornentUneVie)
	}{
		{"un corps neuf est écrit dans le trou", func(_ []lifeSpan, in *faitsQuiBornentUneVie) {
			in.creations = append(in.creations, grammar.BipedCreation{Slot: 100, Generation: 2,
				TimestampUS: trouFinUS - 200_000, HasIndex: true})
		}},
		{"aucune création du corps n'est lue avant le trou", func(_ []lifeSpan, in *faitsQuiBornentUneVie) {
			in.creations = nil
		}},
		{"la vie est sans identité", func(v []lifeSpan, _ *faitsQuiBornentUneVie) { v[0].xuid, v[1].xuid = 0, 0 }},
		{"le second séjour est d'un autre joueur", func(v []lifeSpan, _ *faitsQuiBornentUneVie) { v[1].xuid = 333 }},
	}
	for _, c := range cas {
		vies, in := deuxSejoursDUnCorps(), faitsSansMortDuJoueur(fallback.NouveauCompteur())
		c.altérer(vies, &in)
		if got := decouperAuxFaitsEcrits(vies, in); len(got) != 2 {
			t.Errorf("%s : %d vies, attendu 2", c.nom, len(got))
		}
	}
}
