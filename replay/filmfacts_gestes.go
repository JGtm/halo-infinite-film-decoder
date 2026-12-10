package replay

import "github.com/JGtm/halo-infinite-film-decoder/types"

// filmfacts_gestes.go — LES GESTES DANS LE COMPLEMENT DE LA SECTION 1 : les comptes du canal, puis chaque
// geste (horodatage en delta, index de joueur de l auteur, -1 quand le message n en porte pas, geste, et
// l unité de l en-tête quand il y en a une). Une liste vide se relit nil.
//
// L UNITE SE PORTE PAR UN DRAPEAU DU GESTE, pas par un champ de plus : le geste s écrit `kind | drapeauUniteDuGeste`
// suivi de l unité, et un geste sans unité s écrit comme avant. Les faits déjà écrits se relisent donc sans unité.

// drapeauUniteDuGeste marque, dans le genre écrit d un geste, que l unité de l en-tête suit. Les genres valent 1 et 2.
const drapeauUniteDuGeste = 1 << 7

func encodeGestes(w *gwriter, gs []types.GestureRead, st types.GestureStats) {
	for _, v := range []int{st.Frames, st.Closed, st.Stopped,
		st.Melee.Messages, st.Melee.Copies, st.Throw.Messages, st.Throw.Copies} {
		w.u(uint64(v)) //nolint:gosec // compteurs positifs
	}
	w.u(uint64(len(gs)))
	var dernier uint64
	for _, g := range gs {
		w.u(g.TimestampUS - dernier)
		dernier = g.TimestampUS
		w.i(int64(g.Player))
		genre := uint64(g.Kind)
		if g.HasUnit {
			genre |= drapeauUniteDuGeste
		}
		w.u(genre)
		if g.HasUnit {
			w.u(uint64(g.Unit))
		}
	}
}

func decodeGestes(r *greader) ([]types.GestureRead, types.GestureStats) {
	var st types.GestureStats
	for _, v := range []*int{&st.Frames, &st.Closed, &st.Stopped,
		&st.Melee.Messages, &st.Melee.Copies, &st.Throw.Messages, &st.Throw.Copies} {
		*v = int(r.u()) //nolint:gosec // compteurs ecrits positifs
	}
	n := r.compte(3)
	var out []types.GestureRead
	var dernier uint64
	for k := 0; k < n && r.err == nil; k++ {
		dernier += r.u()
		g := types.GestureRead{TimestampUS: dernier, Player: int8(r.i())} //nolint:gosec // indice R(5) ou -1
		genre := r.u()
		g.Kind = types.GestureKind(genre &^ drapeauUniteDuGeste) //nolint:gosec // geste 1 ou 2 ; une autre valeur se relit telle quelle, le document l ignore
		if genre&drapeauUniteDuGeste != 0 {
			g.Unit, g.HasUnit = uint16(r.u()), true //nolint:gosec // ecrit par encodeGestes : une unite sur 16 bits
		}
		out = append(out, g)
	}
	return out, st
}
