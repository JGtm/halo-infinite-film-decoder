package replay

// zoom_state.go — LA RECONSTRUCTION DE L'ETAT DE LUNETTE, ET POURQUOI ELLE NE REPOSE PAS SUR
// LES SEULS EVENEMENTS DE SORTIE.
//
// # L'OBJECTION QUI A FAIT CE FICHIER
//
// Reconstruire « a la lunette » en appariant chaque entree a sa sortie suppose qu'on lit TOUTES
// les sorties. Or on dezoome de beaucoup de facons : en mourant, en subissant des degats, en
// changeant d'arme, en lancant une grenade. Faire dependre l'etat de la capture exhaustive de
// tous ces evenements est fragile par construction — un decodeur qui n'a qu'une seule source de
// fermeture se trompe des qu'elle manque.
//
// # CE QUI FERME UNE PERIODE, L ECRIT D ABORD
//
//  1. L EVENEMENT DE SORTIE, quand il est lu : la periode finit a son instant, et aucune regle deduite ne la raccourcit.
//  2. LA MORT ECRITE (sante tombee a zero) et LA FIN DE VIE du slot (la naissance suivante, zoom_lives.go).
//  3. UNE NOUVELLE ENTREE du meme slot : la periode precedente est close, meme si on n a pas lu quand.
//  4. LES SORTIES QUE LE FILM N ECRIT PAS, deduites de la regle du jeu : un coup recu et un changement d arme
//     (zoom_causes.go). Ce sont des replis nommes et comptes, ouverts seulement sans sortie ecrite.
//  5. LE PLAFOND DE MAINTIEN, en dernier recours. Il ne ferme rien : il fait CESSER D AFFIRMER.

import (
	"slices"
	"sort"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// ScopeCoverage compte les periodes de lunette reconstruites, par ce qui a ferme chacune.
type ScopeCoverage struct {
	Published int `json:"published"`
	// ByExit : la sortie ecrite par le film. ByDeath : la mort ecrite. ByLifeEnd : la naissance suivante du slot.
	// ByNextScopeIn : une nouvelle entree. ByHoldCap : le plafond de maintien, faute de toute autre cause.
	ByExit        int `json:"byExit"`
	ByDeath       int `json:"byDeath"`
	ByLifeEnd     int `json:"byLifeEnd"`
	ByNextScopeIn int `json:"byNextScopeIn"`
	ByHoldCap     int `json:"byHoldCap"`
	// ByHit et ByWeaponChange : les sorties DEDUITES de la regle du jeu (replis).
	ByHit          int `json:"byHit"`
	ByWeaponChange int `json:"byWeaponChange"`
}

// causeDeFinDeLunette dit ce qui ferme une periode.
type causeDeFinDeLunette int

const (
	lunetteParSortie causeDeFinDeLunette = iota
	lunetteParMort
	lunetteParArme
	lunetteParCoup
	lunetteParVie
	lunetteParEntree
	lunetteParPlafond
)

func (c *ScopeCoverage) compter(cause causeDeFinDeLunette) {
	c.Published++
	*[...]*int{&c.ByExit, &c.ByDeath, &c.ByWeaponChange, &c.ByHit, &c.ByLifeEnd, &c.ByNextScopeIn, &c.ByHoldCap}[cause]++
}

// zoomPeriode est un intervalle « a la lunette » reconstruit pour un slot, en microsecondes : `debut` inclus, `fin` EXCLUE.
type zoomPeriode struct {
	debut, fin uint64
	niveau     int
	cause      causeDeFinDeLunette
}

// buildScopedLookup reconstruit les periodes de lunette et rend la fonction de consultation posee dans `Options.Scoped`
// (pour un slot et un instant, le palier en vigueur, 0 = pas a la lunette) avec leur couverture. `evts` est dans
// l ordre du film ; `lives` borne chaque periode a sa vie ([scopeLives]) ; `coupes` sont les fins que les sorties ne
// portent pas ([scopeCutsOf]).
func buildScopedLookup(
	evts []grammar.ZoomEvent, lives []lifeSpan, coupes scopeCuts, holdUS uint64,
) (func(uint32, uint64) int, ScopeCoverage) {
	parSlot := periodesDeLunette(evts, lives, coupes, holdUS)
	var cov ScopeCoverage
	for _, ps := range parSlot {
		for _, p := range ps {
			cov.compter(p.cause)
		}
	}
	return func(slot uint32, ts uint64) int {
		ps := parSlot[slot]
		i := sort.Search(len(ps), func(i int) bool { return ps[i].fin > ts })
		if i < len(ps) && ts >= ps[i].debut {
			return ps[i].niveau
		}
		return 0
	}, cov
}

// periodesDeLunette rend, par slot, les periodes de lunette triees.
func periodesDeLunette(evts []grammar.ZoomEvent, lives []lifeSpan, coupes scopeCuts, holdUS uint64) map[uint32][]zoomPeriode {
	fins := finsDeVieParSlot(lives)
	lues := map[uint32][]grammar.ZoomEvent{}
	for _, e := range evts {
		lues[e.Slot] = append(lues[e.Slot], e)
	}
	out := map[uint32][]zoomPeriode{}
	for slot, es := range lues {
		var ps []zoomPeriode
		for i, e := range es {
			// LE DERNIER MESSAGE D UN TICK TIENT : un film peut ecrire deux fois la meme entree sur un tick.
			if !e.Scoped() || i+1 < len(es) && es[i+1].TimestampUS == e.TimestampUS {
				continue
			}
			b := bornesDeLunette{entree: e, finDeVie: finApres(fins[slot], e.TimestampUS)}
			if i+1 < len(es) {
				b.suite = &es[i+1]
			}
			p := b.periode(coupes[slot], holdUS)
			if p.fin > p.debut {
				ps = append(ps, p)
			}
		}
		trierPeriodesDeLunette(ps)
		out[slot] = ps
	}
	return out
}

// bornesDeLunette est une entree avec ce qui la suit : le message suivant du slot (nil : aucun) et la fin de la vie en
// cours (0 : inconnue).
type bornesDeLunette struct {
	entree   grammar.ZoomEvent
	suite    *grammar.ZoomEvent
	finDeVie uint64
}

// sortieEcrite dit que le message suivant est la sortie de cette entree.
func (b bornesDeLunette) sortieEcrite() bool { return b.suite != nil && !b.suite.Scoped() }

// sortieProuvee dit que le film prouve, sans dire quand, qu on a quitte la lunette avant le message suivant : une
// nouvelle entree a un palier qui ne monte pas, dans la meme vie.
func (b bornesDeLunette) sortieProuvee() bool {
	return b.suite != nil && b.suite.Scoped() && b.suite.Level <= b.entree.Level &&
		(b.finDeVie == 0 || b.suite.TimestampUS <= b.finDeVie)
}

// ecrite rend la fin que les bascules et la vie imposent, avant toute coupe.
func (b bornesDeLunette) ecrite(holdUS uint64) zoomPeriode {
	p := zoomPeriode{debut: b.entree.TimestampUS, niveau: b.entree.Level}
	switch {
	case b.sortieEcrite():
		p.fin, p.cause = b.suite.TimestampUS, lunetteParSortie
	case b.suite != nil && b.suite.TimestampUS <= p.debut+holdUS:
		p.fin, p.cause = b.suite.TimestampUS, lunetteParEntree
	default:
		p.fin, p.cause = p.debut+holdUS, lunetteParPlafond
	}
	if b.finDeVie > p.debut && b.finDeVie < p.fin {
		p.fin, p.cause = b.finDeVie, lunetteParVie
	}
	return p
}

// periode ferme l entree : la premiere coupe recevable avant la fin ecrite l emporte sur elle.
func (b bornesDeLunette) periode(coupes []scopeCut, holdUS uint64) zoomPeriode {
	p := b.ecrite(holdUS)
	i, _ := slices.BinarySearchFunc(coupes, p.debut, func(c scopeCut, ts uint64) int { return compareInstants(c.ts, ts) })
	for _, c := range coupes[i:] {
		if c.ts > p.fin || c.ts == p.fin && p.cause == lunetteParSortie {
			break
		}
		if b.recevable(c) {
			p.fin, p.cause = c.ts, c.cause
			break
		}
	}
	return p
}

// recevable dit si la coupe ferme cette entree. La mort est un fait ecrit : elle ferme toujours. Les deux regles
// deduites ne s ouvrent que sans sortie ecrite.
func (b bornesDeLunette) recevable(c scopeCut) bool {
	switch {
	case c.cause == lunetteParMort:
		return true
	case b.sortieEcrite():
		return false
	case c.cause == lunetteParArme:
		return c.ts > b.entree.TimestampUS // l entree du tick du changement est celle de la nouvelle arme
	default:
		return !c.armeInconnue || b.sortieProuvee()
	}
}

// finsDeVieParSlot rend, par slot, les fins de vie TRIEES. Un slot est reutilise apres
// reapparition : garder une seule fin melangerait deux vies, d'ou la liste.
func finsDeVieParSlot(lives []lifeSpan) map[uint32][]uint64 {
	out := map[uint32][]uint64{}
	for _, l := range lives {
		out[l.slot] = append(out[l.slot], uint64(l.to))
	}
	for s, fs := range out {
		slices.Sort(fs)
		out[s] = fs
	}
	return out
}

// finApres rend la premiere fin de vie a partir de `ts`, ou 0 si aucune — c'est la fin de la vie
// EN COURS a cet instant, la seule qui puisse fermer une periode ouverte alors.
func finApres(fins []uint64, ts uint64) uint64 {
	i := sort.Search(len(fins), func(i int) bool { return fins[i] >= ts })
	if i < len(fins) {
		return fins[i]
	}
	return 0
}

// poserLaLunette pose `Options.Scoped`, sa couverture et les comptes des deux replis. Sans bascule lue, rien.
func (in FilmInputs) poserLaLunette(opt *Options) {
	vies := scopeLives(buildLifeSpans(indexBySlot(in.Positions)), in.BipedCreations)
	look, cov := buildScopedLookup(in.ZoomEvents, vies, scopeCutsOf(in, vies), zoomHoldUS)
	opt.Scoped, opt.scope = look, nil
	if len(in.ZoomEvents) == 0 {
		return
	}
	opt.scope = &cov
	opt.Fallbacks.DeclencheN(fallback.NomLunetteSortieAuCoup, cov.ByHit)
	opt.Fallbacks.DeclencheN(fallback.NomLunetteSortieAuChangementDArme, cov.ByWeaponChange)
}
