package replay

// zoom_lives.go — LES VIES QUE LA LUNETTE LIT. Un joueur immobile n ecrit aucune position, parfois plusieurs secondes
// avant sa mort : la derniere position n est pas la fin de sa vie. Le film ecrit en revanche la naissance du corps
// suivant du slot, et c est elle qui borne.

import (
	"math"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// scopeLives fait des sejours de positions (ordonnes par slot puis instant) des vies qui finissent a la naissance
// suivante du slot. Un trou sans naissance joint ses deux sejours ; un slot dont aucune naissance n est lue garde ses
// trous pour fins. La derniere vie d un slot n a pas de fin.
func scopeLives(sejours []lifeSpan, naissances []grammar.BipedCreation) []lifeSpan {
	nes := map[uint32][]int64{}
	for _, n := range naissances {
		nes[n.Slot] = append(nes[n.Slot], int64(n.TimestampUS)) //nolint:gosec // horloge du film
	}
	for _, ts := range nes {
		slices.Sort(ts)
	}
	out := make([]lifeSpan, 0, len(sejours))
	for _, l := range sejours {
		if n := len(out); n > 0 && out[n-1].slot == l.slot {
			avant, ts := &out[n-1], nes[l.slot]
			i, _ := slices.BinarySearch(ts, avant.to+1) // la premiere naissance apres la derniere position
			switch {
			case i < len(ts) && ts[i] <= l.from:
				avant.to = ts[i] - 1
			case len(ts) > 0:
				avant.to = l.to
				continue
			default:
				avant.to = l.from - 1
			}
		}
		out = append(out, l)
	}
	for i := range out {
		if i+1 == len(out) || out[i+1].slot != out[i].slot {
			out[i].to = math.MaxInt64
		}
	}
	return out
}
