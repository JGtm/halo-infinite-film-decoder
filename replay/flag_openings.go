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
	// byBotEntry dit que cette entree designe le siege d'un bot, nomme par sa declaration ([flagEntryNames.botAt]).
	byBotEntry bool
}

// flagEntryNames nomme une prise par l'ENTREE de son entite et les plages de listage des joueurs ([objectives.EntryResolver]) :
// la meme lecture que celle qui nomme les joueurs du tableau des scores. Elle ne COMPLETE que le pont d'identite, jamais ne
// le contredit : une prise qu'il nomme garde son nom.
//
// Les plages ne listent que les humains. Un siege qu'aucune plage ne couvre a l'instant se nomme par le bot que BOT_METADATA
// declare sous ce meme index a cet instant ([BotIdentity.Declarations]), quand il est le seul et que son identifiant est lu.
type flagEntryNames struct {
	entries      *objectives.EntryResolver
	roundStartMS map[int]int
	// bots : les bots declares, par index (siege).
	bots map[int][]BotIdentity
}

// holder rend le joueur (xuid decimal, ou `bid(N.0)` d'un bot) que l'entree de l'entite `slot` nomme a `timeMS` dans la
// manche `round`, ou vide.
func (n *flagEntryNames) holder(slot, timeMS, round int) string {
	x, _ := n.holderEtSource(slot, timeMS, round)
	return x
}

// holderEtSource rend le joueur que l'entree nomme et dit s'il est un bot nomme par sa declaration.
func (n *flagEntryNames) holderEtSource(slot, timeMS, round int) (string, bool) {
	if n == nil || n.entries == nil {
		return "", false
	}
	debut := n.roundStartMS[round]
	if x, ok := n.entries.Holder(slot, timeMS, debut); ok && x != 0 {
		return strconv.FormatUint(x, 10), false
	}
	siege, us, ok := n.entries.SeatAt(slot, timeMS, debut)
	if !ok {
		return "", false
	}
	bid := n.botAt(siege, us)
	return bid, bid != ""
}

// botAt rend le `bid` du SEUL bot que BOT_METADATA declare sur le siege `siege` a l'instant `us` (horloge des paquets), ou
// vide : aucun bot, plusieurs, ou un identifiant non lu.
func (n *flagEntryNames) botAt(siege int, us uint64) string {
	var trouve []BotIdentity
	for _, b := range n.bots[siege] {
		if declareA(b, us) {
			trouve = append(trouve, b)
		}
	}
	if len(trouve) != 1 {
		return ""
	}
	return trouve[0].Bid()
}

// declareA dit qu'une declaration du bot couvre l'instant `us` : premier paquet inclus, fin exclue, fin nulle = encore
// declare au dernier paquet.
func declareA(b BotIdentity, us uint64) bool {
	for _, d := range b.Declarations {
		if d[0] <= us && (d[1] == 0 || us < d[1]) {
			return true
		}
	}
	return false
}

// botsParSiege range les bots declares par index (siege).
func botsParSiege(bots []BotIdentity) map[int][]BotIdentity {
	if len(bots) == 0 {
		return nil
	}
	out := map[int][]BotIdentity{}
	for _, b := range bots {
		out[b.FilmIndex] = append(out[b.FilmIndex], b)
	}
	return out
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
			o.xuid, o.byBotEntry = names.holderEtSource(e.Slot, e.TimeMS, round)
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
	return &flagEntryNames{entries: r, roundStartMS: objectives.RoundStartsMS(recs), bots: botsParSiege(opt.Bots)}
}
