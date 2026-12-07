package replay

import (
	"maps"
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Effets des tests : une grenade et un effet d'arme (hors de la table de nom d'arme, avec une arme dans les tirs).
const (
	effetGrenadeCible = 0xff768294
	armeDuTir         = 0x2b1824d542c9679f
)

// TestLesDegatsSurUneCibleHorsPiste : un message dont l'unité blessée n'a pas de piste de joueur ni de bot est publié dans
// `offUnitDamage`, avec le type de la cible : `vehicle` quand une vie de véhicule publiée tient cette unité à cet instant (même
// slot, même génération, dans ses bornes), `object` sinon. Les messages sur un joueur ou un bot n'y sont pas. Un instant hors de
// l'axe se compte sans ligne. L'arme (`w`) se pose sur un effet d'arme seulement.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : publier un message sur un joueur ou un bot ; ignorer la génération de l'unité ; ne pas
// borner le véhicule à sa vie ; poser une arme sur une grenade ; omettre `by` d'un responsable qui a une piste ; poser le slot sans
// le décalage de 512 ; ne pas compter l'instant hors de l'axe.
func TestLesDegatsSurUneCibleHorsPiste(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	pistes := []Track{pisteDeLaTouche(4, xuidA, 0, finDesActions-1), pisteDeLaTouche(9, "", 0, finDesActions-1), pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	vehicules := []VehicleTrack{{Slot: 40 + 512, Gen: 2, T0: 10, T1Max: 60, Part: "turret"}}
	avec := func(d grammar.DegatLu, gen uint8, responsable uint16) grammar.DegatLu {
		d.GenVictime, d.AResponsable, d.Responsable = gen, true, responsable
		return d
	}
	msgs := []grammar.DegatLu{
		avec(degatDeTest(instantDeLaFrame(20), effetBandit, 0, 40), 2, 4),                // sur le véhicule, A l'a visé : arme d'effet
		degatDeTest(instantDeLaFrame(21), effetGrenadeCible, 0, 40),                      // grenade sur le véhicule (même génération 0 : un autre véhicule)
		avec(degatDeTest(instantDeLaFrame(22), effetVehicule, 0, 40), 2, 4),              // sur le véhicule, effet de véhicule : dernier tir
		avec(degatDeTest(instantDeLaFrame(70), effetVehicule, 0, 40), 2, 4),              // le véhicule a disparu à la frame 60 : un objet
		degatDeTest(instantDeLaFrame(30), effetVehicule, 0, 77),                          // un objet
		degatDeTest(instantDeLaFrame(31), effetVehicule, 0, 5),                           // sur un joueur : pas ici
		degatDeTest(instantDeLaFrame(32), effetVehicule, 0, 9),                           // sur un bot : pas ici
		degatDeTest(origineDesActions+finDesActions*pasDesActions, effetVehicule, 0, 77), // hors de l'axe
		{TS: instantDeLaFrame(33), Tag: effetVehicule, Joueur: 0, ATag: true},            // sans unité blessée : rien
	}
	fire := []grammar.FireEvent{tirDeTest(0, 1, origineDesActions-1_000_000, armeDuTir)}
	_, _, _, got, cov := buildHits(HitInput{Read: true, Messages: msgs, Vehicles: vehicules}, fire, rosterDesActions(), pistes, axe)
	want := []OffUnitDamage{
		{T: 20, Attacker: xuidA, Effect: "f3c1f9a8", Weapon: "0x6ACDC44D42C9679F", Target: TargetVehicle, Slot: 552, Gen: 2, By: 516,
			Vehicle: &VehicleLifeRef{Slot: 552, Gen: 2}, Part: "turret"},
		{T: 21, Attacker: xuidA, Effect: "ff768294", Target: TargetObject, Slot: 552},
		{T: 22, Attacker: xuidA, Effect: "0000563f", Weapon: "0x2B1824D542C9679F", Target: TargetVehicle, Slot: 552, Gen: 2, By: 516,
			Vehicle: &VehicleLifeRef{Slot: 552, Gen: 2}, Part: "turret"},
		{T: 30, Attacker: xuidA, Effect: "0000563f", Weapon: "0x2B1824D542C9679F", Target: TargetObject, Slot: 589},
		{T: 70, Attacker: xuidA, Effect: "0000563f", Target: TargetObject, Slot: 552, Gen: 2, By: 516},
	}
	if !slices.EqualFunc(got, want, egalOffUnit) {
		t.Errorf("lignes %+v, attendu %+v", got, want)
	}
	if cov.OffUnitVehicle != 2 || cov.OffUnitObject != 4 || cov.OffUnitPublished != 5 || cov.OffUnitOutOfAxis != 1 {
		t.Errorf("compteurs véhicule %d objet %d posées %d hors axe %d, attendu 2, 4, 5, 1", cov.OffUnitVehicle, cov.OffUnitObject, cov.OffUnitPublished, cov.OffUnitOutOfAxis)
	}
	if cov.OffUnitVehicle+cov.OffUnitObject != cov.OffUnitPublished+cov.OffUnitOutOfAxis {
		t.Error("véhicule + objet ne partagent pas les messages lus")
	}
	// Les messages sur un joueur ou un bot ne changent pas : les compteurs historiques de `damages` ne voient pas ces cibles.
	if cov.DamagesOffUnit != 0 {
		t.Errorf("damagesOffUnit = %d : les messages à zéro point n'y entrent pas", cov.DamagesOffUnit)
	}
}

func egalOffUnit(a, b OffUnitDamage) bool {
	va, vb := a.Vehicle, b.Vehicle
	a.Vehicle, b.Vehicle = nil, nil
	return a == b && (va == nil) == (vb == nil) && (va == nil || *va == *vb)
}

// TestLaNatureDUnObjetTouche : une cible `object` prend la famille, le type et, pour une arme au sol connue, le nom de la DERNIERE creation de sa cle
// (slot, generation) a l instant du message ou avant ; une creation posterieure au message, une autre generation ou aucune creation ne donnent rien
// (compte a part) ; un type non lu donne la famille seule. Une cible `vehicle` ne porte pas de nature. Les compteurs partagent les cibles objet.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : prendre la premiere creation de la cle ou la derniere sans borne d instant ; ignorer la generation ;
// poser le nom d une famille autre que l arme au sol ; poser la nature d un vehicule ; ne pas compter l objet sans creation.
func TestLaNatureDUnObjetTouche(t *testing.T) {
	const tagArme, nomArme = uint32(0x841ac5e5), "Gravity Hammer"
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	pistes := []Track{pisteDeLaTouche(4, xuidA, 0, finDesActions-1)}
	vehicules := []VehicleTrack{{Slot: 40 + 512, Gen: 0, T0: 10, T1Max: 60}}
	objets := []types.ObjectCreation{
		{TimestampUS: instantDeLaFrame(5), Life: types.LifeKey{Slot: 589, Gen: 0}, Archetype: grammar.GroundWeaponTypeIndex, Tag: 0x11111111, HasTag: true},
		{TimestampUS: instantDeLaFrame(25), Life: types.LifeKey{Slot: 589, Gen: 0}, Archetype: grammar.GroundWeaponTypeIndex, Tag: tagArme, HasTag: true},
		{TimestampUS: instantDeLaFrame(80), Life: types.LifeKey{Slot: 589, Gen: 0}, Archetype: 38, Tag: 0x22222222, HasTag: true},
		{TimestampUS: instantDeLaFrame(5), Life: types.LifeKey{Slot: 590, Gen: 1}, Archetype: 38, Tag: 0x50dd8126, HasTag: true},
		{TimestampUS: instantDeLaFrame(5), Life: types.LifeKey{Slot: 591, Gen: 0}, Archetype: grammar.EquipmentTypeIndex},
		{TimestampUS: instantDeLaFrame(5), Life: types.LifeKey{Slot: 552, Gen: 0}, Archetype: 38, Tag: 0x33333333, HasTag: true},
	}
	cible := func(frame int, unite uint16, gen uint8) grammar.DegatLu {
		d := degatDeTest(instantDeLaFrame(frame), effetVehicule, 0, unite)
		d.GenVictime = gen
		return d
	}
	msgs := []grammar.DegatLu{
		cible(10, 77, 0), // cle (589, 0) : seule la premiere creation precede
		cible(30, 77, 0), // cle (589, 0) : la derniere creation avant le message, une arme au sol connue
		cible(90, 77, 0), // cle (589, 0) : la creation de la frame 80 precede
		cible(30, 78, 1), // cle (590, 1) : une famille inconnue, un type
		cible(30, 78, 0), // cle (590, 0) : une autre generation, aucune creation
		cible(30, 79, 0), // cle (591, 0) : un equipement dont le type n est pas lu
		cible(3, 77, 0),  // cle (589, 0) : aucune creation encore
		cible(30, 40, 0), // le vehicule publie : cible vehicule, aucune nature
	}
	_, _, _, got, cov := buildHits(HitInput{Read: true, Messages: msgs, Vehicles: vehicules, Objects: objets,
		ObjectStats: types.ObjectCreationStats{Scanned: true, Read: 6, Desynced: 2}}, nil, rosterDesActions(), pistes, axe)
	nature := func(l OffUnitDamage) [4]string { return [4]string{l.Target, l.ObjectKind, l.ObjectTag, l.ObjectName} }
	want := map[int][4]string{
		10: {TargetObject, ObjectKindGroundWeapon, "11111111", ""},
		90: {TargetObject, ObjectKindOther, "22222222", ""},
		3:  {TargetObject, "", "", ""},
		31: {},
	}
	_ = want
	var natures [][4]string
	for _, l := range got {
		natures = append(natures, nature(l))
	}
	attendu := [][4]string{
		{TargetObject, "", "", ""},                                               // frame 3
		{TargetObject, ObjectKindGroundWeapon, "11111111", ""},                   // frame 10
		{TargetVehicle, "", "", ""},                                              // frame 30, le vehicule
		{TargetObject, ObjectKindGroundWeapon, formaterLEffet(tagArme), nomArme}, // frame 30, cle (589, 0)
		{TargetObject, ObjectKindOther, "50dd8126", ""},                          // frame 30, cle (590, 1)
		{TargetObject, "", "", ""},                                               // frame 30, cle (590, 0)
		{TargetObject, ObjectKindEquipment, "", ""},                              // frame 30, cle (591, 0)
		{TargetObject, ObjectKindOther, "22222222", ""},                          // frame 90
	}
	if !slices.Equal(natures, attendu) {
		t.Errorf("natures %q, attendu %q", natures, attendu)
	}
	if cov.OffUnitObject != 7 || cov.OffUnitObjectNoCreation != 2 || cov.OffUnitObjectKinded != 5 || cov.OffUnitObjectTagged != 4 || cov.OffUnitObjectNamed != 1 {
		t.Errorf("compteurs objet %d sans creation %d famille %d type %d nom %d, attendu 7, 2, 5, 4, 1", cov.OffUnitObject,
			cov.OffUnitObjectNoCreation, cov.OffUnitObjectKinded, cov.OffUnitObjectTagged, cov.OffUnitObjectNamed)
	}
	if cov.ObjectCreations != 6 || cov.ObjectCreationsDesynced != 2 {
		t.Errorf("creations lues %d desalignees %d, attendu 6 et 2", cov.ObjectCreations, cov.ObjectCreationsDesynced)
	}
}

// TestLesNomsDArmeParTagSontCanoniquesEtStables : plusieurs identifiants d arme partagent un tag (les variantes d une famille) ; le nom rangé
// est celui de la famille, et la table reconstruite est la meme a chaque fois. Le tag 841ac5e5 est celui du Gravity Hammer, dont les variantes
// (Rushdown Hammer, Diminisher of Hope) ne doivent jamais le nommer.
func TestLesNomsDArmeParTagSontCanoniquesEtStables(t *testing.T) {
	ref, partages := construireLesArmesParTag()
	for i := 0; i < 50; i++ {
		got, n := construireLesArmesParTag()
		if !maps.Equal(got, ref) || n != partages {
			t.Fatalf("passage %d : la table des noms par tag differe de la premiere (%d tags partages contre %d)", i, n, partages)
		}
	}
	if nom := ref[0x841ac5e5]; nom != "Gravity Hammer" {
		t.Errorf("tag 841ac5e5 : %q, attendu Gravity Hammer", nom)
	}
	if nom, ok := nomDeLArmeDeTag(0x841ac5e5); !ok || nom != "Gravity Hammer" {
		t.Errorf("nomDeLArmeDeTag(841ac5e5) = %q, %v", nom, ok)
	}
	t.Logf("%d tag(s) partages par plusieurs familles", partages)
}
