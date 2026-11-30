package replay

// pad_familles.go : LES COMPTEURS DES SOCLES PAR FAMILLE (armes, power-ups, équipements).
//
// Les compteurs de datation des socles (`coverage.padDating`) et ceux des armes au sol
// (`coverage.groundWeapons`) additionnent toutes les familles de socle. Une famille de plus (les
// équipements) les fait bouger sans qu'aucun socle d'arme ne change, et un contrôle qui compare
// ces totaux ne sait plus dire si une arme a régressé. Chaque compteur d'occupation se publie donc
// AUSSI par famille, dans un bloc `families` ; les totaux existants gardent leur valeur et leur
// nom.
//
// LA FAMILLE D'UN SOCLE SE LIT SUR SON IDENTIFIANT PUBLIÉ (`weaponPads[].weapon`), la même clé que
// le client et la datation emploient déjà : une famille d'arme en hexadécimal ([PadWeaponFamilyKey])
// est un socle d'ARME, une famille du manifeste préfixée par [padPowerupPrefix] un POWER-UP, toute
// autre famille nommée un ÉQUIPEMENT (répulseur, détecteur, mur, grappin...).

import "strings"

// padFamille est la famille d'un socle.
type padFamille uint8

const (
	padFamilleArme padFamille = iota
	padFamillePowerup
	padFamilleEquipement
)

// padFamilleDe rend la famille du socle dont l'identifiant publié est `weapon`.
func padFamilleDe(weapon string) padFamille {
	if _, ok := PadWeaponFamilyKey(weapon); ok {
		return padFamilleArme
	}
	if strings.HasPrefix(weapon, padPowerupPrefix) {
		return padFamillePowerup
	}
	return padFamilleEquipement
}

// PadDatingFamily est la datation d'UNE famille de socle : les cinq compteurs d'occupation de
// [PadDatingStats], comptés sur les seules occupations des socles de cette famille.
type PadDatingFamily struct {
	// Occupations : les occupations achevées de cette famille examinées.
	Occupations int `json:"occupations"`
	// Dated, Named, Ambiguous, Uncovered : même sens que ceux de [PadDatingStats].
	Dated     int `json:"dated"`
	Named     int `json:"named"`
	Ambiguous int `json:"ambiguous"`
	Uncovered int `json:"uncovered"`
}

// PadDatingFamilies ventile [PadDatingStats] par famille de socle. La somme d'un compteur sur les
// trois familles est le total correspondant, aux occupations dont le socle est hors du tableau
// près (aucune famille, comptées dans `uncovered` seulement ; zéro mesuré).
type PadDatingFamilies struct {
	Weapons   PadDatingFamily `json:"weapons"`
	Powerups  PadDatingFamily `json:"powerups"`
	Equipment PadDatingFamily `json:"equipment"`
}

// of rend le compteur de la famille `f`.
func (p *PadDatingFamilies) of(f padFamille) *PadDatingFamily {
	switch f {
	case padFamillePowerup:
		return &p.Powerups
	case padFamilleEquipement:
		return &p.Equipment
	default:
		return &p.Weapons
	}
}

// GroundWeaponFamily est le bilan d'UNE famille de socle dans [GroundWeaponCoverage] : ses socles
// publiés et l'issue de leurs occupations.
type GroundWeaponFamily struct {
	// Pads : les socles publiés de cette famille.
	Pads int `json:"pads"`
	// Occupancies, Dated, Unknown, Never : même sens que ceux de [GroundWeaponCoverage], sur les
	// occupations des socles de cette famille ; `dated + unknown + never == occupancies`.
	Occupancies int `json:"occupancies"`
	Dated       int `json:"dated"`
	Unknown     int `json:"unknown"`
	Never       int `json:"never"`
}

// GroundWeaponFamilies ventile les compteurs d'occupation de [GroundWeaponCoverage] par famille
// de socle. Leur somme sur les trois familles est le total correspondant.
type GroundWeaponFamilies struct {
	Weapons   GroundWeaponFamily `json:"weapons"`
	Powerups  GroundWeaponFamily `json:"powerups"`
	Equipment GroundWeaponFamily `json:"equipment"`
}

// of rend le bilan de la famille `f`.
func (g *GroundWeaponFamilies) of(f padFamille) *GroundWeaponFamily {
	switch f {
	case padFamillePowerup:
		return &g.Powerups
	case padFamilleEquipement:
		return &g.Equipment
	default:
		return &g.Weapons
	}
}

// balanced dit que les issues d'une famille sont celles de ses occupations.
func (f GroundWeaponFamily) balanced() bool {
	return f.Dated+f.Unknown+f.Never == f.Occupancies
}

// FamiliesBalanced vérifie que la ventilation par famille retombe sur les totaux : chaque famille
// a ses issues égales à ses occupations, et la somme des familles est le total. Comme
// [GroundWeaponCoverage.Balanced], il peut échouer : un chemin qui compterait le total sans sa
// famille déséquilibre la somme.
func (c GroundWeaponCoverage) FamiliesBalanced() bool {
	f := c.Families
	return f.Weapons.balanced() && f.Powerups.balanced() && f.Equipment.balanced() &&
		f.Weapons.Occupancies+f.Powerups.Occupancies+f.Equipment.Occupancies == c.Occupancies &&
		f.Weapons.Dated+f.Powerups.Dated+f.Equipment.Dated == c.Dated &&
		f.Weapons.Unknown+f.Powerups.Unknown+f.Equipment.Unknown == c.Unknown &&
		f.Weapons.Never+f.Powerups.Never+f.Equipment.Never == c.Never &&
		f.Weapons.Pads+f.Powerups.Pads+f.Equipment.Pads == c.Pads+c.PowerupPads
}
