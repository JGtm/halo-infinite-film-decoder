package replay

// shots_corps.go — À QUEL CORPS UN ENREGISTREMENT DE TIR APPARTIENT, quand l'unité seule ne le dit pas.
//
// Trois lectures, toutes sur ce que le film écrit, aucune ne prolonge une vie :
//
//	le corps de l'unité    l'unité (slot, génération) a une vie : une création de corps de cette génération,
//	                       et au moins une position du slot entre cette création et la suivante du même slot.
//	                       Sans création lue pour le slot, l'existence d'une piste du slot en tient lieu.
//	la mort du corps       l'unité est la DERNIÈRE création lue du slot avant le tir : le tir appartient à ce
//	                       corps, mort ou vivant, et non au corps suivant du même slot.
//	la vie publiée         l'unité n'est pas un corps (pièce de tourelle) mais l'index du tireur désigne un
//	                       joueur dont une piste PUBLIÉE couvre la frame du tir : le tir va à ce corps. Les vies
//	                       internes s'arrêtent au dernier échantillon de position, la vie publiée va jusqu'à la
//	                       mort écrite.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// creationsDuSlot rend les créations de corps lues du slot, triées par instant (construit à la première demande).
func (r *remplissage) creationsDuSlot(slot uint32) []grammar.BipedCreation {
	if r.creationsParSlot == nil {
		r.creationsParSlot = map[uint32][]grammar.BipedCreation{}
		for _, c := range r.creations {
			r.creationsParSlot[c.Slot] = append(r.creationsParSlot[c.Slot], c)
		}
		for s, cs := range r.creationsParSlot {
			slices.SortStableFunc(cs, func(a, b grammar.BipedCreation) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
			r.creationsParSlot[s] = cs
		}
	}
	return r.creationsParSlot[slot]
}

// derniereCreation rend la dernière création du slot au plus tard à `tUS`, et l'instant de la suivante
// (0 quand il n'y en a pas).
func (r *remplissage) derniereCreation(slot uint32, tUS uint64) (grammar.BipedCreation, uint64, bool) {
	cs := r.creationsDuSlot(slot)
	i := -1
	for k, c := range cs {
		if c.TimestampUS <= tUS {
			i = k
		}
	}
	if i < 0 {
		return grammar.BipedCreation{}, 0, false
	}
	var suivante uint64
	if i+1 < len(cs) {
		suivante = cs[i+1].TimestampUS
	}
	return cs[i], suivante, true
}

// uniteEstUnCorps dit si l'unité de l'enregistrement a la vie d'un corps (cf. l'en-tête).
func (r *remplissage) uniteEstUnCorps(e grammar.FireEvent) bool {
	if !e.Unit.Present {
		return false
	}
	tr := r.tracks[e.Unit.Slot]
	cs := r.creationsDuSlot(e.Unit.Slot)
	if len(cs) == 0 {
		return tr.n() > 0
	}
	// La création de la génération de l'unité : la plus récente au plus tard au tir, sinon la première.
	debut, fin, trouve := uint64(0), uint64(0), false
	for k, c := range cs {
		if c.Generation != e.Unit.Gen {
			continue
		}
		if trouve && c.TimestampUS > e.TimestampUS {
			break
		}
		debut, fin, trouve = c.TimestampUS, 0, true
		if k+1 < len(cs) {
			fin = cs[k+1].TimestampUS
		}
	}
	if !trouve {
		return false
	}
	for i := 0; i < tr.n(); i++ {
		if ts := tr.ts(i); ts >= debut && (fin == 0 || ts < fin) && tr.pt(i).HasWorld {
			return true
		}
	}
	return false
}

// corpsDeLaCreation place le tir sur le corps de son unité quand cette unité est la dernière création du
// slot avant le tir : sur la vie du corps qui couvre l'instant, sinon sur le dernier échantillon de sa
// dernière vie finie avant le tir (le corps mort reste où il est tombé).
func (r *remplissage) corpsDeLaCreation(e grammar.FireEvent) (grammar.BipedPosition, string, bool) {
	t := e.TimestampUS
	c, _, ok := r.derniereCreation(e.Unit.Slot, t)
	if !ok || c.Generation != e.Unit.Gen {
		return grammar.BipedPosition{}, "", false
	}
	tr := r.tracks[e.Unit.Slot]
	if tr.n() == 0 {
		return grammar.BipedPosition{}, "", false
	}
	var avant *lifeSpan
	vies := r.viesDe(e.Unit.Slot)
	for i := range vies {
		l := &vies[i]
		if l.to < int64(c.TimestampUS) { //nolint:gosec // horloge du film
			continue
		}
		switch {
		case l.from <= int64(t) && int64(t) <= l.to: //nolint:gosec // horloge du film
			return entreLesEchantillons(tr, *l, t)
		case l.to < int64(t): //nolint:gosec // horloge du film
			avant = l
		}
	}
	if avant == nil {
		return grammar.BipedPosition{}, "", false
	}
	return echantillonA(tr, uint64(avant.to)) //nolint:gosec // horloge du film
}

// parLaVieDuJoueur place le tir sur le corps que désigne l'index du tireur et dont la vie PUBLIÉE couvre la
// frame du tir. Le candidat dont l'échantillon est le plus proche dans le temps l'emporte, puis le plus
// petit slot. Rend ce candidat ; `plusieurs` dit que deux slots du joueur pouvaient porter le tir (le choix est
// un départage, que l'appelant compte).
func (r *remplissage) parLaVieDuJoueur(e grammar.FireEvent) (best candidatDeTir, plusieurs, trouve bool) {
	pi := max(e.FilmIndex, -1)
	if pi < 0 || len(r.fenetres) == 0 {
		return candidatDeTir{}, false, false
	}
	t := e.TimestampUS
	frame, _ := r.pose.instant(t)
	candidats := 0
	for _, slot := range r.occ.slotsDe(pi, int64(t)) { //nolint:gosec // horloge du film
		if !r.vieePubliee(slot, frame) {
			continue
		}
		p, source, ok := r.echantillonDeLaVie(slot, t)
		if !ok {
			continue
		}
		c := candidatDeTir{slot: slot, p: p, source: source, ecart: absDiffU64(p.TimestampUS, t)}
		candidats++
		if !trouve || c.ecart < best.ecart || (c.ecart == best.ecart && c.slot < best.slot) {
			best, trouve = c, true
		}
	}
	return best, candidats > 1, trouve
}

// vieePubliee dit qu'une piste publiée du slot couvre la frame (fin à zéro : vie ouverte).
func (r *remplissage) vieePubliee(slot uint32, frame int) bool {
	for _, f := range r.fenetres {
		if f.Slot == slot && frame >= f.StartFrame && (f.EndFrame == 0 || frame <= f.EndFrame) {
			return true
		}
	}
	return false
}

// echantillonDeLaVie rend la position du slot à `tUS` : interpolée dans la vie interne qui couvre
// l'instant, sinon l'échantillon le plus proche (le corps de la vie publiée est encore là après le
// dernier échantillon).
func (r *remplissage) echantillonDeLaVie(slot uint32, tUS uint64) (grammar.BipedPosition, string, bool) {
	tr := r.tracks[slot]
	if tr.n() == 0 {
		return grammar.BipedPosition{}, "", false
	}
	for _, l := range r.viesDe(slot) {
		if l.from <= int64(tUS) && int64(tUS) <= l.to { //nolint:gosec // horloge du film
			return entreLesEchantillons(tr, l, tUS)
		}
	}
	return echantillonA(tr, tUS)
}

// designeUneViePubliee dit que l'index du tireur désigne un corps dont la vie publiée couvre le tir.
func (r *remplissage) designeUneViePubliee(e grammar.FireEvent) bool {
	_, _, ok := r.parLaVieDuJoueur(e)
	return ok
}
