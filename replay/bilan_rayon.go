package replay

// bilan_rayon.go — LES RAFALES DU RAYON DE SENTINELLE, LUES POUR LE BILAN DES TIRS.
//
// Le Rayon de Sentinelle n'ecrit aucun tir, mais la numerotation des tirs le compte (une unite par cartouche) : le saut que les
// evenements d'autres armes revelent entre deux d'entre eux contient ses coups. Une rafale publiee (`bursts[]`, arme a pied) dit quand
// le joueur tient la gachette du Rayon : un saut de numerotation que la rafale recouvre est le sien, et passe de l'arme qui le revele au
// Rayon ([compteurDeTirs.unTir]).

import (
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
)

// intervalleDeRafale est l'intervalle [debut, fin) d'une rafale, en microsecondes du film.
type intervalleDeRafale struct{ debut, fin uint64 }

// rafalesDuRayon rend, par joueur, les rafales du Rayon de Sentinelle a pied : l'arme de la rafale est de role Rayon et aucun vehicule ne
// la porte. Le tireur est le joueur de la piste de la rafale ; un bot n'a pas de bilan par piste.
func rafalesDuRayon(rafales []FireBurst, r resolveurDeTouches) map[string][]intervalleDeRafale {
	out := map[string][]intervalleDeRafale{}
	for _, b := range rafales {
		tag, ok := parseHex32(b.Weapon)
		if role, connu := precisionrules.RoleDeLArme(tag); !ok || !connu || role != precisionrules.RoleRayon || b.Vehicle != nil {
			continue
		}
		xuid, piste := unitePortee(b.Slot, b.T0, r.tracks)
		if !piste || xuid == "" {
			continue
		}
		out[xuid] = append(out[xuid], intervalleDeRafale{
			debut: r.axe.origin + uint64(b.T0)*r.axe.step,   //nolint:gosec // frame positive
			fin:   r.axe.origin + uint64(b.T1+1)*r.axe.step, //nolint:gosec // frame positive
		})
	}
	return out
}

// recouvre dit qu'une rafale de `rafales` recouvre l'intervalle ]depuis, jusque].
func recouvre(rafales []intervalleDeRafale, depuis, jusque uint64) bool {
	for _, b := range rafales {
		if b.debut < jusque && b.fin > depuis {
			return true
		}
	}
	return false
}
