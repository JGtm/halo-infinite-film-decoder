package replay

// skull_carries_held.go — LES BORNES D'UN PORTAGE DU CRANE, DATEES PAR LE CANAL DES ARMES TENUES.
//
// Le crane d'Oddball est aussi une arme que le porteur tient : le canal des armes tenues
// (`opt.WeaponChanges`, deja balaye) date sa PRISE (transition VERS la famille) et son LACHER
// (transition DEPUIS elle), comme `bombHeldEventsOf` le fait pour la bombe. Ce sont des faits
// dates ; les tics de score, eux, ne bornent le portage que par une estimation.
//
// Les tics sont emis a la cadence du mode : le premier tic suit la prise, le dernier precede le
// lacher. L'estimation (premier tic moins une demi-fenetre, dernier tic plus une demi-fenetre)
// retarde donc sur la prise et sur le lacher. Mesure sur un film Oddball du parc : 429 ms de
// retard constant au debut (prises 446127, 456489, 460746 ms contre 446556, 456918, 461175 ms),
// 66 a 231 ms a la fin (lachers 448305, 457842 ms contre 448536, 457908 ms). Le premier ecart
// laissait la main du joueur vide entre la prise et le portage ; le second gardait le crane
// dessine apres qu'il a quitte la main.
//
// L'ESTIMATION RESTE LE REPLI NOMME : un portage sans prise (ou sans lacher) datee dans sa
// fenetre garde les bornes des tics, comme avant.

import (
	"sort"
	"strconv"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// skullHeldFamily est la famille du crane dans le canal des armes tenues (moitie haute de
// l'identifiant 64 bits), la meme que celle du manifeste `replay_labels.toml` [[objective_objects]].
const skullHeldFamily = uint32(0x0017592c)

// skullNoNext est l'instant, sur l'horloge du match, qu'aucun match n'atteint : le « portage
// suivant » d'un porteur qui n'en a pas.
const skullNoNext = 1 << 30

// skullTakeBefore rend la prise qui ouvre un portage dont le premier tic est a firstTickMS : la
// DERNIERE prise de l'arme-balle par le meme porteur a ce tic ou avant, apres la fin de son
// portage precedent (afterMS, exclu) et a moins d'un trou de fermeture ([skullTickGapMS]) du tic :
// par la regle de ce module, une prise plus ancienne appartient a une autre periode.
func skullTakeBefore(takes []int, firstTickMS, afterMS int) (int, bool) {
	best, ok := 0, false
	for _, t := range takes {
		if t <= afterMS || t > firstTickMS || firstTickMS-t > skullTickGapMS {
			continue
		}
		if !ok || t > best {
			best, ok = t, true
		}
	}
	return best, ok
}

// skullDropAfter rend le lacher qui ferme un portage dont le train de tics va de firstTickMS a
// lastTickMS et dont le porteur reprend le crane a nextStartMS (skullNoNext sans reprise) : le
// PREMIER lacher de l'arme-balle par le meme porteur dans la fenetre
// [max(firstTickMS, lastTickMS - trou), nextStartMS) que le porteur ne reprend pas avant le
// dernier tic.
//
// La fenetre n'emprunte le lacher d'aucune autre periode : un lacher d'avant le debut du train
// ferme une periode anterieure ; un lacher a plus d'un trou de fermeture avant le dernier tic ne
// peut pas etre la fin de ce train, puisque le porteur a marque des tics jusqu'au trou qui le
// suit, donc tenait encore le crane ; un lacher au prochain debut ou apres ouvre le portage
// suivant, qui le reclame.
//
// Un lacher suivi d'une PRISE du meme porteur avant le dernier tic ([takes], triees) ne ferme pas
// le portage : le porteur a repris le crane et marque encore. Seul le lacher qu'aucune reprise ne
// suit jusqu'au dernier tic est la fin. Une reprise posterieure au dernier tic ouvre un autre
// portage et ne disculpe pas le lacher. Sans prise datee, le premier lacher de la fenetre reste
// retenu : le canal ne dit alors pas qu'il y a eu reprise.
func skullDropAfter(drops, takes []int, firstTickMS, lastTickMS, nextStartMS int) (int, bool) {
	lo := max(firstTickMS, lastTickMS-skullTickGapMS)
	best, ok := 0, false
	for _, d := range drops {
		if d < lo || d >= nextStartMS || (ok && d >= best) || skullRetakenBefore(takes, d, lastTickMS) {
			continue
		}
		best, ok = d, true
	}
	return best, ok
}

// skullRetakenBefore dit si le porteur reprend le crane apres le lacher dropMS et au plus tard au
// dernier tic de son train : une prise dans ]dropMS, lastTickMS].
func skullRetakenBefore(takes []int, dropMS, lastTickMS int) bool {
	for _, t := range takes {
		if t > dropMS && t <= lastTickMS {
			return true
		}
	}
	return false
}

// skullNextStarts rend, pour chaque train (dans l'ordre de `raws`, celui des instants), le debut
// du train suivant du meme porteur ; skullNoNext pour le dernier de chaque porteur et pour un
// train que le pont ne nomme pas.
func skullNextStarts(raws []skullRawCarry) []int {
	next := make([]int, len(raws))
	nextOf := map[string]int{}
	for i := len(raws) - 1; i >= 0; i-- {
		next[i] = skullNoNext
		if raws[i].xuid == "" {
			continue
		}
		if n, ok := nextOf[raws[i].xuid]; ok {
			next[i] = n
		}
		nextOf[raws[i].xuid] = raws[i].t0MS
	}
	return next
}

// skullTakesOf date, sur l'horloge du MATCH, chaque prise du crane du canal des armes tenues, par
// xuid du porteur que le pont siege -> joueur nomme a cet instant ; une prise qu'aucun pont ne
// nomme est laissee de cote. Une re-annonce (avant et apres egaux) n'est pas une prise.
func skullTakesOf(changes []types.HeldWeaponChange, occupant func(slot uint32, matchMS int) uint64,
	deathOffsetMS int64) map[string][]int {
	return skullHeldTransitionsOf(changes, occupant, deathOffsetMS, func(ch types.HeldWeaponChange) bool {
		return ch.Family == skullHeldFamily && ch.Previous != skullHeldFamily
	})
}

// skullDropsOf est skullTakesOf dans l'autre sens : un lacher est une transition DEPUIS la famille
// du crane (le changement nomme le crane par sa famille PRECEDENTE) ; une re-annonce n'en est pas un.
func skullDropsOf(changes []types.HeldWeaponChange, occupant func(slot uint32, matchMS int) uint64,
	deathOffsetMS int64) map[string][]int {
	return skullHeldTransitionsOf(changes, occupant, deathOffsetMS, func(ch types.HeldWeaponChange) bool {
		return ch.Previous == skullHeldFamily && ch.Family != skullHeldFamily
	})
}

// skullHeldTransitionsOf est la lecture commune des deux : les changements que `keep` retient,
// dates sur l'horloge du match, ranges par xuid du porteur, tries. Nil quand rien n'est retenu.
func skullHeldTransitionsOf(changes []types.HeldWeaponChange, occupant func(slot uint32, matchMS int) uint64,
	deathOffsetMS int64, keep func(types.HeldWeaponChange) bool) map[string][]int {
	var out map[string][]int
	for _, ch := range changes {
		if !keep(ch) {
			continue
		}
		matchMS := int(int64(ch.TimestampUS)/1000 - deathOffsetMS)
		id := occupant(ch.Slot, matchMS)
		if id == 0 {
			continue
		}
		if out == nil {
			out = map[string][]int{}
		}
		xuid := strconv.FormatUint(id, 10)
		out[xuid] = append(out[xuid], matchMS)
	}
	for _, list := range out {
		sort.Ints(list)
	}
	return out
}
