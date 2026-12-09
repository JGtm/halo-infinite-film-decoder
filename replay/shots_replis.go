package replay

// shots_replis.go — LES REPLIS DE LA POSITION, DU SLOT ET DE LA VISEE D'UN TIR, COMPTES UNE FOIS PAR TIR PUBLIE.
//
// Un tir est placé par une lecture (un échantillon de position à moins de 120 ms, la position d'un véhicule, la
// visée i21) ou par une ESTIMATION : position tenue d'un tireur immobile, interpolée, voisine, dernière connue ;
// slot du même joueur le plus proche dans le temps quand deux slots le portent ; visée prise à la dernière
// lecture du slot sans limite d'âge. Chaque estimation est un repli nommé du registre
// (`internal/facts/fallback/registre_replay_tirs.go`).
//
// LE COMPTE SE FAIT ICI, APRÈS TOUT FILTRE : les tirs qui sortent de `shots[]` (sans unité, unité qui n'est pas un
// corps) ne sont jamais comptés, et un tir publié l'est exactement une fois par estimation qui le décide. Le compte du
// repli égale donc le compteur de couverture correspondant (`position.held`, `interp`, `nearest`, `last`,
// `ambiguous`, `aim.lastKnown`), qui reste publié.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
)

// replisDesSources dit quel repli nomme chaque source de position estimée ; une source lue (échantillon,
// véhicule) n'y figure pas.
var replisDesSources = map[string]fallback.Nom{
	SourceTenue:      fallback.NomPositionDuTirTenueParLImmobilite,
	SourceInterpolee: fallback.NomPositionDuTirInterpoleeDansLaVie,
	SourceVoisine:    fallback.NomPositionDuTirSurLEchantillonVoisin,
	SourceDerniere:   fallback.NomPositionDuTirALaDerniereConnue,
}

// declarerLesReplisDesTirs verse au compteur les estimations des tirs publiés de `doc` : une par tir dont la source de
// position est estimée, une par tir ambigu, une par visée prise à la dernière lecture. Nil-safe.
func declarerLesReplisDesTirs(fb *fallback.Compteur, doc *ReplayDocument) {
	if fb == nil {
		return
	}
	parSource := map[fallback.Nom]int{}
	for _, s := range doc.Shots {
		if nom, estimee := replisDesSources[s.Pos]; estimee {
			parSource[nom]++
		}
	}
	for nom, n := range parSource {
		fb.DeclencheN(nom, n)
	}
	if doc.Coverage == nil {
		return
	}
	if p := doc.Coverage.Shots.Position; p != nil {
		fb.DeclencheN(fallback.NomTirAmbiguAttribueAuSlotLePlusProche, p.Ambiguous)
	}
	if a := doc.Coverage.Shots.Aim; a != nil {
		fb.DeclencheN(fallback.NomViseeDuTirALaDerniereLectureDuSlot, a.LastKnown)
	}
}
