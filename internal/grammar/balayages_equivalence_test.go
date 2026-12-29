package grammar

// balayages_equivalence_test.go — les balayages bit a bit rendent la meme chose que leur forme sans
// rejet rapide, gardee ici seulement : sur des octets aleatoires, sur des records valides poses a
// chaque decalage de bit et sur des tampons courts (la fin de tampon est le chemin sans fenetre).

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/highlightevent"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
)

// semerDesBits pose les n bits de poids faible de v au bit `at` (MSB d abord), dans les bornes.
func semerDesBits(d []byte, at, n int, v uint64) {
	for i := range n {
		bit := at + i
		if bit>>3 >= len(d) {
			return
		}
		masque := byte(1) << (7 - bit&7)
		d[bit>>3] &^= masque
		if v>>(n-1-i)&1 == 1 {
			d[bit>>3] |= masque
		}
	}
}

// poserUnRecordDObjet ecrit au bit p un record DELTA d objet du monde bien forme.
func poserUnRecordDObjet(d []byte, p int, slot, gen uint32, idx []int) {
	semerDesBits(d, p, 1, 1)
	semerDesBits(d, p+1, handleSlotBits, uint64(slot))
	semerDesBits(d, p+1+handleSlotBits, handleGenBits, uint64(gen))
	semerDesBits(d, p+16, 2, 0)
	semerDesBits(d, p+18, 3, uint64(len(idx)))
	for k, v := range idx {
		semerDesBits(d, p+21+6*k, 6, uint64(v))
	}
}

var bandeDEssai = map[uint32]bool{3: true, 1400: true, 1401: true, 8191: true}

// payloadsDObjets : tampons de 0 a 16 octets, octets aleatoires, et records a chaque decalage.
func payloadsDObjets() [][]byte {
	r := rand.New(rand.NewPCG(1, 2))
	alea := func(n int) []byte {
		d := make([]byte, n)
		for i := range d {
			d[i] = byte(r.Uint32())
		}
		return d
	}
	var out [][]byte
	for n := range 17 {
		out = append(out, make([]byte, n), alea(n))
		for p := range max(n*8-20, 0) {
			d := alea(n)
			poserUnRecordDObjet(d, p, 1400, 2, []int{0})
			out = append(out, d)
		}
	}
	for range 200 {
		out = append(out, alea(1+r.IntN(600)))
	}
	slots := []uint32{3, 1400, 1401, 8191, 1402}
	for decalage := range 64 {
		for _, n := range []int{24, 64, 200} {
			d := make([]byte, n)
			if decalage%2 == 1 {
				d = alea(n)
			}
			for p := decalage; p < n*8; p += 97 {
				idx := []int{0, 3, 5, 9, 11, 20, 63}[:1+r.IntN(7)]
				poserUnRecordDObjet(d, p, slots[r.IntN(len(slots))], r.Uint32()%4, idx)
			}
			out = append(out, d)
		}
	}
	return out
}

func ancienMatchWorldObjectRecord(pay []byte, p int, band map[uint32]bool) (WorldObjectRecord, bool) {
	h, ok := enteteDObjetDuMonde(pay, p)
	if !ok || !band[h.Slot] {
		return WorldObjectRecord{}, false
	}
	return masqueDObjetDuMonde(pay, p, h)
}

func archetypeDEssai() Archetype {
	return Archetype{Components: slices.Repeat([]string{"composant-d-essai"}, 64), Levels: make([]uint32, 64)}
}

func ancienBalayageDesProprietes(w *managedPropertyWalk, pay []byte, band map[uint32]bool, sc *ManagedPropertyScan) {
	limit := len(pay)*8 - (worldObjectHeaderBits + worldObjectIndexBits)
	for p := 0; p <= limit; p++ {
		rec, ok := ancienMatchWorldObjectRecord(pay, p, band)
		if !ok {
			continue
		}
		sc.Records++
		first := len(sc.Reads)
		end, done := w.walk(pay, rec, 7, sc)
		switch {
		case !done:
			sc.Broken++
		default:
			sc.Walked++
			if worldObjectHeaderAt(pay, end) {
				sc.Chained++
				for k := first; k < len(sc.Reads); k++ {
					sc.Reads[k].Chained = true
				}
			}
		}
		p = rec.After
	}
}

func ancienBalayageDesObjectifs(w *objectiveWalk, pay []byte, band map[uint32]bool, sc *ObjectiveScan) {
	limit := len(pay)*8 - (worldObjectHeaderBits + worldObjectIndexBits)
	for p := 0; p <= limit; p++ {
		rec, ok := ancienMatchWorldObjectRecord(pay, p, band)
		if !ok || !w.masqueDansLeDomaine(rec.Idx) {
			continue
		}
		sc.Records++
		first := len(sc.Reads)
		end, done := w.walk(pay, rec, 7, sc)
		if !done {
			sc.Broken++
		} else {
			sc.Walked++
			if worldObjectHeaderAt(pay, end) {
				sc.Chained++
				for k := first; k < len(sc.Reads); k++ {
					sc.Reads[k].Chained = true
				}
			}
		}
		p = rec.After
	}
}

func ancienBalayageDesCadrans(w *navpointRadialWalk, pay []byte, band map[uint32]bool) {
	sc := w.sc
	limit := len(pay)*8 - (worldObjectHeaderBits + worldObjectIndexBits)
	for p := 0; p <= limit; p++ {
		rec, ok := ancienMatchWorldObjectRecord(pay, p, band)
		if !ok || !w.dansLeDomaine(rec.Idx) {
			continue
		}
		sc.Records++
		first := len(sc.Reads)
		end, done := w.walk(pay, rec, 7)
		if !done {
			sc.Broken++
		} else {
			sc.Walked++
			if worldObjectHeaderAt(pay, end) {
				sc.Chained++
				for k := first; k < len(sc.Reads); k++ {
					sc.Reads[k].Chained = true
				}
			}
		}
		p = rec.After
	}
}

func ancienBalayageDEquipement(
	w equipmentWalk, pay []byte, band map[uint32]bool, st *EquipmentStateStats,
) []EquipmentStateSample {
	var out []EquipmentStateSample
	var cur EquipmentStateSample
	total := len(pay) * 8
	limit := total - (worldObjectHeaderBits + worldObjectIndexBits + projPosBits(w.prof.LargeursObjetDuMonde()))
	for p := 0; p <= limit; p++ {
		rec, ok := ancienMatchWorldObjectRecord(pay, p, band)
		if !ok || rec.Idx[0] != 0 {
			continue
		}
		st.Records++
		for _, id := range rec.Idx {
			if id >= 0 && id < worldObjectMaxComponent {
				st.MaskCensus[id]++
			}
		}
		last := w.lastWanted(rec.Idx)
		if last < 0 {
			p = rec.After - 1
			continue
		}
		st.WithAny++
		w.countMask(rec.Idx, st)
		cur = EquipmentStateSample{Slot: rec.Slot, Gen: rec.Gen, Chunk: 1, PacketIndex: 2, TimestampUS: 3}
		if w.walk(pay, rec.After, total, rec.Idx, last) {
			st.Walked++
			w.countRead(&cur, st)
			out = append(out, cur)
		} else {
			st.Broken++
		}
		p = rec.After - 1
	}
	return out
}

// verifierLesBalayagesDObjets compare chaque balayage d objets du monde a sa forme ancienne.
func verifierLesBalayagesDObjets(t *testing.T, pay []byte, band map[uint32]bool) (records int) {
	t.Helper()
	for p := -2; p <= len(pay)*8+2; p++ {
		if p < 0 {
			continue // la production n ancre jamais avant le debut du tampon
		}
		a, okA := ancienMatchWorldObjectRecord(pay, p, band)
		n, okN := matchWorldObjectRecord(pay, p, band)
		if okA != okN || !reflect.DeepEqual(a, n) {
			t.Fatalf("record au bit %d de %x : %+v %v, ancien %+v %v", p, pay, n, okN, a, okA)
		}
	}
	arch, prof := archetypeDEssai(), ProfilDeBalayageParDefaut()

	mw := &managedPropertyWalk{prof: prof, arch: arch}
	var ma, mn ManagedPropertyScan
	ancienBalayageDesProprietes(mw, pay, band, &ma)
	fige := figerLaBande(band)
	mw.scanPayload(pay, fige, 7, &mn)

	ow := &objectiveWalk{prof: prof, arch: arch}
	ow.obs = ow.install()
	mw.obs = mw.install()
	var oa, on ObjectiveScan
	ancienBalayageDesObjectifs(ow, pay, band, &oa)
	ow.scanPayload(pay, fige, 7, &on)

	na := NavpointRadialScan{Blocked: map[int]int{}}
	nn := NavpointRadialScan{Blocked: map[int]int{}}
	cadrans := func(sc *NavpointRadialScan) *navpointRadialWalk {
		w := &navpointRadialWalk{prof: prof, arch: arch, sc: sc}
		w.obs = w.install()
		return w
	}
	ancienBalayageDesCadrans(cadrans(&na), pay, band)
	cadrans(&nn).scanPayload(pay, fige, 7)

	ew := equipmentWalk{obs: NouvelleObservation(), prof: prof, arch: arch}
	var ea, en EquipmentStateStats
	var cur EquipmentStateSample
	outA := ancienBalayageDEquipement(ew, pay, band, &ea)
	outN := ew.scanPayload(pay, fige, &en, &cur, FilmPacket{Index: 2, TimestampUS: 3}, 1)

	for _, c := range []struct {
		nom             string
		ancien, nouveau any
	}{
		{"proprietes", ma, mn}, {"objectifs", oa, on}, {"cadrans", na, nn},
		{"equipement", ea, en}, {"echantillons d equipement", outA, outN},
	} {
		if !reflect.DeepEqual(c.ancien, c.nouveau) {
			t.Fatalf("%s sur %x : %+v, ancien %+v", c.nom, pay, c.nouveau, c.ancien)
		}
	}
	return ma.Records
}

func TestBalayagesDObjetsDuMondeEgauxALaFormeAncienne(t *testing.T) {
	records := 0
	for _, pay := range payloadsDObjets() {
		records += verifierLesBalayagesDObjets(t, pay, bandeDEssai)
		verifierLesBalayagesDObjets(t, pay, bandeDeTousLesSlotsEnTable())
	}
	if records < 1000 {
		t.Fatalf("%d records reconnus : les entrees ne prouvent rien", records)
	}
}

func bandeDeTousLesSlotsEnTable() map[uint32]bool {
	tous := make(map[uint32]bool, 1<<handleSlotBits)
	for s := range uint32(1 << handleSlotBits) {
		tous[s] = true
	}
	return tous
}

func FuzzBalayagesDObjetsDuMonde(f *testing.F) {
	d := make([]byte, 24)
	poserUnRecordDObjet(d, 5, 1400, 1, []int{0, 4})
	f.Add(d)
	f.Add([]byte{})
	tous := bandeDeTousLesSlotsEnTable()
	f.Fuzz(func(t *testing.T, pay []byte) {
		if len(pay) > 512 {
			t.Skip("entree hors du domaine borne du harnais")
		}
		verifierLesBalayagesDObjets(t, pay, bandeDEssai)
		verifierLesBalayagesDObjets(t, pay, tous)
	})
}

// anciensTempsForts : le balayage des temps forts, les deux octets relus a chaque position.
func anciensTempsForts(data []byte, version int) []highlightevent.HighlightEvent {
	totalBits := len(data) * 8
	if totalBits < 80 {
		return nil
	}
	var events []highlightevent.HighlightEvent
	seenPositions := make(map[int]bool)
	parMarqueur := make(map[int]candidatMarqueur)
	for markerStart := 8; markerStart <= totalBits-8; markerStart++ {
		if source.OctetAuBit(data, markerStart) != 0xc0 {
			continue
		}
		xuidEnd := markerStart - 8
		if xuidEnd < 64 {
			continue
		}
		prefix := source.OctetAuBit(data, xuidEnd)
		if prefix != 0x2d && prefix != 0x25 {
			continue
		}
		xuidStart := xuidEnd - 64
		if seenPositions[xuidStart] {
			continue
		}
		xuid := readUint64LEAtBit(data, xuidStart)
		if xuid <= minXUID || xuid >= maxXUID {
			continue
		}
		ev, endPos, err := parseEventAtBit(data, xuidStart, xuid, version)
		if err != nil {
			continue
		}
		seenPositions[xuidStart] = true
		events = retenirLePlusProche(events, parMarqueur, ev, endPos, xuidStart)
	}
	return events
}

func verifierLesTempsForts(t *testing.T, data []byte) int {
	t.Helper()
	ancien, nouveau := anciensTempsForts(data, 41), scanHighlightEvents(data, 41)
	if !reflect.DeepEqual(ancien, nouveau) {
		t.Fatalf("temps forts sur %x : %+v, ancien %+v", data, nouveau, ancien)
	}
	return len(ancien)
}

func TestTempsFortsEgauxALaFormeAncienne(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	alea := func(n int) []byte {
		d := make([]byte, n)
		for i := range d {
			d[i] = byte(r.Uint32())
		}
		return d
	}
	for n := range 17 {
		verifierLesTempsForts(t, make([]byte, n))
		verifierLesTempsForts(t, alea(n))
	}
	for range 200 {
		verifierLesTempsForts(t, alea(1+r.IntN(2000)))
	}
	brut := buildRawChunk(2_500_000_000_000_010, "Essai", 50, 1234, false, 0)
	court := brut[20:] // le xuid au bit 0 : la premiere position qu un marqueur peut occuper
	lus := 0
	for decalage := range 64 {
		for _, base := range [][]byte{brut, court} {
			d := append(alea(decalage/8), shiftBitsRight(base, decalage%8)...)
			lus += verifierLesTempsForts(t, d)
			// Octets aleatoires semes de marqueurs : des candidats partout, jusqu a la fin.
			bruit := alea(300)
			for p := decalage; p < len(bruit)*8; p += 61 {
				semerDesBits(bruit, p, 16, []uint64{0x2dc0, 0x25c0}[p&1])
			}
			verifierLesTempsForts(t, bruit)
		}
	}
	if lus < 64 {
		t.Fatalf("%d evenements lus : les entrees ne prouvent rien", lus)
	}
}

func FuzzTempsForts(f *testing.F) {
	f.Add(buildRawChunk(2_500_000_000_000_010, "Essai", 50, 1234, false, 0))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 4096 {
			t.Skip("entree hors du domaine borne du harnais")
		}
		verifierLesTempsForts(t, data)
	})
}
