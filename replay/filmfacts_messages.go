package replay

// filmfacts_messages.go — CE QUE LES MESSAGES DEJA PORTES GARDENT EN PLUS, AU COMPLEMENT DE LA SECTION 1, apres les pings :
// les deux montants signes de chaque degat, dans l ordre de `Damages`, puis le canon de chaque tir, dans l ordre de `Fire`
// (le nombre de valeurs est celui de la liste qu elles completent, deja relue : aucun compte ne s ecrit), et enfin
// les lectures de l horloge de prolongation.

import "github.com/JGtm/halo-infinite-film-decoder/internal/grammar"

func encodeMessagesCompletes(w *gwriter, g *FilmFacts) {
	for _, d := range g.Damages {
		w.byte8(uint8(d.Sante))    //nolint:gosec // code signe de -31 a 31, relu par int8
		w.byte8(uint8(d.Bouclier)) //nolint:gosec // idem
	}
	for _, e := range g.Fire {
		w.bool8(e.SecondBarrel)
	}
	encodeProlongation(w, g.Horloges.Prolongation)
}

func decodeMessagesCompletes(r *greader, g *FilmFacts) {
	for i := range g.Damages {
		g.Damages[i].Sante = int8(r.byte8())    //nolint:gosec // ecrit par uint8
		g.Damages[i].Bouclier = int8(r.byte8()) //nolint:gosec // idem
	}
	for i := range g.Fire {
		g.Fire[i].SecondBarrel = r.bool8()
	}
	g.Horloges.Prolongation = decodeProlongation(r)
}

// encodeProlongation ecrit les lectures de l horloge de prolongation, dans l ordre du film (instants non decroissants).
func encodeProlongation(w *gwriter, l []grammar.LectureHorloge) {
	w.u(uint64(len(l)))
	var last uint64
	for _, h := range l {
		w.u(h.TS - last)
		last = h.TS
		w.u(uint64(h.Limite))
		w.u(uint64(h.Reste))
		w.byte8(h.Etat)
	}
}

func decodeProlongation(r *greader) []grammar.LectureHorloge {
	n := r.compte(4)
	var out []grammar.LectureHorloge
	var last uint64
	for k := 0; k < n && r.err == nil; k++ {
		last += r.u()
		out = append(out, grammar.LectureHorloge{TS: last, Limite: uint16(r.u()), Reste: uint16(r.u()), Etat: r.byte8()}) //nolint:gosec // ecrits depuis des uint16
	}
	return out
}
