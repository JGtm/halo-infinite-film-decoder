package replay

// grenade_swaps.go — LES CHANGEMENTS DE GRENADE DU JOUEUR.
//
// Le jeu n'a qu'un bouton de lancer : un joueur qui porte deux types choisit d'abord. Ce choix change la
// grenade sélectionnée (i47) sans changer aucun compteur, et le film envoie alors la sélection seule. L'axe
// des grenades portées (grenade_reads.go) est un axe de COMPTEURS et écarte un tel record ; il se publie ici.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// GrenadeSwap est une sélection que le film envoie seule.
type GrenadeSwap struct {
	// T est la frame, sur l'axe de Point.T ; Ms l'instant du film, en millisecondes depuis l'origine.
	T    int    `json:"t"`
	Ms   int64  `json:"ms"`
	Slot uint32 `json:"slot"`
	// Gs est le RANG désormais sélectionné, un index de ReplayDocument.GrenadeLabels. Sans `omitempty` :
	// 0 est un type.
	Gs int `json:"gs"`
}

// buildGrenadeSwaps publie, dans l'ordre du film, les sélections envoyées sans compteurs pour les vies
// publiées.
func buildGrenadeSwaps(
	deltas []types.InventoryDelta, published map[uint32]bool, origin, step uint64,
) []GrenadeSwap {
	if step == 0 {
		return nil
	}
	var out []GrenadeSwap
	for _, d := range deltas {
		if d.TimestampUS < origin || d.Grenades != nil || !d.SelRead || d.Sel == grammar.InventoryDeltaNoSel ||
			!published[d.Slot] {
			continue
		}
		out = append(out, GrenadeSwap{
			T: int((d.TimestampUS - origin) / step), Ms: int64((d.TimestampUS - origin) / fullRateTimeUnitUS),
			Slot: d.Slot, Gs: d.Sel})
	}
	return out
}
