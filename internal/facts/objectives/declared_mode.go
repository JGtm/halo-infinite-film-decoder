package objectives

// declared_mode.go — LE MODE QU'UN MATCH DECLARE.
//
// Deux declarations existent, et les deux se lisent :
//
//   - la GameVariantCategory du match (`MatchInfo.GameVariantCategory` des statistiques de match), l'enum du
//     service pour le mode de la variante. 12 est la colline sur tous les matchs de colline mesures ;
//   - la variante de jeu du film (chunk 0, `InfosDeMatch.Options`) : les options hachees que le script de mode
//     de la variante declare. Chaque mode a son ensemble d'options, disjoint des autres ; une variante porte tout
//     l'ensemble de son mode et quelques options partagees (la classee, Fiesta).
//
// La categorie gagne quand elle nomme un mode. Elle ne le fait pas sur une categorie conteneur : Fiesta (9)
// heberge des variantes de drapeau, et None (0) est un film sans statistiques de match ; la variante du film
// decide alors. Quand les deux nomment un mode et divergent, la categorie gagne et [DeclaredMode.Conflict] le
// dit : c'est une erreur de table a corriger.
//
// CE MODE NE DECIDE PAS SI UN FILM EST UN FILM DE DRAPEAU : ce verdict reste celui des scripts du film
// ([FlagFilmSignals.IsFlagFilm]). Le mode declare est publie pour l'hote, qui le lit s'il en a l'usage.

import "slices"

// Les modes canoniques ([DeclaredMode.Mode]).
const (
	ModeSlayer       = "slayer"
	ModeCTF          = "ctf"
	ModeOddball      = "oddball"
	ModeKOTH         = "koth"
	ModeStrongholds  = "strongholds"
	ModeTotalControl = "total_control"
	ModeLandGrab     = "land_grab"
	ModeAssault      = "assault"
	ModeExtraction   = "extraction"
	ModeVIP          = "vip"
	ModeStockpile    = "stockpile"
	ModeInfection    = "infection"
	ModeElimination  = "elimination"
	ModeFirefight    = "firefight"
	// ModeOther : un mode declare sans calque d'objectif ni filtre de carte (Grifball, ...).
	ModeOther = "other"
)

// D'ou vient la declaration ([DeclaredMode.Source]).
const (
	DeclaredByCategory = "category"
	DeclaredByVariant  = "variant_options"
	DeclaredByNothing  = "undeclared"
)

// DeclaredMode est le mode d'un match tel que le match et son film le declarent.
type DeclaredMode struct {
	// Mode est le mode canonique ("" quand rien n'en declare).
	Mode string
	// Family est la famille d'objectif des calques (ObjectiveTypeFlag, Skull, Hill, Zone, Bomb, Vip), ou "" pour un
	// mode sans objectif porte (mise a mort, extraction, ...).
	Family string
	// Source dit quelle declaration a decide.
	Source string
	// Category est la GameVariantCategory du match (0 quand les statistiques de match manquent).
	Category int
	// VariantMode est le mode que les options de la variante du film nomment ("" quand aucun, ou plusieurs).
	VariantMode string
	// Conflict : la categorie et la variante du film nomment chacune un mode, et pas le meme.
	Conflict bool
}

// modeDeLaCategorie rend le mode qu'une GameVariantCategory nomme ; faux pour une categorie conteneur
// (None 0, Forge 2, Fiesta 9, Prototype 27, ...) qui ne nomme pas le script de mode. Les valeurs viennent des
// clients communautaires de l'API (`GameVariantCategory`).
func modeDeLaCategorie(categorie int) (string, bool) { //nolint:gocyclo // table à plat, un cas par catégorie du jeu, sans état ni chemin : la complexité compte les catégories nommées ; une carte la déplacerait sans la rendre plus lisible et changerait l empreinte de la couche objectives
	switch categorie {
	case 6, 10:
		return ModeSlayer, true
	case 7, 20, 21, 24, 25, 26, 41:
		return ModeOther, true
	case 8:
		return ModeElimination, true
	case 11:
		return ModeStrongholds, true
	case 12:
		return ModeKOTH, true
	case 14:
		return ModeTotalControl, true
	case 15:
		return ModeCTF, true
	case 16:
		return ModeAssault, true
	case 17:
		return ModeExtraction, true
	case 18:
		return ModeOddball, true
	case 19:
		return ModeStockpile, true
	case 22:
		return ModeInfection, true
	case 23:
		return ModeVIP, true
	case 39:
		return ModeLandGrab, true
	case 42:
		return ModeFirefight, true
	}
	return "", false
}

// ensembleDOptions est l'ensemble des options que toute variante d'un mode porte (l'intersection sur les
// films mesures, les options partagees laissees de cote).
type ensembleDOptions struct {
	mode    string
	options []uint32
}

// ensemblesDOptionsDeVariante rend les ensembles d'options de chaque mode, mesures sur les films de la copie
// d'Installation 08 (chunk 0, `InfosDeMatch.Options`). Une fonction et non une variable de paquet : aucun etat
// partage. Mesure sur le parc de ce depot : voir `decfilm/mode_declare_research_test.go`.
func ensemblesDOptionsDeVariante() []ensembleDOptions {
	return []ensembleDOptions{
		{ModeCTF, []uint32{0x203d64f6, 0x2b16b76f, 0x335e1c17, 0x39a2a695, 0x486738e0, 0x5593370e, 0x57ca980e,
			0x6d597d79, 0x80a98a8f, 0x85030c58, 0xcd284eea, 0xdf247dd7, 0xe6f47bc1, 0xf0623736}},
		{ModeOddball, []uint32{0x1c43311a, 0xe5463b68, 0xf216b08a, 0xf37e4ee6}},
		{ModeKOTH, []uint32{0x0ed758f2, 0x28c9cbdd, 0x2c3acf66, 0x495626e1, 0x4dd357b6, 0x59d1b6e6, 0x6f92a41c,
			0x74703beb, 0x7baf2ce9, 0xbff5c0ab, 0xc8ff7749, 0xe211f1ae, 0xf386d3cc, 0xf663e7fc, 0xfe38d1be}},
		{ModeStrongholds, []uint32{0x05063395, 0x09c666be, 0x174dd1bf, 0x29dd302e, 0x3c47d503, 0x3ca8dc42,
			0x70519e56, 0x7062053f, 0x9d933798, 0xc8831e9c, 0xf2393376}},
		{ModeSlayer, []uint32{0x12e5cc5c, 0x185f4770, 0x2edd6f0a, 0x4c4efbf5, 0x4eec1dcb, 0x67e1535a, 0x7c1360a2,
			0x8056d833, 0xe35ebfea}},
	}
}

// ModeOfVariantOptions rend le mode dont la variante du film porte l'ensemble entier d'options ; "" quand aucun
// ne l'est, ou quand plusieurs le sont.
func ModeOfVariantOptions(hashes []uint32) string {
	trouve := ""
	for _, s := range ensemblesDOptionsDeVariante() {
		complet := true
		for _, h := range s.options {
			if !slices.Contains(hashes, h) {
				complet = false
				break
			}
		}
		if !complet {
			continue
		}
		if trouve != "" {
			return ""
		}
		trouve = s.mode
	}
	return trouve
}

// FamilyOfMode rend la famille d'objectif d'un mode canonique.
func FamilyOfMode(mode string) string {
	switch mode {
	case ModeCTF:
		return ObjectiveTypeFlag
	case ModeOddball:
		return ObjectiveTypeSkull
	case ModeKOTH:
		return ObjectiveTypeHill
	case ModeStrongholds, ModeTotalControl, ModeLandGrab:
		return ObjectiveTypeZone
	case ModeAssault:
		return ObjectiveTypeBomb
	case ModeVIP:
		return ObjectiveTypeVip
	default:
		return ""
	}
}

// ModeOfCategory rend le mode qu'une GameVariantCategory nomme ; faux pour une categorie conteneur.
func ModeOfCategory(category int) (string, bool) { return modeDeLaCategorie(category) }

// DeclareMode lit le mode depuis la categorie du match et les options de la variante du film.
func DeclareMode(category int, variantOptions []uint32) DeclaredMode {
	d := DeclaredMode{Category: category, VariantMode: ModeOfVariantOptions(variantOptions)}
	parCategorie, nomme := modeDeLaCategorie(category)
	switch {
	case nomme:
		d.Mode, d.Source = parCategorie, DeclaredByCategory
		d.Conflict = d.VariantMode != "" && d.VariantMode != parCategorie
	case d.VariantMode != "":
		d.Mode, d.Source = d.VariantMode, DeclaredByVariant
	default:
		d.Source = DeclaredByNothing
	}
	d.Family = FamilyOfMode(d.Mode)
	return d
}
