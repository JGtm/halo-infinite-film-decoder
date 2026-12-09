package replay

// lives_unites.go — LE TIR D'UNE UNITE DIT QUE LE CORPS EST LA, quand les générations de corps informent.
//
// Un enregistrement de tir porte l'unité de son tireur : le slot ET la génération du corps. Si ce corps est
// celui des séjours de part et d'autre d'un trou de réplication, le trou est une lacune de la même vie : le
// film écrit que ce corps tire pendant le trou. Après le dernier séjour, un tir du même corps prouve la vie
// jusqu'à lui.
//
// LA GÉNÉRATION N'INFORME QUE SI LE FILM LA FAIT VARIER. Sur un film où toutes les générations valent 1, un tir
// ne prouve pas que c'est le même corps (le slot recyclé porterait la même paire) : la lecture ne s'applique
// pas. La condition se lit sur ce que le film écrit, une fois pour le film : au moins un slot porte deux
// générations distinctes, parmi les créations de corps et les unités des tirs.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// tirDUnite est l'instant et l'unité (génération du corps) d'un enregistrement de tir.
type tirDUnite struct {
	t   uint64
	gen uint32
}

// unitesDesTirs porte les créations de corps et les tirs par unité, pour juger si un tir est du corps d'une vie.
type unitesDesTirs struct {
	// informatives : au moins un slot du film porte deux générations distinctes.
	informatives bool
	creations    map[uint32][]grammar.BipedCreation // triées par instant
	tirs         map[uint32][]tirDUnite             // triés par instant
}

// nouvellesUnitesDesTirs range les créations et les tirs qui nomment une unité, par slot.
func nouvellesUnitesDesTirs(creations []grammar.BipedCreation, tirs []FireEventRef) unitesDesTirs {
	u := unitesDesTirs{creations: map[uint32][]grammar.BipedCreation{}, tirs: map[uint32][]tirDUnite{}}
	generations := map[uint32]map[uint32]bool{}
	voir := func(slot, gen uint32) {
		if generations[slot] == nil {
			generations[slot] = map[uint32]bool{}
		}
		generations[slot][gen] = true
		if len(generations[slot]) > 1 {
			u.informatives = true
		}
	}
	for _, c := range creations {
		u.creations[c.Slot] = append(u.creations[c.Slot], c)
		voir(c.Slot, c.Generation)
	}
	for _, e := range tirs {
		if e.Unit.Present {
			u.tirs[e.Unit.Slot] = append(u.tirs[e.Unit.Slot], tirDUnite{t: e.TimestampUS, gen: e.Unit.Gen})
			voir(e.Unit.Slot, e.Unit.Gen)
		}
	}
	for s := range u.creations {
		slices.SortStableFunc(u.creations[s], func(a, b grammar.BipedCreation) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	}
	for s := range u.tirs {
		slices.SortStableFunc(u.tirs[s], func(a, b tirDUnite) int { return cmp.Compare(a.t, b.t) })
	}
	return u
}

// corpsA rend la dernière création du slot au plus tard à `tUS`.
func (u unitesDesTirs) corpsA(slot uint32, tUS int64) (grammar.BipedCreation, bool) {
	var best grammar.BipedCreation
	trouve := false
	for _, c := range u.creations[slot] {
		if int64(c.TimestampUS) > tUS { //nolint:gosec // horloge du film
			break
		}
		best, trouve = c, true
	}
	return best, trouve
}

// tirsDuCorps rend les instants des tirs de l'unité (slot, génération du corps) dans ]de, a[, sans qu'aucune
// autre création du slot ne les sépare de ce corps. Vide quand les générations n'informent pas.
func (u unitesDesTirs) tirsDuCorps(slot uint32, de, a int64) []uint64 {
	if !u.informatives {
		return nil
	}
	corps, ok := u.corpsA(slot, de)
	if !ok {
		return nil
	}
	var out []uint64
	for _, t := range u.tirs[slot] {
		ti := int64(t.t) //nolint:gosec // horloge du film
		if ti <= de || ti >= a || t.gen != corps.Generation {
			continue
		}
		if c, ok := u.corpsA(slot, ti); ok && c.TimestampUS == corps.TimestampUS {
			out = append(out, t.t)
		}
	}
	return out
}

// tirDansLeTrou dit qu'un tir du corps des deux séjours tombe dans le trou qui les sépare.
func (u unitesDesTirs) tirDansLeTrou(prec, suiv lifeSpan) bool {
	return len(u.tirsDuCorps(prec.slot, prec.to, suiv.from)) > 0
}

// dernierTirDuCorps rend l'instant du dernier tir du corps de la vie `l` avant `avant` (microsecondes).
func (u unitesDesTirs) dernierTirDuCorps(l lifeSpan, avant int64) (uint64, bool) {
	ts := u.tirsDuCorps(l.slot, l.to, avant)
	if len(ts) == 0 {
		return 0, false
	}
	return ts[len(ts)-1], true
}

// CoupuresContredites : les coupures de vie que le tir du même corps contredit (publiées par la santé du pont).
func (r IdentityRegistry) CoupuresContredites() int { return r.own.CutsContradicted }
