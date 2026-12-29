package replay

// objectives_entries.go — LES ACTIONS DU DRAPEAU NOMMEES PAR L'ENTREE DE LEUR ENTITE.
//
// Chaque entite du tableau des scores porte l'identifiant moteur de son joueur ([objectives.EntryResolver]) : une lecture,
// la meme pour toutes les manches d'un film, prolongation comprise. Elle nomme les actions du Drapeau et PRIME sur le pont
// d'identite de l'appelant, qui ne nomme plus que ce que l'entree laisse sans joueur.
//
// La garde d'effectif de l'appelant ([objectives.RosterFitsStatborg]) porte sur le pont : au-dela de ses sieges il taisait le
// calque. Les actions que l'entree nomme sont publiees quand meme ; les autres restent sans joueur et se comptent.
//
// Seuls les films de Drapeau dont les entrees se lisent sont concernes : ailleurs, les actions de l'appelant sont publiees
// telles quelles.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
)

// actionsDuFilm est ce que le calque des actions d'objectif publie : les evenements nommes, et les comptes de ceux que
// personne ne nomme ou que la garde d'effectif refuse.
type actionsDuFilm struct {
	evs              []objectives.IdentifiedEvent
	unnamed, refused int
}

// cleDAction identifie une action entre la lecture de l'appelant et celle de l'assemblage.
type cleDAction struct {
	timeMS, slot int
	stat         string
}

// actionsParLEntree rend les actions de l'appelant ([Options.Objectives]) dont celles du Drapeau sont relues des
// enregistrements du film et nommees par l'entree de leur entite.
func actionsParLEntree(opt Options) actionsDuFilm {
	rendu := actionsDuFilm{evs: opt.Objectives, unnamed: opt.ObjectivesUnnamed, refused: opt.ObjectivesRefused}
	recs := opt.Flag.Records
	if !opt.Flag.Scanned || len(recs) == 0 {
		return rendu
	}
	names := flagEntryNamesOf(opt, recs)
	cons := opt.consultations()
	if names == nil || !flagFilmSignalsOf(opt.Flag, cons.Essai()).IsFlagFilm() {
		return rendu
	}
	pont := map[cleDAction]string{}
	evs := make([]objectives.IdentifiedEvent, 0, len(opt.Objectives))
	for _, e := range opt.Objectives {
		if objectives.IsObjectiveFamilyStat(e.Stat) {
			pont[cleDAction{e.TimeMS, e.Slot, e.Stat}] = e.XUID
			continue
		}
		evs = append(evs, e)
	}
	sansJoueur := 0
	for _, e := range objectives.NamedEventsFrom(recs, objectives.ObjectiveTypeFlag, cons) {
		if !objectives.IsObjectiveFamilyStat(e.Stat) {
			continue
		}
		xuid, _ := names.holderEtSource(e.Slot, e.TimeMS, mancheDeLInstant(names.roundStartMS, e.TimeMS))
		if xuid == "" {
			xuid = pont[cleDAction{e.TimeMS, e.Slot, e.Stat}]
		}
		if xuid == "" {
			sansJoueur++
			continue
		}
		evs = append(evs, objectives.IdentifiedEvent{NamedEvent: e, XUID: xuid})
	}
	return actionsDuFilm{evs: evs, unnamed: sansJoueur}
}

// mancheDeLInstant rend la manche dont le debut est le dernier qui ne suit pas `timeMS` (0 sans aucun).
func mancheDeLInstant(debuts map[int]int, timeMS int) int {
	manche, debut := 0, -1
	for m, d := range debuts {
		if d <= timeMS && (d > debut || (d == debut && m > manche)) {
			manche, debut = m, d
		}
	}
	return manche
}
