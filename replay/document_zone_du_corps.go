package replay

import (
	"github.com/JGtm/halo-infinite-film-decoder/bonename"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// document_zone_du_corps.go — LA ZONE DU CORPS ET L'OS QU'UN MESSAGE DE DEGAT TOUCHE.
//
// Le message `damage_aftermath` ecrit la zone du corps touchee (`grammar.DegatLu.Zone`) et, quand sa porte est ouverte, l'index de l'os du
// modele du Spartan (`DegatLu.Os`). Le document les publie sous un nom : la zone sous l'un des sept noms de [nomDeLaZoneDuDegat], l'os sous le
// nom de la table `bonename`. Une zone que le film ecrit a 0 ou a une valeur hors de la table ne se publie pas ; environ 7 % des
// touches sur un Spartan n'ont ni zone ni os, sans cause connue. Un os hors de la table, ou sans porte ouverte, ne se publie pas non plus.

// Les noms publies des zones du corps.
const (
	zonePelvis      = "pelvis"
	zoneTorse       = "chest"
	zoneTete        = "head"
	zoneBrasGauche  = "leftArm"
	zoneBrasDroit   = "rightArm"
	zoneJambeGauche = "leftLeg"
	zoneJambeDroite = "rightLeg"
)

// nomDeLaZoneDuDegat rend le nom de la zone du message `d` (1 pelvis, 2 chest, 3 head, 5 leftArm, 7 leftLeg, 9 rightArm, 11 rightLeg), vide quand
// le film ecrit la zone 0 ou une valeur qu'aucun nom ne designe.
func nomDeLaZoneDuDegat(d grammar.DegatLu) string {
	switch d.Zone {
	case 1:
		return zonePelvis
	case 2:
		return zoneTorse
	case 3:
		return zoneTete
	case 5:
		return zoneBrasGauche
	case 7:
		return zoneJambeGauche
	case 9:
		return zoneBrasDroit
	case 11:
		return zoneJambeDroite
	}
	return ""
}

// nomDeLOsDuDegat rend le nom de l'os du message `d`, vide quand la porte de l'os est fermee ou que son index n'est pas dans la table.
func nomDeLOsDuDegat(d grammar.DegatLu) string {
	if !d.AOs {
		return ""
	}
	nom, _ := bonename.Name(int(d.Os))
	return nom
}
