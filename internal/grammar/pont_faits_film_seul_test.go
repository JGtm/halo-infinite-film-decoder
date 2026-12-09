package grammar

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// TestFaitsDuFilmSeulLitLIndexSansFilDesMorts : un film encore en cours d'ecriture n'a pas encore de chunk des temps
// forts, donc pas de fil des morts ; l'appelant qui nomme tout de meme des joueurs (roster appele sans mort) obtient la
// lecture de la table d'index. Sans joueur nomme, ou sans roster, la table ne se lit pas.
// MUTATIONS — la branche retiree : indexLu faux, ROUGE ; le roster appele avec des morts inventees : ROUGE ; la table lue
// pour un roster vide : ROUGE.
func TestFaitsDuFilmSeulLitLIndexSansFilDesMorts(t *testing.T) {
	film := &source.Film{} // aucun chunk lisible : aucun fil des morts
	var morts [][]types.Death
	nomme := func(joueurs ...uint64) func([]types.Death) []uint64 {
		return func(d []types.Death) []uint64 {
			morts = append(morts, d)
			return joueurs
		}
	}

	f := LireLesFaitsDuFilmSeul(film, nomme(42))
	if len(morts) != 1 || len(morts[0]) != 0 {
		t.Fatalf("le roster doit etre appele une fois, sans mort : %v", morts)
	}
	if !f.indexLu {
		t.Error("un joueur nomme sans fil des morts : la table d'index doit etre lue")
	}
	if f := LireLesFaitsDuFilmSeul(film, nomme()); f.indexLu {
		t.Error("roster vide : la table d'index ne se lit pas")
	}
	if f := LireLesFaitsDuFilmSeul(film, nil); f.indexLu {
		t.Error("sans roster : la table d'index ne se lit pas")
	}
}
