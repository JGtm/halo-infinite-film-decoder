package replay

// filmfacts_messages.go — CE QUE LES MESSAGES DEJA PORTES GARDENT EN PLUS, AU COMPLEMENT DE LA SECTION 1, apres les pings :
// les deux montants signes de chaque degat, dans l ordre de `Damages`, puis le canon de chaque tir, dans l ordre de `Fire`. Le nombre de valeurs est celui de la liste qu elles
// completent, deja relue : aucun compte ne s ecrit.

func encodeMessagesCompletes(w *gwriter, g *FilmFacts) {
	for _, d := range g.Damages {
		w.byte8(uint8(d.Sante))    //nolint:gosec // code signe de -31 a 31, relu par int8
		w.byte8(uint8(d.Bouclier)) //nolint:gosec // idem
	}
	for _, e := range g.Fire {
		w.bool8(e.SecondBarrel)
	}
}

func decodeMessagesCompletes(r *greader, g *FilmFacts) {
	for i := range g.Damages {
		g.Damages[i].Sante = int8(r.byte8())    //nolint:gosec // ecrit par uint8
		g.Damages[i].Bouclier = int8(r.byte8()) //nolint:gosec // idem
	}
	for i := range g.Fire {
		g.Fire[i].SecondBarrel = r.bool8()
	}
}
