package replay

// projectiles_crees_cadence.go : LE CREATEUR D UN SECONDAIRE DU CREMATEUR QUE LE FILM NE NOMME PAS, RATTACHE PAR LA CADENCE.
//
// Le Cremateur tire un projectile PRIMAIRE (type `218acc87` ; `83314c19` hors Fiesta), qui lache pendant son vol des projectiles SECONDAIRES (type
// `95c04ef6`) toutes les 0,25 s environ. Le film ecrit le createur de presque tous (94 % des secondaires) ; quand sa porte est fermee, la creation
// ne nomme personne. Le secondaire se rattache alors a la CHAINE de l unite dont le primaire vole encore : le primaire, puis chaque secondaire
// lu ou deja rattache de cette unite. Mesure sur 462 films de Fiesta (2026-12-06) : les secondaires de meme createur se suivent a 0,25 s (pic de
// 230 a 270 ms) ; les secondaires sans createur tombent tous dans la vie d un primaire.
//
// LA REGLE, FIXE ET SANS RECOURS A UNE AUTRE SOURCE : un secondaire sans createur au temps t se rattache a la chaine X quand
//  1. la cadence le permet : t - dernierMaillon(X) >= cadenceMin (un secondaire ne vient pas plus vite) ;
//  2. la chaine vit encore : le primaire de X, quand sa fin est lue, n est pas fini a t ; sans fin lue, ou pour une chaine nee d un secondaire
//     lu, t - dernierMaillon(X) <= cadenceMax (la continuite de la cadence tient lieu de preuve) ;
//  3. une seule chaine le permet. Deux chaines ou plus : le film ne tranche pas, la creation reste sans createur et se compte a part.
//
// Seul un secondaire du Cremateur se rattache : le rattachement n est pas une lecture du film, il se publie sous son propre mot (`via`), jamais
// confondu avec un createur lu. Les autres projectiles sans createur (Marteau, Dechiqueteur...) restent sans createur.

import (
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les types de projectile du Cremateur : le mot de 32 bits du tag `proj` de la creation.
const (
	// tagCrematorPrimaire : le primaire du Cremateur de Fiesta ; tagCrematorPrimaireClassique : celui des autres modes.
	tagCrematorPrimaire          = 0x218acc87
	tagCrematorPrimaireClassique = 0x83314c19
	// tagCrematorSecondaire : le secondaire lache par le vol d un primaire.
	tagCrematorSecondaire = 0x95c04ef6
)

// Les bornes de la cadence des secondaires, en microsecondes : 0,25 s mesurees, a plus ou moins 0,05 s.
const (
	cadenceMinUS = 200_000
	cadenceMaxUS = 300_000
)

// origineDuCreateur dit d ou vient le createur d une creation de projectile.
type origineDuCreateur uint8

const (
	// createurAbsent : le film ne nomme personne et rien ne rattache la creation.
	createurAbsent origineDuCreateur = iota
	// createurLu : le film nomme le createur.
	createurLu
	// createurParCadence : le createur est celui de la chaine que la cadence designe, pas une lecture du film.
	createurParCadence
	// createurAmbigu : le film ne nomme personne et plusieurs chaines pouvaient recevoir la creation ; aucun createur n est retenu.
	createurAmbigu
)

// createurDeCreation est le createur retenu d une creation : l unite, valable sauf pour `createurAbsent` et `createurAmbigu`.
type createurDeCreation struct {
	unite   types.LifeKey
	origine origineDuCreateur
}

// chaineDeCrematorSecondaires est la chaine d une unite : son dernier maillon et la fin de son primaire quand elle est lue.
type chaineDeCrematorSecondaires struct {
	dernierUS uint64
	finUS     uint64
	aFin      bool
}

// estPrimaireDuCremator dit si le mot de tag est celui d un primaire du Cremateur.
func estPrimaireDuCremator(tag uint32) bool {
	return tag == tagCrematorPrimaire || tag == tagCrematorPrimaireClassique
}

// vitEncore dit si la chaine peut encore recevoir un secondaire au temps `us` : son primaire n est pas fini, ou la cadence tient.
func (c chaineDeCrematorSecondaires) vitEncore(us uint64) bool {
	if c.aFin {
		return us <= c.finUS
	}
	return us-c.dernierUS <= cadenceMaxUS
}

// attribuerLesCreateurs rend le createur retenu de chaque creation de `cs`, dans le meme ordre (trie par instant). Un createur lu est repris
// tel quel ; les secondaires du Cremateur sans createur se rattachent selon la regle de ce fichier.
func attribuerLesCreateurs(cs []types.ProjectileCreation) []createurDeCreation {
	out := make([]createurDeCreation, len(cs))
	chaines := map[types.LifeKey]*chaineDeCrematorSecondaires{}
	for i, c := range cs {
		switch {
		case c.HasCreator:
			out[i] = createurDeCreation{unite: c.Creator, origine: createurLu}
			prolongerLesChaines(chaines, c)
		case c.HasTag && c.Tag == tagCrematorSecondaire:
			out[i] = rattacherUnSecondaire(chaines, c.TimestampUS)
		}
	}
	return out
}

// prolongerLesChaines tient les chaines a jour d une creation dont le createur est lu : un primaire ouvre la chaine de son unite, un secondaire la
// prolonge (ou en ouvre une sans primaire).
func prolongerLesChaines(chaines map[types.LifeKey]*chaineDeCrematorSecondaires, c types.ProjectileCreation) {
	switch {
	case !c.HasTag:
	case estPrimaireDuCremator(c.Tag):
		chaines[c.Creator] = &chaineDeCrematorSecondaires{dernierUS: c.TimestampUS, finUS: c.EndUS, aFin: c.HasEnd}
	case c.Tag == tagCrematorSecondaire:
		if ch, ok := chaines[c.Creator]; ok {
			ch.dernierUS = c.TimestampUS
		} else {
			chaines[c.Creator] = &chaineDeCrematorSecondaires{dernierUS: c.TimestampUS}
		}
	}
}

// rattacherUnSecondaire cherche la chaine qui recoit le secondaire sans createur du temps `us`. Les chaines que le temps a finies sont retirees :
// les creations viennent par instants croissants, une chaine finie ne revit pas.
func rattacherUnSecondaire(chaines map[types.LifeKey]*chaineDeCrematorSecondaires, us uint64) createurDeCreation {
	var unite types.LifeKey
	var retenue *chaineDeCrematorSecondaires
	candidates := 0
	for u, ch := range chaines {
		if !ch.vitEncore(us) {
			delete(chaines, u)
			continue
		}
		if us-ch.dernierUS >= cadenceMinUS {
			candidates++
			unite, retenue = u, ch
		}
	}
	switch candidates {
	case 0:
		return createurDeCreation{}
	case 1:
		retenue.dernierUS = us
		return createurDeCreation{unite: unite, origine: createurParCadence}
	default:
		return createurDeCreation{origine: createurAmbigu}
	}
}
