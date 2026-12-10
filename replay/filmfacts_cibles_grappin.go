package replay

// filmfacts_cibles_grappin.go — L'OBJET QUE LE CROCHET VISE, dans le complément de la section 1 : une
// entrée par lecture de grappin, dans l'ordre de `GrappleReads`. Le blob des entrées garde sa forme
// (ses fixtures sortent de films) ; la cible voyage à côté, relue sur les lectures qu'il a rendues.

import "fmt"

// encodeCiblesDeGrappin écrit, pour chaque lecture de grappin, si elle nomme un objet et lequel.
func encodeCiblesDeGrappin(w *gwriter, g *FilmFacts) {
	w.u(uint64(len(g.GrappleReads)))
	for _, gr := range g.GrappleReads {
		w.bool8(gr.HasTarget)
		w.u(uint64(gr.TargetSlot))
		w.u(uint64(gr.TargetGen))
	}
}

// decodeCiblesDeGrappin relit ce qu [encodeCiblesDeGrappin] écrit et le pose sur les lectures déjà
// relues du blob ; un nombre différent est un fichier incohérent.
func decodeCiblesDeGrappin(r *greader, g *FilmFacts) {
	n := r.compte(3)
	if r.err != nil {
		return
	}
	if n != len(g.GrappleReads) {
		r.err = fmt.Errorf("grapple targets: %d entries for %d reads", n, len(g.GrappleReads))
		return
	}
	for i := range g.GrappleReads {
		g.GrappleReads[i].HasTarget = r.bool8()
		g.GrappleReads[i].TargetSlot = uint32(r.u())
		g.GrappleReads[i].TargetGen = uint32(r.u())
	}
}
