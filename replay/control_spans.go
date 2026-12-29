package replay

// control_spans.go — LES COMMANDES D ARME TENUES A PIED (`controlSpans[]`) : le mode alternatif de l arme, lu dans les drapeaux
// de l entree de controle ([types.ControlAltMode]), et la gachette tenue d une arme a CHARGE.
//
// Idee et forme de llampwall (voir NOTICE.md) ; la pose est celle des commandes tenues ([controlStanceInputs.publier]) : un
// intervalle par vie publiee de l occupant de la place, muet sur les passages que la lecture n a pas atteints et pendant un
// episode de vehicule, ou le meme bit commande autre chose.
//
// LE MODE ALTERNATIF GARDE SA VALEUR QUAND L ARME CHANGE : l intervalle dit que le mode est mis, pas qu une arme a deux
// modes est en main. Le lecteur ne s en sert qu avec une telle arme.
//
// LA GACHETTE ne se publie que pour une arme a charge en main au debut de l intervalle ([armesACharge]) : la tenir charge le
// tir, que le relachement fait partir (`shots[].secondBarrel` quand la charge est complete). Une arme a tir continu a ses
// rafales (`bursts[]`), et la gachette d une autre arme ne dit pas une charge.
//
// MESURE sur 63 films : 131 des 136 tirs du second canon de ces deux armes a pied tombent a la fin d une gachette publiee ; sur
// 212 gachettes, 170 finissent sur un tir (131 charges, 39 relaches avant), les autres sans tir lu.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// controlSpanTrigger est le genre d une gachette tenue sur une arme a charge.
const controlSpanTrigger = "trigger"

// armesACharge sont les familles d arme dont la gachette tenue charge le tir.
var armesACharge = map[uint32]bool{
	0xc3542946: true, // Pistolet a plasma
	0xc30d87c7: true, // Ravageur
}

// ControlSpan est UN intervalle d une commande d arme tenue a pied, dans une vie.
type ControlSpan struct {
	// Kind est le genre : `altMode` ou `trigger`.
	Kind string `json:"kind"`
	// Slot designe la Track, donc une vie.
	Slot uint32 `json:"slot"`
	// T0 et T1 sont la premiere et la derniere frame (axe de `Point.T`) ; Ms0 et Ms1 les bornes en millisecondes depuis la frame 0.
	T0  int   `json:"t0"`
	T1  int   `json:"t1"`
	Ms0 int64 `json:"ms0"`
	Ms1 int64 `json:"ms1"`
}

// ControlSpanCoverage compte les commandes d arme lues et publiees, par genre.
type ControlSpanCoverage struct {
	// Recorded : les commandes lues, avant la pose sur les vies (pour `trigger`, les gachettes principales de toutes les
	// armes et de tous les sieges) ; Published : les intervalles publies. Une commande peut en
	// donner plusieurs (deux vies, un trou de lecture, un episode de vehicule) ou aucun.
	Recorded  map[string]int `json:"recorded,omitempty"`
	Published map[string]int `json:"published,omitempty"`
}

// regleDesPlages : a pied seulement, bornes a la milliseconde.
var regleDesPlages = regleDeGenre{sansVehicule: true, avecMs: true}

// buildControlSpans pose le mode alternatif (`in.holds`) et les gachettes (`rafales`) sur les vies ; `enMain` rend la famille
// de l arme de l emplacement que la rafale designe, dans la main d un slot a une frame.
func buildControlSpans(in controlStanceInputs, rafales []types.ContinuousFireBurst,
	enMain func(slot uint32, fr, arme int) (uint32, bool)) ([]ControlSpan, ControlSpanCoverage) {
	cov := ControlSpanCoverage{Recorded: map[string]int{}, Published: map[string]int{}}
	rides := ridesParSlot(in.vehicles)
	var out []ControlSpan
	poser := func(h types.ControlHold, admise func(Stance) bool) {
		cov.Recorded[h.Kind]++
		var poses []Stance
		in.publier(h, regleDesPlages, rides, &poses)
		for _, s := range poses {
			if admise(s) {
				cov.Published[s.Kind]++
				out = append(out, ControlSpan{Kind: s.Kind, Slot: s.Slot, T0: s.T0, T1: s.T1, Ms0: *s.Ms0, Ms1: *s.Ms1})
			}
		}
	}
	for _, h := range in.holds {
		if h.Kind == types.ControlAltMode {
			poser(h, func(Stance) bool { return true })
		}
	}
	for _, r := range rafales {
		if r.Hand != 0 || r.Barrel || r.Input != 0 {
			continue
		}
		h := types.ControlHold{Kind: controlSpanTrigger, FilmIndex: r.FilmIndex, StartUS: r.StartUS, EndUS: r.EndUS,
			StartBound: r.StartBound, EndBound: r.EndBound, Holes: r.Holes}
		debut := in.pont.clock.frame(r.StartUS)
		poser(h, func(s Stance) bool {
			fam, ok := enMain(s.Slot, debut, r.Weapon)
			return ok && armesACharge[fam]
		})
	}
	slices.SortStableFunc(out, func(a, b ControlSpan) int {
		return cmp.Or(cmp.Compare(a.Ms0, b.Ms0), cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.Kind, b.Kind))
	})
	return out, cov
}

// poserLesPlagesDeControle publie `controlSpans[]` et sa couverture, APRES les vehicules, les dotations et les prises.
func (a *assemblage) poserLesPlagesDeControle() {
	if !a.opt.ContinuousFireStats.Scanned {
		return
	}
	places := a.tireursDesPlaces()
	mains := fireBurstBoard{dotations: dotationsParSlot(a.doc.Loadouts), prises: prisesParSlot(a.doc.WeaponChanges)}
	in := controlStanceInputs{holds: a.opt.ControlHolds, stats: a.opt.ControlHoldStats, tracks: a.doc.Tracks, vehicles: a.doc.Vehicles,
		pont: pontDesPlaces{occ: a.reg.Occupants(), places: places.sieges, lues: &places.lues,
			clock: replayClock{origin: a.origin, step: a.step, frames: a.doc.FrameCount, fb: a.opt.Fallbacks}}}
	if in.pont.clock.step == 0 {
		return
	}
	spans, cov := buildControlSpans(in, a.opt.ContinuousFire, mains.familleEnMain)
	a.doc.ControlSpans, a.doc.Coverage.ControlSpans = spans, &cov
}
