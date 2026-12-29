package replay

// zoom_causes.go — LES FINS DE LUNETTE QUE LES BASCULES NE PORTENT PAS.
//
// LA MORT est lue : la sante du porteur tombe a zero.
//
// LE COUP ET LE CHANGEMENT D ARME sont DEDUITS de la regle du jeu, le film n ecrivant aucune sortie pour eux (replis
// `repli_lunette_sortie_au_coup` et `repli_lunette_sortie_au_changement_d_arme`). Un coup sort de la lunette quand il
// retire quelque chose (un des deux montants du message est positif), que son degat n est pas
// [weaponcanon.DegatQuiLaisseLaLunette] et que l arme en main est dans la table de [weaponcanon.UnCoupSortDeLaLunette].
// Ranger l arme en main sort de la lunette quelle que soit l arme. Regle relevee par llampwall (voir NOTICE.md).

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/weaponcanon"
)

// scopeCut est UNE fin possible de la lunette d un slot.
type scopeCut struct {
	ts    uint64
	cause causeDeFinDeLunette
	// armeInconnue : un coup dont le film ne dit pas l arme qu il atteint.
	armeInconnue bool
}

// scopeCuts porte les coupes par slot, triees par instant puis par cause (la mort d abord).
type scopeCuts map[uint32][]scopeCut

// compareInstants compare deux instants de l horloge du film.
func compareInstants(a, b uint64) int { return cmp.Compare(a, b) }

// scopeCutsOf rassemble les morts, les changements d arme et les coups qui peuvent fermer une lunette.
func scopeCutsOf(in FilmInputs, lives []lifeSpan) scopeCuts {
	out := scopeCuts{}
	for _, v := range in.Vitals {
		if !v.Birth && v.Health == 0 {
			out[v.Slot] = append(out[v.Slot], scopeCut{ts: v.TimestampUS, cause: lunetteParMort})
		}
	}
	mains, fins := mainsDesSlots(in), finsDeVieParSlot(lives)
	for slot, m := range mains {
		for _, ts := range m.changements(fins[slot]) {
			out[slot] = append(out[slot], scopeCut{ts: ts, cause: lunetteParArme})
		}
	}
	for _, d := range in.Damages {
		if !coupPortant(d) {
			continue
		}
		slot := uint32(d.Victime) + decalageDesSlotsDUnite
		arme, lue := mains[slot].enMain(d.TS, fins[slot])
		if lue && !weaponcanon.UnCoupSortDeLaLunette(arme) {
			continue
		}
		out[slot] = append(out[slot], scopeCut{ts: d.TS, cause: lunetteParCoup, armeInconnue: !lue})
	}
	for _, cs := range out {
		slices.SortStableFunc(cs, func(a, b scopeCut) int {
			return cmp.Or(compareInstants(a.ts, b.ts), cmp.Compare(a.cause, b.cause))
		})
	}
	return out
}

// coupPortant dit si le message retire quelque chose a une unite nommee par un degat qui sort de la lunette.
func coupPortant(d grammar.DegatLu) bool {
	return d.AVictime && (d.Sante > 0 || d.Bouclier > 0) && (!d.ATag || d.Tag != weaponcanon.DegatQuiLaisseLaLunette)
}
