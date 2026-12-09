package replay

// filmfacts_pings.go — LES PINGS DANS LE FICHIER DE FAITS, au complément de la section 1 : la liste lue par
// la vue A, dans l'ordre du film (instants non décroissants, d'où le delta).

import "github.com/JGtm/halo-infinite-film-decoder/types"

// encodePings écrit les pings.
func encodePings(w *gwriter, pings []types.PlayerCallout) {
	w.u(uint64(len(pings)))
	var last uint64
	for _, p := range pings {
		w.u(p.TimestampUS - last)
		last = p.TimestampUS
		w.byte8(p.R5)
		w.bool8(p.HasPosition)
		for _, v := range [3]float32{p.X, p.Y, p.Z} {
			w.f32(v)
		}
		for _, k := range [3]struct {
			has bool
			key types.LifeKey
		}{{p.HasRef0, p.Ref0}, {p.HasRef1, p.Ref1}, {p.HasRef2, p.Ref2}} {
			w.bool8(k.has)
			w.u(uint64(k.key.Slot))
			w.u(uint64(k.key.Gen))
		}
		encodeListeDePing(w, p.List1)
		encodeListeDePing(w, p.List2)
		w.bool8(p.FromEvent)
		w.i(int64(p.Pinger))
		w.bool8(p.Enemy)
		w.bool8(p.HasKind)
		w.u(p.Kind)
		w.bool8(p.HasLocation)
		w.u(uint64(p.Location))
		w.u(uint64(p.Text))
	}
}

func encodeListeDePing(w *gwriter, l []types.CalloutRef) {
	w.u(uint64(len(l)))
	for _, e := range l {
		w.u(e.Index)
		w.u(e.Gen)
	}
}

// decodePings relit ce qu [encodePings] écrit ; une liste vide se relit nil.
func decodePings(r *greader) []types.PlayerCallout {
	n := r.compte(20)
	out := make([]types.PlayerCallout, 0, n)
	var last uint64
	for k := 0; k < n && r.err == nil; k++ {
		last += r.u()
		p := types.PlayerCallout{TimestampUS: last, R5: r.byte8(), HasPosition: r.bool8()}
		p.X, p.Y, p.Z = r.f32(), r.f32(), r.f32()
		for _, d := range [3]struct {
			has *bool
			key *types.LifeKey
		}{{&p.HasRef0, &p.Ref0}, {&p.HasRef1, &p.Ref1}, {&p.HasRef2, &p.Ref2}} {
			*d.has = r.bool8()
			*d.key = types.LifeKey{Slot: uint32(r.u()), Gen: uint32(r.u())}
		}
		p.List1, p.List2 = decodeListeDePing(r), decodeListeDePing(r)
		p.FromEvent = r.bool8()
		p.Pinger = int(r.i())
		p.Enemy, p.HasKind = r.bool8(), r.bool8()
		p.Kind = r.u()
		p.HasLocation = r.bool8()
		p.Location, p.Text = uint32(r.u()), uint32(r.u())
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func decodeListeDePing(r *greader) []types.CalloutRef {
	n := r.compte(2)
	if n == 0 {
		return nil
	}
	out := make([]types.CalloutRef, 0, n)
	for k := 0; k < n && r.err == nil; k++ {
		out = append(out, types.CalloutRef{Index: r.u(), Gen: r.u()})
	}
	return out
}
