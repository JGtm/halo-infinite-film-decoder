package decfilm

// declared_mode.go — LE MODE QU'UN MATCH DECLARE, PAR LA FACADE.
//
// Le mode se lit sur la GameVariantCategory du match (que l'appelant connait par les statistiques de match, 0 quand
// il n'en a pas) et sur les options de la variante de jeu du film (`chunk_00`). La regle est celle de
// `internal/facts/objectives/declared_mode.go`. Ce mode est PUBLIE et ne decide rien dans ce module : le verdict
// « film de drapeau » reste celui des scripts du film.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// DeclaredMode est le mode d'un match tel que son match et son film le declarent (mode, famille d'objectif, d'ou
// vient la declaration, categorie, mode de la variante, conflit).
type DeclaredMode = objectives.DeclaredMode

// DotationDeDepart est la dotation du premier chargement de la variante ([InfosDeMatch.Dotation]).
type DotationDeDepart = profile.DotationDeDepart

// Les modes declares canoniques ([DeclaredMode.Mode]).
const (
	ModeSlayer       = objectives.ModeSlayer
	ModeCTF          = objectives.ModeCTF
	ModeOddball      = objectives.ModeOddball
	ModeKOTH         = objectives.ModeKOTH
	ModeStrongholds  = objectives.ModeStrongholds
	ModeTotalControl = objectives.ModeTotalControl
	ModeLandGrab     = objectives.ModeLandGrab
	ModeAssault      = objectives.ModeAssault
	ModeExtraction   = objectives.ModeExtraction
	ModeVIP          = objectives.ModeVIP
	ModeStockpile    = objectives.ModeStockpile
	ModeInfection    = objectives.ModeInfection
	ModeElimination  = objectives.ModeElimination
	ModeFirefight    = objectives.ModeFirefight
	ModeOther        = objectives.ModeOther
)

// ModeOfCategory rend le mode qu'une GameVariantCategory nomme ; faux pour une categorie conteneur (None, Forge,
// Fiesta, Prototype, ...) qui ne nomme pas le script de mode.
func ModeOfCategory(category int) (string, bool) { return objectives.ModeOfCategory(category) }

// DeclaredModeOf lit le mode qu'un match declare : sa GameVariantCategory (0 quand les statistiques de match
// manquent) et les options de la variante de son film (`chunk_00` DEJA DECOMPRESSE, ce que rend [ReadFilmChunk]).
// Un chunk 0 qui ne se lit pas laisse la categorie decider seule.
func DeclaredModeOf(category int, chunk0 []byte) DeclaredMode {
	return objectives.DeclareMode(category, VariantOptionHashes(chunk0))
}

// VariantOptionHashes rend les noms hachés des options de la variante du film, dans l'ordre du film ; nil quand le
// chunk 0 ne se lit pas ou ne porte aucune variante.
func VariantOptionHashes(chunk0 []byte) []uint32 {
	info, ok := DeclaredMatchInfo(chunk0)
	if !ok {
		return nil
	}
	out := make([]uint32, 0, len(info.Options))
	for _, o := range info.Options {
		out = append(out, o.Hachage)
	}
	return out
}

// DeclaredMatchInfo rend ce que la variante du film declare (score de victoire, duree, prolongation, dotation de
// depart, options) ; faux quand le chunk 0 ne se lit pas ou ne porte aucune variante. [ReadMatchInfo] rend les
// memes infos avec l'erreur typee.
func DeclaredMatchInfo(chunk0 []byte) (InfosDeMatch, bool) {
	if len(chunk0) == 0 {
		return InfosDeMatch{}, false
	}
	id, err := grammar.ReadFilmIdentity(chunk0)
	if err != nil || !id.InfosDeMatch.VarianteLue {
		return InfosDeMatch{}, false
	}
	return id.InfosDeMatch, true
}
