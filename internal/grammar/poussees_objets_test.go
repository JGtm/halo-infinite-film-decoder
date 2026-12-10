package grammar

// poussees_objets_test.go — un 105 sans 104 de même référence 0 après lui dans sa liste est la poussée
// d'un objet et se garde ; le 105 d'un joueur n'en est pas une.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
)

func TestPousseeDObjet(t *testing.T) {
	refs := lecture.PousseeRef0 | lecture.PousseeRef1 | lecture.PousseeMotLu
	vehicule := lecture.MessageDePoussee{Genre: GenreObjetRepousse, Ref: [2]uint16{400, 3}, Gen: [2]uint8{1, 0}, Mot: 0x928b27b8, Drapeaux: refs}
	joueur105 := lecture.MessageDePoussee{Genre: GenreObjetRepousse, Ref: [2]uint16{7, 3}, Drapeaux: refs}
	joueur104 := lecture.MessageDePoussee{Genre: GenrePousseeDuJoueur, Ref: [2]uint16{7, 0}, Drapeaux: lecture.PousseeRef0}
	liste := []lecture.MessageDePoussee{vehicule, joueur105, joueur104}

	o, ok := pousseeDObjet(liste[1:], vehicule)
	if !ok || o.Object.Slot != 912 || o.Object.Gen != 1 || !o.HasAuthor || o.Author.Slot != 515 || !o.HasEffect || o.Effect != 0x928b27b8 {
		t.Fatalf("poussée de véhicule %+v ok=%v", o, ok)
	}
	if _, ok := pousseeDObjet(liste[2:], joueur105); ok {
		t.Error("le 105 d'un joueur (son 104 suit) est publié comme la poussée d'un objet")
	}
	// Un 105 qui ne nomme aucun objet s'enregistre quand même.
	if o, ok := pousseeDObjet(nil, lecture.MessageDePoussee{Genre: GenreObjetRepousse}); !ok || o.Object.Slot != 0 || o.HasAuthor || o.HasEffect {
		t.Errorf("105 nu %+v ok=%v", o, ok)
	}
}
