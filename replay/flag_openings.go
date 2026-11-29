package replay

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// flag_openings.go — LES PRISES DU DRAPEAU, AVANT TOUT BORNAGE : l'oracle des evenements nommes, le joueur qui les tient
// (le pont d'identite, complete par l'entree de l'entite), et leur ordre.

// flagOpening est une prise, avant tout bornage.
type flagOpening struct {
	slot int
	// round est la manche de la prise ([objectives.RoundIdentity.RoundAt]) : le slot statborg est
	// reattribue d une manche a l autre, et les fermoirs PAR SLOT ne valent que dans la manche.
	round int
	xuid  string
	t0    int64 // horloge du MATCH, ms
	steal bool
	// byEntry dit que le joueur est nomme par l'entree de l'entite ([flagEntryNames]) et non par le pont d'identite.
	byEntry bool
}

// flagEntryNames nomme une prise par l'ENTREE de son entite et les plages de listage des joueurs ([objectives.EntryResolver]) :
// la meme lecture que celle qui nomme les joueurs du tableau des scores. Elle ne COMPLETE que le pont d'identite, jamais ne
// le contredit : une prise qu'il nomme garde son nom.
type flagEntryNames struct {
	entries      *objectives.EntryResolver
	roundStartMS map[int]int
}

// holder rend le joueur (xuid decimal) que l'entree de l'entite `slot` nomme a `timeMS` dans la manche `round`, ou vide.
func (n *flagEntryNames) holder(slot, timeMS, round int) string {
	if n == nil || n.entries == nil {
		return ""
	}
	x, ok := n.entries.Holder(slot, timeMS, n.roundStartMS[round])
	if !ok || x == 0 {
		return ""
	}
	return strconv.FormatUint(x, 10)
}

// flagOpenings rend les prises de l'oracle, par (MANCHE, SLOT statborg), fusionnees et triees.
func flagOpenings(evs []objectives.NamedEvent, identity objectives.RoundIdentity, names *flagEntryNames) []flagOpening {
	bySlot := map[flagRoundSlot][]flagOpening{}
	for _, e := range evs {
		steal := e.Stat == objectives.StatFlagSteals
		if e.Stat != objectives.StatFlagGrabs && !steal {
			continue
		}
		round, ok := identity.RoundAt(e.TimeMS)
		if !ok {
			continue // instant anterieur a toute manche : la prise n a ni manche ni porteur
		}
		k := flagRoundSlot{round: round, slot: e.Slot}
		o := flagOpening{slot: e.Slot, round: k.round, xuid: identity.At(e.Slot, e.TimeMS), t0: int64(e.TimeMS), steal: steal}
		if o.xuid == "" {
			o.xuid = names.holder(e.Slot, e.TimeMS, round)
			o.byEntry = o.xuid != ""
		}
		bySlot[k] = append(bySlot[k], o)
	}
	var out []flagOpening
	for _, ops := range bySlot {
		slices.SortStableFunc(ops, func(a, b flagOpening) int { return cmp.Compare(a.t0, b.t0) })
		for _, o := range ops {
			if n := len(out); n > 0 && out[n-1].slot == o.slot && out[n-1].round == o.round &&
				o.t0-out[n-1].t0 <= flagGrabMergeMS {
				// Un vol l'emporte sur une prise jumelle : c'est lui qui dit d'ou vient le
				// drapeau (du socle), et l'attribution en depend.
				out[n-1].steal = out[n-1].steal || o.steal
				continue
			}
			out = append(out, o)
		}
	}
	sortFlagOpenings(out)
	return out
}

// sortFlagOpenings pose un ordre TOTAL (instant, puis slot) : sans lui, le parcours de map
// rendrait une sortie differente a chaque execution.
func sortFlagOpenings(ops []flagOpening) {
	slices.SortStableFunc(ops, func(a, b flagOpening) int {
		return cmp.Or(cmp.Compare(a.t0, b.t0), cmp.Compare(a.slot, b.slot))
	})
}

// flagEntryNamesOf rend les noms par l'entree des prises du film, ou nil quand les entrees du tableau ne se lisent pas
// ([entryResolverOf]).
func flagEntryNamesOf(opt Options, recs []types.StatRecord) *flagEntryNames {
	r := entryResolverOf(opt)
	if r == nil {
		return nil
	}
	return &flagEntryNames{entries: r, roundStartMS: objectives.RoundStartsMS(recs)}
}
