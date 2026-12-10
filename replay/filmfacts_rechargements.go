package replay

import "github.com/JGtm/halo-infinite-film-decoder/types"

// filmfacts_rechargements.go — LES RECHARGEMENTS D ARME DANS LE COMPLEMENT DE LA SECTION 1 : les comptes du
// canal, puis chaque rechargement (horodatage en delta, index de joueur de l auteur, -1 quand le message n en
// porte pas, nombre de copies retirees et, au bit de poids faible du compte, la presence de l unite de l en-tete qui
// suit). Une liste vide se relit nil.

func encodeRechargements(w *gwriter, rs []types.ReloadRead, st types.ReloadStats) {
	for _, v := range []int{st.Frames, st.Closed, st.Stopped, st.Messages, st.Copies} {
		w.u(uint64(v)) //nolint:gosec // compteurs positifs
	}
	w.u(uint64(len(rs)))
	var dernier uint64
	for _, m := range rs {
		w.u(m.TimestampUS - dernier)
		dernier = m.TimestampUS
		w.i(int64(m.Player))
		copies := uint64(m.Copies) << 1 //nolint:gosec // compte positif
		if m.HasUnit {
			copies |= 1
		}
		w.u(copies)
		if m.HasUnit {
			w.u(uint64(m.Unit))
		}
	}
}

func decodeRechargements(r *greader) ([]types.ReloadRead, types.ReloadStats) {
	var st types.ReloadStats
	for _, v := range []*int{&st.Frames, &st.Closed, &st.Stopped, &st.Messages, &st.Copies} {
		*v = int(r.u()) //nolint:gosec // compteurs ecrits positifs
	}
	n := r.compte(3)
	var out []types.ReloadRead
	var dernier uint64
	for k := 0; k < n && r.err == nil; k++ {
		dernier += r.u()
		m := types.ReloadRead{TimestampUS: dernier, Player: int8(r.i())} //nolint:gosec // indice R(5) ou -1
		copies := r.u()
		m.Copies = int(copies >> 1) //nolint:gosec // compte ecrit positif
		if copies&1 != 0 {
			m.Unit, m.HasUnit = uint16(r.u()), true //nolint:gosec // ecrit par encodeRechargements : une unite sur 16 bits
		}
		out = append(out, m)
	}
	return out, st
}

// encodeCanauxDeLaMarche et decodeCanauxDeLaMarche : les canaux de la marche des trames que le complement de
// la section 1 porte, dans l ORDRE du format.
func encodeCanauxDeLaMarche(w *gwriter, g *FilmFacts) {
	encodeJeu(w, g)
	encodeDegats(w, g)
	encodeRechargements(w, g.Reloads, g.ReloadStats)
	encodeRepliques(w, g.Repliques)
	encodeGestes(w, g.Gestures, g.GestureStats)
	encodeCommandes(w, g.ControlHolds, g.ControlHoldStats)
	encodeArmesTirees(w, g.DrawnWeapons, g.DrawnWeaponStats)
	encodeVitalites(w, g.Vitals, g.VitalStats)
	encodeProjectilesColles(w, g.ProjectileAttaches, g.ProjectileAttachStats)
	encodeProjectilesCrees(w, g.ProjectileCreations, g.ProjectileCreationStats)
	encodeObjetsCrees(w, g.ObjectCreations, g.ObjectCreationStats)
}

func decodeCanauxDeLaMarche(r *greader, g *FilmFacts) {
	decodeJeu(r, g)
	decodeDegats(r, g)
	g.Reloads, g.ReloadStats = decodeRechargements(r)
	g.Repliques = decodeRepliques(r)
	g.Gestures, g.GestureStats = decodeGestes(r)
	g.ControlHolds, g.ControlHoldStats = decodeCommandes(r)
	g.DrawnWeapons, g.DrawnWeaponStats = decodeArmesTirees(r)
	g.Vitals, g.VitalStats = decodeVitalites(r)
	g.ProjectileAttaches, g.ProjectileAttachStats = decodeProjectilesColles(r)
	g.ProjectileCreations, g.ProjectileCreationStats = decodeProjectilesCrees(r)
	g.ObjectCreations, g.ObjectCreationStats = decodeObjetsCrees(r)
}
