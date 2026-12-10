package replay

// grapple_items_test.go — la traction d'un OBJET par le grappin, sur les valeurs d'un film du parc
// (un joueur accroche le fusil à choc posé sur son socle) : origine du film 3023,237009 s, frames de 33 ms.

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

const (
	itemOrigin = 3_023_237_009
	itemStep   = 33_000
)

// itemReads sont les lectures de grappin de ce tir (l'étiquette 1, le verrou du crochet, n'est pas publiée).
func itemReads() []types.GrappleRead {
	fusil := func(ts uint64, heavy bool) types.GrappleRead {
		return types.GrappleRead{Slot: 512, TimestampUS: ts, Heavy: heavy, HasTarget: true, TargetSlot: 1405, TargetGen: 1}
	}
	return []types.GrappleRead{
		fusil(3_073_104_155, false), // le tir
		fusil(3_073_254_458, true),  // l'accroche (étiquette 6)
		fusil(3_073_270_978, true),  // sa répétition
	}
}

// itemObjects sont l'objet arme que le film crée sur le socle du fusil, et un autre.
func itemObjects() []gwPickupObject {
	return []gwPickupObject{
		{Key: types.LifeKey{Slot: 1405, Gen: 1}, FamilyID: 0x1a22fee6,
			Appar: gwPadApparition{X: 16.129517, Y: -13.704956, Z: 4.4937134, TUS: 3_023_188_160}},
		{Key: types.LifeKey{Slot: 1406, Gen: 1}, FamilyID: 0x3e070217,
			Appar: gwPadApparition{X: 13.537231, Y: 1.526123, Z: 4.9362183, TUS: 3_023_188_160}},
	}
}

// itemPickups sont les ramassages natifs du porteur autour du tir : le grappin, puis le fusil.
func itemPickups() []Pickup {
	return []Pickup{
		{T: 1414, tUS: 3_069_917_894, Slot: 512, W: "273fe0eb"},
		{T: 1535, tUS: 3_073_921_763, Slot: 512, W: "1a22fee6"},
	}
}

func itemTracks() []Track { return []Track{{Slot: 512, StartFrame: 422, EndFrame: 4178}} }

// Une traction, du tir (frame 1511) au ramassage (1535), ancrée sur le socle du fusil, l'objet partant
// de l'accroche (1515).
func TestLeGrappinTireLeFusilJusquALaMain(t *testing.T) {
	cov := &GrappleCoverage{}
	lines := buildItemGrappleLines(itemReads(), itemObjects(), itemPickups(), itemOrigin, itemStep, itemTracks(), cov)
	if len(lines) != 1 {
		t.Fatalf("%d tractions, 1 attendue : %+v", len(lines), lines)
	}
	l := lines[0]
	if l.Slot != 512 || l.T0 != 1511 || l.T1 != 1535 || l.AX != 16.13 || l.AY != -13.7 || l.AZ != 4.49 {
		t.Fatalf("traction %+v : slot 512, t0 1511, t1 1535, ancre (16.13, -13.7, 4.49) attendus", l)
	}
	if l.Item == nil || *l.Item != (GrappleItem{Obj: 1405, W: "1a22fee6", TA: 1515}) {
		t.Fatalf("objet %+v : obj 1405, w 1a22fee6, ta 1515 attendus", l.Item)
	}
	want := GrappleCoverage{ItemFires: 1, ItemAttaches: 1, ItemPulls: 1}
	if *cov != want {
		t.Fatalf("couverture %+v, attendue %+v", *cov, want)
	}
}

// Une accroche que le porteur ne ramasse jamais dans la borne (ici le ramassage vient 2,6 s après) est
// comptée, pas dessinée.
func TestLeGrappinSansRamassageNEstPasDessine(t *testing.T) {
	late := []Pickup{{T: 1594, tUS: 3_073_254_458 + grapplePullCapUS + 100_000, Slot: 512, W: "1a22fee6"}}
	cov := &GrappleCoverage{}
	if lines := buildItemGrappleLines(itemReads(), itemObjects(), late, itemOrigin, itemStep, itemTracks(), cov); len(lines) != 0 {
		t.Fatalf("dessiné : %+v", lines)
	}
	if cov.ItemNoPickup != 1 || cov.ItemPulls != 0 {
		t.Fatalf("couverture %+v", *cov)
	}
}

// Un objet qui n'est pas une arme du film (un bonus, un véhicule) n'a pas d'ancre à dessiner : compté.
func TestLeGrappinSurUnObjetInconnuNEstPasDessine(t *testing.T) {
	cov := &GrappleCoverage{}
	if lines := buildItemGrappleLines(itemReads(), itemObjects()[1:], itemPickups(), itemOrigin, itemStep, itemTracks(), cov); len(lines) != 0 {
		t.Fatalf("dessiné : %+v", lines)
	}
	if cov.ItemUnresolved != 1 {
		t.Fatalf("couverture %+v", *cov)
	}
}

// La passe vers un point n'apparie jamais une lecture d'objet (aucun quantum d'ancre) : ses comptes et
// ses tractions ne bougent pas.
func TestLesTractionsVersUnPointIgnorentLesLecturesDObjet(t *testing.T) {
	lines, cov := buildGrappleLines(itemReads(), profile.MapQuantEntry{}, itemOrigin, itemStep, itemTracks())
	if len(lines) != 0 || cov.LightReads != 0 || cov.HeavyReads != 0 || cov.UnpairedFires != 0 {
		t.Fatalf("la passe vers un point a lu les lectures d'objet : %+v %+v", lines, *cov)
	}
}

// Le complément des faits porte l'objet qu'une lecture nomme, à côté d'une lecture vers un point.
func TestLeCodecPorteLaCibleDuGrappin(t *testing.T) {
	entre := append(itemReads(), types.GrappleRead{Slot: 513, TimestampUS: 3_080_000_000, Heavy: true, PosQ: [3]uint32{12, 345, 6789}})
	g := &FilmFacts{}
	g.GrappleReads = entre
	w := &gwriter{}
	encodeCiblesDeGrappin(w, g)
	r := &greader{b: w.b}
	lu := FilmFacts{}
	lu.GrappleReads = make([]types.GrappleRead, len(entre)) // le blob rend les lectures, sans leur cible
	for i := range lu.GrappleReads {
		lu.GrappleReads[i] = entre[i]
		lu.GrappleReads[i].HasTarget, lu.GrappleReads[i].TargetSlot, lu.GrappleReads[i].TargetGen = false, 0, 0
	}
	decodeCiblesDeGrappin(r, &lu)
	if r.err != nil || !reflect.DeepEqual(entre, lu.GrappleReads) {
		t.Fatalf("aller-retour : %+v, erreur %v", lu.GrappleReads, r.err)
	}
}
