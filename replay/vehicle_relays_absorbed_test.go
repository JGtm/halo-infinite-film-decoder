package replay

// vehicle_relays_absorbed_test.go : UNE VIE FONDUE PAR LA FUSION DES RELAIS RESTE DESIGNEE PAR SES HANDLES.
//
// Le film nomme un vehicule par le handle (slot, generation) d'une de ses vies. La fusion des
// relais ne publie que la vie qui commence : un handle de la vie fondue ne designait donc plus
// aucun vehicule (piece montee sans porteur, collage de projectile sans cible).
//
// MUTATION : ne pas ranger la cle de la vie fondue dans `absorbed` ([mergeVehicleRelay]) - ROUGE.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

func TestFusionRelais_LesClesDesViesFonduesSontGardees(t *testing.T) {
	a := vrTrack(785, "0000254b", 100, 200, 300, 5, 5)
	b := vrTrack(791, "0000254b", 250, 400, 500, 5, 5)
	c := vrTrack(799, "0000254b", 450, 600, 700, 5, 5)
	out, _ := mergeVehicleRelays([]VehicleTrack{a, b, c})
	want := map[VehicleLifeRef]bool{{Slot: 791, Gen: 1}: true, {Slot: 799, Gen: 1}: true}
	if len(out) != 1 || len(out[0].absorbed) != len(want) {
		t.Fatalf("vies fondues = %v, attendu les cles 791 et 799", out[0].absorbed)
	}
	for _, ref := range out[0].absorbed {
		if !want[ref] {
			t.Errorf("cle inattendue %v parmi les vies fondues", ref)
		}
	}
}

func TestVehicleTracksByLife_UnHandleDeLaVieFonduePointeLaVieQuiLaPorte(t *testing.T) {
	a := vrTrack(785, "0000254b", 100, 200, 300, 5, 5)
	b := vrTrack(791, "0000254b", 250, 400, 500, 5, 5)
	autre := vrTrack(900, "00001111", 100, 200, 300, 50, 50)
	out, _ := mergeVehicleRelays([]VehicleTrack{a, b, autre})
	byLife := vehicleTracksByLife(out)
	got, ok := byLife[VehicleLifeRef{Slot: 791, Gen: 1}]
	if !ok || out[got].Slot != 785 {
		t.Fatalf("le handle de la vie fondue (791) pointe %d (trouve=%v), attendu la vie 785", got, ok)
	}
	if got, ok := byLife[VehicleLifeRef{Slot: 900, Gen: 1}]; !ok || out[got].Slot != 900 {
		t.Errorf("une vie publiee a perdu son rang : %d (trouve=%v)", got, ok)
	}
	if _, ok := byLife[VehicleLifeRef{Slot: 791, Gen: 2}]; ok {
		t.Error("une autre generation du slot fondu designe une vie")
	}
}

func TestCibleDuParent_UneVieFonduePorteLeCollageDeSonVehicule(t *testing.T) {
	a := vrTrack(785, "0000254b", 100, 200, 300, 5, 5)
	b := vrTrack(791, "0000254b", 250, 400, 500, 5, 5)
	out, _ := mergeVehicleRelays([]VehicleTrack{a, b})
	if got := cibleDuParent(types.LifeKey{Slot: 791, Gen: 1}, 350, nil, out); got != cibleVehicule {
		t.Errorf("cible du parent fondu = %v, attendu cibleVehicule", got)
	}
	if got := cibleDuParent(types.LifeKey{Slot: 791, Gen: 1}, 600, nil, out); got != cibleNonResolue {
		t.Errorf("hors de la fenetre du vehicule : cible = %v, attendu cibleNonResolue", got)
	}
	if got := cibleDuParent(types.LifeKey{Slot: 791, Gen: 2}, 350, nil, out); got != cibleNonResolue {
		t.Errorf("autre generation : cible = %v, attendu cibleNonResolue", got)
	}
}

func TestCadreDesCollages_UnVehiculeCreeSansViePubliee(t *testing.T) {
	cadre := cadreDesCollages{
		vehicules: []VehicleTrack{vrTrack(785, "0000254b", 100, 200, 300, 5, 5)},
		crees:     vehiculesCrees([]types.EquipmentCreation{{Slot: 853, Gen: 1}}),
	}
	if got := cadre.cibleDe(types.LifeKey{Slot: 853, Gen: 1}, 150); got != cibleVehiculeNonPublie {
		t.Errorf("vehicule cree non publie : cible = %v, attendu cibleVehiculeNonPublie", got)
	}
	if got := cadre.cibleDe(types.LifeKey{Slot: 785, Gen: 1}, 150); got != cibleVehicule {
		t.Errorf("vehicule publie : cible = %v, attendu cibleVehicule", got)
	}
	if got := cadre.cibleDe(types.LifeKey{Slot: 1100, Gen: 1}, 150); got != cibleNonResolue {
		t.Errorf("objet inconnu : cible = %v, attendu cibleNonResolue", got)
	}
	var cov ProjectileAttachCoverage
	cov.compterLaCible(cibleVehiculeNonPublie)
	if cov.Unresolved != 1 || cov.VehicleUnpublished != 1 {
		t.Errorf("compteurs = unresolved %d, vehicleUnpublished %d, attendu 1 et 1", cov.Unresolved, cov.VehicleUnpublished)
	}
}
