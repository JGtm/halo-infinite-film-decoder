package replay

// touches_par_message.go — LA REGLE PAR MESSAGE : LE DISRUPTEUR, LE FUSIL ELECTRIQUE ET LE RAVAGEUR.
//
// Ces trois armes (section `arme_touche` de precisionrules/data/regles.tsv, variantes que le credit peut rendre comprises) se comptent par
// UNE regle, sans coefficient, dans tous les modes. Elle suit l'arme creditee a la touche ([armeDeLaTouche]), quel que soit l'effet :
//
//   - sur un bipede, chaque message de degat est une touche : aucune deduplication, pas meme pour une zone ni pour deux messages identiques
//     d'un meme instant (le tir du Fusil electrique en ecrit souvent deux par touche, et l'API compte les deux) ;
//   - sur un vehicule, une touche par (auteur, horodatage exact, unite touchee), zones comprises ([cleDeVehicule]) ;
//   - sur un autre objet ou sur soi, aucune ;
//   - jamais approximative. Le degat continu (groupe `degat_continu`) et les effets qui ne sont pas une touche d'arme ne comptent pas : ils
//     sont ecartes avant ([compteurDeTouches.unMessage]).

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
)

// cleDeVehicule identifie une touche sur un vehicule : l'auteur (son index), l'horodatage exact, l'unite blessee et sa generation.
type cleDeVehicule struct {
	joueur  int
	instant uint64
	unite   uint16
	gen     uint8
}

// cleDeVehiculeDe rend la cle de la touche du message `d` sur un vehicule. Seul point qui choisit l'instant de la cle : l'horodatage exact.
func cleDeVehiculeDe(d grammar.DegatLu) cleDeVehicule {
	return cleDeVehicule{joueur: int(d.Joueur), instant: d.TS, unite: d.Victime, gen: d.GenVictime}
}

// parMessage dit que la touche du message `d` est creditee a une arme de la regle par message.
func (c *compteurDeTouches) parMessage(d grammar.DegatLu, tireur string) bool {
	return precisionrules.ArmeParMessage(tagDeLArme(c.armeDeLaTouche(d, tireur, false)))
}

// valeurParMessage rend ce que le message `d` (frame `t`) vaut selon la regle par message : 1 sur un bipede, 1 la premiere fois que sa cle se
// presente sur un vehicule, 0 ailleurs ; jamais approximatif.
func (c *compteurDeTouches) valeurParMessage(d grammar.DegatLu, t int, tireur string, res issueDuDestinataire) (valeur float64, approx, compte bool) {
	switch c.r.classerLaCible(d, t, tireur, res) {
	case uniteBipede:
		return 1, false, true
	case uniteVehicule:
		k := cleDeVehiculeDe(d)
		if c.vehicules[k] {
			return 0, false, false
		}
		c.vehicules[k] = true
		return 1, false, true
	}
	return 0, false, false
}
