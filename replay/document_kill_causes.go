package replay

import (
	"context"
	"log/slog"
)

// document_kill_causes.go — LA CAUSE DE CHAQUE KILL (`killCauses[]`), fournie par l'appelant.
//
// La cause d'un kill se lit dans l'état de mort de la victime : c'est le décodeur de kills
// (`facts/killsource`) qui la décode, et il a un seul propriétaire. Ce paquet ne la redécode pas :
// l'appelant la tire de `decfilm.Result.Kills[].Source` (classe) et `.Source.Category`
// (modificateur de rapport de dégât), la résout en identités, et la passe par
// `Options.KillCauses`. Absente = document sans `killCauses`.
//
// UN AJOUT, PAS UN DOUBLE DE `eliminations[]` : cette liste dit de quoi chaque kill est fait
// (arme, mêlée, grenade, véhicule, objet explosif, environnement) et sous quel modificateur
// (tir à la tête, assassinat, écrasement, collage...) ; `eliminations[]` ne porte ni classe ni
// catégorie. La jointure avec une ligne du fil se fait par le couple (Killer, FeedMs).

// KillCause est la CAUSE d'un kill : la nature de la source du dégât fatal et son modificateur
// de rapport de dégât, lus dans l'état de mort de la victime (killsource).
type KillCause struct {
	// FeedMs est l'instant du kill SUR L'HORLOGE DU FIL, comme `NeutralDeath.FeedMs` : le
	// client applique le même recalage qu'à ses lignes de fil.
	FeedMs int `json:"feedMs"`
	// Killer est le xuid du joueur crédité (l'identifiant `bid(N.0)` d'un tueur bot) ; Victim
	// celui de la victime, absent quand l'appelant n'en résout aucun. La paire (Killer, FeedMs)
	// joint la ligne de fil.
	Killer string `json:"killer"`
	Victim string `json:"victim,omitempty"`
	// Class est la nature de la source, en identifiant stable : `weapon`, `melee`, `grenade`,
	// `vehicle`, `explosive`, `environment`, `unknown`.
	Class string `json:"class"`
	// Category est le modificateur de rapport de dégât sous son nom moteur (`Headshot`,
	// `SilentMelee` l'assassinat, `CollisionDamage` l'écrasement, `AttachedDamage` le
	// collage...) ; absent quand il vaut `None`.
	Category string `json:"category,omitempty"`
	// Source dit où l'appelant a lu le kill quand ce n'est pas le fil des morts (par exemple les
	// compteurs de kills et de morts d'un film sans fil) ; absent : le fil. Le décodeur ne le pose
	// jamais, il recopie la valeur que l'appelant passe dans `Options.KillCauses`.
	Source string `json:"source,omitempty"`
}

// keepKillCausesOfPublishedTracks garde les causes dont le tueur a une trajectoire publiée : une
// cause sans piste ne rencontrerait aucune ligne du fil à décorer (même règle que les morts sans
// revendication). Le pont donne le joueur d'une piste dont le nom n'est pas lu.
//
// L'écart est JOURNALISÉ, jamais tu. Aucune cause gardée = nil : le champ est omitempty.
func keepKillCausesOfPublishedTracks(ctx context.Context, causes []KillCause, tracks []Track,
	slotXUID map[uint32]uint64) []KillCause {
	if len(causes) == 0 {
		return nil
	}
	published := publishedXUIDs(tracks, slotXUID)
	var out []KillCause
	for _, c := range causes {
		if published[c.Killer] {
			out = append(out, c)
		}
	}
	if dropped := len(causes) - len(out); dropped > 0 {
		slog.InfoContext(ctx, "rejeu : causes de kill écartées (tueur sans trajectoire publiée)",
			"ecartees", dropped, "publiees", len(out))
	}
	return out
}
