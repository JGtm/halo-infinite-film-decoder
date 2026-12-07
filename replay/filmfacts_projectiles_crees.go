package replay

import "github.com/JGtm/halo-infinite-film-decoder/types"

// filmfacts_projectiles_crees.go : LES PROJECTILES CREES DANS LE COMPLEMENT DE LA SECTION 1 : le drapeau `Scanned` et les comptes du canal, puis
// chaque creation (horodatage en delta, projectile, un octet de drapeaux, puis ce que les drapeaux annoncent : le tag, le createur, l ecart de
// la fin de vie). Tout est ecrit brut. Une liste vide se relit nil.

// coutMinimalProjectileCree : horodatage, projectile (slot, generation) et les drapeaux, un octet chacun au moins.
const coutMinimalProjectileCree = 4

// Les drapeaux d une creation.
const (
	drapeauCreeTag = 1 << iota
	drapeauCreeCreateur
	drapeauCreeFin
)

func encodeProjectilesCrees(w *gwriter, cs []types.ProjectileCreation, st types.ProjectileCreationStats) {
	w.bool8(st.Scanned)
	for _, v := range []int{st.Frames, st.UnreadFrames, st.WideLocations, st.Read, st.Desynced, st.WithCreator, st.NoCreator, st.NoTag,
		st.Ended} {
		w.u(uint64(v)) //nolint:gosec // compteurs positifs
	}
	w.u(uint64(len(cs)))
	var dernier uint64
	for _, c := range cs {
		w.u(c.TimestampUS - dernier)
		dernier = c.TimestampUS
		w.u(uint64(c.Life.Slot))
		w.u(uint64(c.Life.Gen))
		w.u(drapeauxDeLaCreation(c))
		if c.HasTag {
			w.u(uint64(c.Tag))
		}
		if c.HasCreator {
			w.u(uint64(c.Creator.Slot))
			w.u(uint64(c.Creator.Gen))
		}
		if c.HasEnd {
			w.u(c.EndUS - c.TimestampUS)
		}
	}
}

// drapeauxDeLaCreation rend l octet de drapeaux de la creation `c`.
func drapeauxDeLaCreation(c types.ProjectileCreation) uint64 {
	var d uint64
	for _, f := range [...]struct {
		drapeau uint64
		vrai    bool
	}{{drapeauCreeTag, c.HasTag}, {drapeauCreeCreateur, c.HasCreator}, {drapeauCreeFin, c.HasEnd}} {
		if f.vrai {
			d |= f.drapeau
		}
	}
	return d
}

func decodeProjectilesCrees(r *greader) ([]types.ProjectileCreation, types.ProjectileCreationStats) {
	var st types.ProjectileCreationStats
	st.Scanned = r.bool8()
	for _, v := range []*int{&st.Frames, &st.UnreadFrames, &st.WideLocations, &st.Read, &st.Desynced, &st.WithCreator, &st.NoCreator,
		&st.NoTag, &st.Ended} {
		*v = int(r.u()) //nolint:gosec // compteurs ecrits positifs
	}
	n := r.compte(coutMinimalProjectileCree)
	var out []types.ProjectileCreation
	var dernier uint64
	for k := 0; k < n && r.err == nil; k++ {
		dernier += r.u()
		c := types.ProjectileCreation{TimestampUS: dernier,
			Life: types.LifeKey{Slot: uint32(r.u()), Gen: uint32(r.u())}} //nolint:gosec // ecrits depuis des uint32
		d := r.u()
		c.HasTag, c.HasCreator, c.HasEnd = d&drapeauCreeTag != 0, d&drapeauCreeCreateur != 0, d&drapeauCreeFin != 0
		if c.HasTag {
			c.Tag = uint32(r.u()) //nolint:gosec // ecrit depuis un uint32
		}
		if c.HasCreator {
			c.Creator = types.LifeKey{Slot: uint32(r.u()), Gen: uint32(r.u())} //nolint:gosec // ecrits depuis des uint32
		}
		if c.HasEnd {
			c.EndUS = dernier + r.u()
		}
		out = append(out, c)
	}
	return out, st
}
