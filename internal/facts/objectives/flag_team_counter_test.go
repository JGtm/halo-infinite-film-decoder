package objectives

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// recVolsDrapeau est un enregistrement qui porte le compteur de vols du drapeau (24 A).
func recVolsDrapeau(ms, slot int, vols int64) types.StatRecord {
	return types.StatRecord{TimeMS: ms, Slot: slot, Comps: map[int]types.StatValue{24: {A: vols}}}
}

// TestCompteurDeDrapeauSansCeluiDeLEquipeEcarte : un compteur de joueur qu'aucune ligne d'equipe n'ecrit
// au meme instant est une fausse lecture ; elle ne masque pas non plus la vraie valeur qui la suit.
func TestCompteurDeDrapeauSansCeluiDeLEquipeEcarte(t *testing.T) {
	recs := []types.StatRecord{
		recVolsDrapeau(1000, 22, 0), recVolsDrapeau(1000, 6, 0),
		recVolsDrapeau(5000, 22, 1), // aucun vol d'equipe a cet instant
		recVolsDrapeau(9000, 22, 1), recVolsDrapeau(9000, 6, 1),
	}
	cons := &ReplisALaConsultation{}
	got := instantsParStat(NamedEventsFrom(recs, ObjectiveTypeFlag, cons), 22)[StatFlagSteals]
	if want := []int{9000}; !reflect.DeepEqual(got, want) {
		t.Errorf("vols = %v, attendu %v", got, want)
	}
	// Deux lectures du meme film comptent le rejet une fois.
	NamedEventsFrom(recs, ObjectiveTypeFlag, cons)
	if n := cons.ComptesDesReplis().CompteursDeDrapeauSansEquipe; n != 1 {
		t.Errorf("replis comptes = %d, attendu 1", n)
	}
}

// TestSansAucunCompteurDEquipeRienNEstEcarte : un film sans compteur de drapeau d'equipe n'a rien contre
// quoi verifier.
func TestSansAucunCompteurDEquipeRienNEstEcarte(t *testing.T) {
	recs := []types.StatRecord{recVolsDrapeau(1000, 22, 0), recVolsDrapeau(5000, 22, 1)}
	got := instantsParStat(NamedEventsFrom(recs, ObjectiveTypeFlag, nil), 22)[StatFlagSteals]
	if want := []int{5000}; !reflect.DeepEqual(got, want) {
		t.Errorf("vols = %v, attendu %v", got, want)
	}
}
