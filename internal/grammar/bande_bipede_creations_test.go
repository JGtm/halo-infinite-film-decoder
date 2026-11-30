package grammar

// bande_bipede_creations_test.go : la prolongation de la bande des slots bipedes par les creations lues.

import (
	"errors"
	"testing"
)

// balayageDeTest rend un balayage qui accepte les creations des slots `ecrits` quand la bande
// qu'on lui passe les contient : une creation hors bande n'est pas lue, comme en production.
func balayageDeTest(ecrits ...uint32) func(SlotBand) ([]BipedCreation, error) {
	return func(b SlotBand) ([]BipedCreation, error) {
		var out []BipedCreation
		for _, s := range ecrits {
			if b.Has(s) {
				out = append(out, BipedCreation{Slot: s})
			}
		}
		return out, nil
	}
}

func TestProlongerLaBande_UneCreationAuDelaDuMaximumEtendLaBandeJusquaElle(t *testing.T) {
	base := bandeDeTest(512, 513, 514)
	got := prolongerLaBande(base, balayageDeTest(514, 517))
	for _, s := range []uint32{512, 513, 514, 515, 516, 517} {
		if !got.Has(s) {
			t.Errorf("slot %d absent de la bande prolongee", s)
		}
	}
	if got.Has(518) || got.Count() != 6 {
		t.Errorf("la bande depasse la derniere creation lue : count=%d, a 518=%v", got.Count(), got.Has(518))
	}
}

func TestProlongerLaBande_SansCreationAuDela_LaBandeNeBouge_Pas(t *testing.T) {
	base := bandeDeTest(512, 513, 514)
	got := prolongerLaBande(base, balayageDeTest(512, 514))
	if got.Count() != 3 || got.Has(515) {
		t.Fatalf("la bande a bouge sans creation au-dela : count=%d", got.Count())
	}
}

func TestProlongerLaBande_UneCreationHorsDeLaFenetreNEstPasLue(t *testing.T) {
	base := bandeDeTest(512, 513)
	got := prolongerLaBande(base, balayageDeTest(513+bipedBandeFenetreCreations+1))
	if got.Count() != 2 {
		t.Fatalf("une creation au-dela de la fenetre a etendu la bande : count=%d", got.Count())
	}
}

func TestProlongerLaBande_UneErreurDeBalayageLaisseLaBande(t *testing.T) {
	base := bandeDeTest(512, 513)
	got := prolongerLaBande(base, func(SlotBand) ([]BipedCreation, error) { return nil, errors.New("illisible") })
	if got.Count() != 2 {
		t.Fatalf("la bande a change malgre l'erreur : count=%d", got.Count())
	}
}

func TestProlongerLaBande_BandeVideInchangee(t *testing.T) {
	if got := prolongerLaBande(SlotBand{}, balayageDeTest(512)); got.Count() != 0 {
		t.Fatalf("une bande vide s'est remplie : count=%d", got.Count())
	}
}
