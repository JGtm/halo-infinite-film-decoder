package replay

import "github.com/JGtm/halo-infinite-film-decoder/types"

// filmfacts_objets_crees.go : LES OBJETS CREES DANS LE COMPLEMENT DE LA SECTION 1 : le drapeau `Scanned` et les comptes du canal, puis chaque
// creation (horodatage en delta, objet, archetype, un octet de drapeaux, puis le type quand le drapeau l annonce). Tout est ecrit brut. Une liste
// vide se relit nil.

// coutMinimalObjetCree : horodatage, objet (slot, generation), archetype et drapeaux, un octet chacun au moins.
const coutMinimalObjetCree = 5

// Les drapeaux d une creation.
const (
	drapeauObjetTag = 1 << iota
	drapeauObjetImageCle
)

func encodeObjetsCrees(w *gwriter, cs []types.ObjectCreation, st types.ObjectCreationStats) {
	w.bool8(st.Scanned)
	for _, v := range []int{st.Frames, st.UnreadFrames, st.WideLocations, st.Read, st.Desynced, st.NoTag, st.KeyframeRead} {
		w.u(uint64(v)) //nolint:gosec // compteurs positifs
	}
	w.u(uint64(len(cs)))
	var dernier uint64
	for _, c := range cs {
		w.u(c.TimestampUS - dernier)
		dernier = c.TimestampUS
		w.u(uint64(c.Life.Slot))
		w.u(uint64(c.Life.Gen))
		w.u(uint64(c.Archetype))
		var d uint64
		if c.HasTag {
			d |= drapeauObjetTag
		}
		if c.FromKeyframe {
			d |= drapeauObjetImageCle
		}
		w.u(d)
		if c.HasTag {
			w.u(uint64(c.Tag))
		}
	}
}

func decodeObjetsCrees(r *greader) ([]types.ObjectCreation, types.ObjectCreationStats) {
	var st types.ObjectCreationStats
	st.Scanned = r.bool8()
	for _, v := range []*int{&st.Frames, &st.UnreadFrames, &st.WideLocations, &st.Read, &st.Desynced, &st.NoTag, &st.KeyframeRead} {
		*v = int(r.u()) //nolint:gosec // compteurs ecrits positifs
	}
	n := r.compte(coutMinimalObjetCree)
	var out []types.ObjectCreation
	var dernier uint64
	for k := 0; k < n && r.err == nil; k++ {
		dernier += r.u()
		c := types.ObjectCreation{TimestampUS: dernier,
			Life:      types.LifeKey{Slot: uint32(r.u()), Gen: uint32(r.u())}, //nolint:gosec // ecrits depuis des uint32
			Archetype: uint32(r.u())}                                          //nolint:gosec // ecrit depuis un uint32
		d := r.u()
		c.HasTag, c.FromKeyframe = d&drapeauObjetTag != 0, d&drapeauObjetImageCle != 0
		if c.HasTag {
			c.Tag = uint32(r.u()) //nolint:gosec // ecrit depuis un uint32
		}
		out = append(out, c)
	}
	return out, st
}
