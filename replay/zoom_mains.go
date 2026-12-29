package replay

// zoom_mains.go — CE QUE LE FILM DIT DE LA MAIN DE CHAQUE BIPEDE, pour les regles de fin de lunette : la dotation de
// naissance et les changements d arme portee (quelle arme a quelle place), le jeu d armes desire (quelle place est en
// main) et les tirs (quelle arme tire).

import (
	"slices"
	"sort"
)

// armeDePlaceVide est l identifiant d arme d une place vide.
const armeDePlaceVide uint32 = 0xffffffff

type genreDeLectureDeMain uint8

const (
	mainPose    genreDeLectureDeMain = iota // une place recoit une arme
	mainDegaine                             // la place en main change
	mainTire                                // un tir nomme l arme en main
)

type lectureDeMain struct {
	ts    uint64
	genre genreDeLectureDeMain
	place int
	arme  uint32
}

// mainDUnSlot sont les lectures d un slot, triees par instant.
type mainDUnSlot []lectureDeMain

// mainsDesSlots rassemble les lectures de la main de chaque slot.
func mainsDesSlots(in FilmInputs) map[uint32]mainDUnSlot {
	out := map[uint32]mainDUnSlot{}
	ajouter := func(slot uint32, l lectureDeMain) { out[slot] = append(out[slot], l) }
	for _, b := range in.BirthLoadouts {
		for _, w := range b.Weapons {
			ajouter(b.Slot, lectureDeMain{ts: b.TimestampUS, genre: mainPose, place: w.Emplacement, arme: w.Family})
		}
	}
	for _, c := range in.WeaponChanges {
		ajouter(c.Slot, lectureDeMain{ts: c.TimestampUS, genre: mainPose, place: c.Emplacement, arme: c.Family})
	}
	for _, d := range in.DrawnWeapons {
		if d.Principal >= 0 { // -1 : le film ne nomme aucune place
			ajouter(d.Slot, lectureDeMain{ts: d.TimestampUS, genre: mainDegaine, place: int(d.Principal)})
		}
	}
	for _, f := range in.Fire {
		if arme := uint32(f.WeaponID >> 32); f.Unit.Present && arme != 0 { //nolint:gosec // moitie haute de 64 bits
			ajouter(f.Unit.Slot, lectureDeMain{ts: f.TimestampUS, genre: mainTire, arme: arme})
		}
	}
	for _, m := range out {
		slices.SortStableFunc(m, func(a, b lectureDeMain) int { return compareInstants(a.ts, b.ts) })
	}
	return out
}

// etatDeMain est la main rejouee d une vie : les armes par place, la place en main (0 a la naissance) et l arme du
// dernier tir depuis que la main a change.
type etatDeMain struct {
	places map[int]uint32
	place  int
	tiree  uint32
}

// lire applique une lecture et dit si l arme en main change.
func (e *etatDeMain) lire(l lectureDeMain) bool {
	switch l.genre {
	case mainPose:
		avant := e.places[l.place]
		e.places[l.place] = l.arme
		if l.place != e.place {
			return false
		}
		e.tiree = 0
		return avant != 0 && avant != l.arme
	case mainDegaine:
		if l.place == e.place {
			return false
		}
		e.place, e.tiree = l.place, 0
		return true
	default:
		e.tiree = l.arme
		return false
	}
}

// enMain rend l arme en main a `ts`, dans la vie que les fins triees `fins` situent : le dernier tir depuis le dernier
// changement, sinon l arme de la place en main, sinon le prochain tir qu aucun changement ne precede. Faux quand rien
// ne la nomme.
func (m mainDUnSlot) enMain(ts uint64, fins []uint64) (uint32, bool) {
	i := 0
	if k := sort.Search(len(fins), func(k int) bool { return fins[k] >= ts }); k > 0 {
		i = sort.Search(len(m), func(i int) bool { return m[i].ts > fins[k-1] })
	}
	e := etatDeMain{places: map[int]uint32{}}
	for ; i < len(m) && m[i].ts <= ts; i++ {
		e.lire(m[i])
	}
	if e.tiree != 0 {
		return e.tiree, true
	}
	if a := e.places[e.place]; a != 0 && a != armeDePlaceVide {
		return a, true
	}
	if fin := finApres(fins, ts); i < len(m) && m[i].genre == mainTire && (fin == 0 || m[i].ts <= fin) {
		return m[i].arme, true
	}
	return 0, false
}

// changements rend les instants ou le slot prend une autre arme en main.
func (m mainDUnSlot) changements(fins []uint64) []uint64 {
	var out []uint64
	e, vie := etatDeMain{places: map[int]uint32{}}, 0
	for _, l := range m {
		for vie < len(fins) && l.ts > fins[vie] {
			vie++
			e = etatDeMain{places: map[int]uint32{}}
		}
		if e.lire(l) {
			out = append(out, l.ts)
		}
	}
	return out
}
