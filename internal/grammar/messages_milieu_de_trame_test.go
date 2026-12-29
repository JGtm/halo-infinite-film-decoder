package grammar

import (
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// messages_milieu_de_trame_test.go — la lunette (genre 21) et la teleportation du translocateur (genre 117) ecrites DERRIERE un
// autre message de la trame sortent dans le canal de celles de tete, avec les memes champs.

// ecrireUneLunette ecrit un `unit_zoom` : l unite (domaine 4), deux references absentes, le palier.
func (w *bitWriter) ecrireUneLunette(unite, palier uint64) {
	w.bit(1)
	w.bits(zoomEventType, 7)
	w.bit(1)
	w.bits(unite, int(refDomWidth(zoomRefDomains[0])))
	w.bits(1, 2) // generation
	w.bits(0, 2) // references 1 et 2
	w.bits(palier, 2)
}

// ecrireUneTeleportation ecrit un `EquipmentTranslocatorTeleportEffects` : l unite (domaine 2), le mot d effet, le depart puis
// l arrivee sous les bornes de [translocTestEntry].
func (w *bitWriter) ecrireUneTeleportation(unite uint64, depart, arrivee [3]uint64) {
	w.bit(1)
	w.bits(translocEventType, 7)
	w.bit(1)
	w.bits(unite, int(refDomWidth(translocRefDomain)))
	w.bits(1, 2)
	w.bits(0, 2)
	w.bit(1)
	w.bits(0xA1344FC2, translocEffectWordBits)
	e := translocTestEntry()
	for _, q := range [][3]uint64{depart, arrivee} {
		w.bit(0) // les bornes de la carte, puis l index de region
		w.bits(0, int(e.EffectiveRegionIndexBits()))
		for _, v := range q {
			w.bits(v, 10)
		}
	}
}

// trameDe range la vue A d un payload comme la marche le fait, sous les positions de [translocTestEntry].
func trameDe(buf []byte, ts uint64) *lecture.Paquet {
	e := translocTestEntry()
	g := grammaireRecente()
	g.teleportationDuTranslocateur, g.positions = true, tablesDeLEntree(&e)
	p := &lecture.Paquet{TS: ts, Payload: buf}
	rangerLaTete(p, ProfilDeBalayageParDefaut(), g)
	return p
}

// TestLaLunetteDerriereUnAutreMessageEstLue : une trame qui porte trois lunettes, la premiere en tete ou non, rend les trois,
// une fois chacune.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne lire que la tete ; relire la tete une seconde fois ; lire le corps un bit a cote.
func TestLaLunetteDerriereUnAutreMessageEstLue(t *testing.T) {
	for _, enTete := range []bool{true, false} {
		var w bitWriter
		w.bit(1)
		if !enTete {
			w.ecrireEnTeteDeMessage(3) // un genre sans charge
		}
		w.ecrireUneLunette(5, 1)
		w.ecrireEnTeteDeMessage(3)
		w.ecrireUneLunette(6, 2)
		w.ecrireUneLunette(5, 0)
		w.bit(0)
		w.bits(0, 16)
		c := &canalDeLaLunette{}
		c.Tete(trameDe(w.buf, 70))
		want := []ZoomEvent{{TimestampUS: 70, Slot: 517, Level: 1}, {TimestampUS: 70, Slot: 518, Level: 2}, {TimestampUS: 70, Slot: 517}}
		if !slices.Equal(c.out, want) {
			t.Errorf("lunette en tete %v : %+v, attendu %+v", enTete, c.out, want)
		}
	}
}

// TestLaTeleportationDerriereUnAutreMessageEstLue : deux teleportations d une trame, la premiere en tete ou non, sortent une fois
// chacune, le depart et l arrivee dans l ordre.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne lire que la tete ; relire la tete ; echanger le depart et l arrivee.
func TestLaTeleportationDerriereUnAutreMessageEstLue(t *testing.T) {
	e := translocTestEntry()
	for _, enTete := range []bool{true, false} {
		var w bitWriter
		w.bit(1)
		if !enTete {
			w.ecrireEnTeteDeMessage(3)
		}
		w.ecrireUneTeleportation(23, [3]uint64{100, 200, 300}, [3]uint64{400, 500, 600})
		w.ecrireUneTeleportation(24, [3]uint64{1, 2, 3}, [3]uint64{4, 5, 6})
		w.bit(0)
		w.bits(0, 16)
		c := &canalDesTeleportations{entry: &e}
		c.Tete(trameDe(w.buf, 90))
		want := []types.TranslocatorTeleport{
			{TimestampUS: 90, Slot: 535, HasPositions: true, From: [3]float32{100.5, 200.5, 300.5}, To: [3]float32{400.5, 500.5, 600.5}},
			{TimestampUS: 90, Slot: 536, HasPositions: true, From: [3]float32{1.5, 2.5, 3.5}, To: [3]float32{4.5, 5.5, 6.5}},
		}
		if !slices.Equal(c.out, want) {
			t.Errorf("teleportation en tete %v : %+v, attendu %+v", enTete, c.out, want)
		}
	}
}
