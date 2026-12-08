package objectives

// shots_fired.go — LE COMPTEUR DE TIRS DU TABLEAU DES SCORES : LES TIRS TIRES QUE L'API COMPTE, ECRITS PAR LE FILM.
//
// Le composant 6 de la ligne d'un joueur porte deux valeurs : A, les eliminations a la tete ([StatHeadshots]), et B, le compteur
// « tirs tires » de l'API. Le film n'ecrit pas ce compteur en continu : il l'emet avec la ligne a chaque elimination a la tete du
// joueur (les deux valeurs voyagent ensemble), et les images-cles ne font que repeter la derniere valeur. Une ecriture dit donc le
// nombre exact de tirs que l'API compte au joueur depuis le debut du match, a son instant.
//
// SEULE LA PREMIERE MANCHE EST LUE. Un compteur repart de zero a chaque manche ; une ecriture de la premiere manche est le compte
// depuis le debut du match, sans valeur figee a lui ajouter.

import (
	"slices"
	"strconv"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// composantDesTirs est le composant du tableau des scores qui porte le compteur « tirs tires » de l API, en valeur B.
const composantDesTirs = 6

// ShotsFiredWrite est une ecriture du compteur de tirs d'un joueur : son instant sur l'horloge des paquets (microsecondes) et la
// valeur ecrite.
type ShotsFiredWrite struct {
	US    uint64
	Shots int64
}

// ShotsFiredWrites rend, par xuid, les ecritures du compteur de tirs de la premiere manche (composant [composantDesTirs], valeur B), dans l'ordre des instants.
// Le joueur d'une ligne est celui que ses entrees et ses plages de listage nomment a l'instant de l'ecriture ([EntryResolver.Holder]) ;
// une ligne que personne ne tient, une ligne d'equipe et une valeur negative (emission mal alignee) ne donnent rien.
func (r *EntryResolver) ShotsFiredWrites(recs []types.StatRecord) map[string][]ShotsFiredWrite {
	debut := RoundStartsMS(recs)[0]
	out := map[string][]ShotsFiredWrite{}
	for _, rec := range recs {
		v, ok := rec.Comps[composantDesTirs]
		if !ok || rec.Round != 0 || IsTeamSlot(rec.Slot) || v.B < 0 {
			continue
		}
		xuid, nomme := r.Holder(rec.Slot, rec.TimeMS, debut)
		if !nomme {
			continue
		}
		x := strconv.FormatUint(xuid, 10)
		out[x] = append(out[x], ShotsFiredWrite{US: r.instantUS(rec.TimeMS), Shots: v.B})
	}
	for _, ws := range out {
		slices.SortStableFunc(ws, func(a, b ShotsFiredWrite) int { return compareUS(a.US, b.US) })
	}
	return out
}
