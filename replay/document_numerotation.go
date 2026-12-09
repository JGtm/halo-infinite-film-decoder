package replay

// document_numerotation.go — LA NUMEROTATION DES TIRS D'UN JOUEUR : COMPTER LES TIRS SAUTES, JAMAIS UN RETARD.
//
// Le jeu numérote les tirs de chaque joueur modulo 256, à chaque tir, écrit ou non. Entre deux événements de tir écrits,
// le saut du numéro est le nombre de tirs tirés : la somme des sauts est le nombre de tirs ([ShotStat.Shots]).
//
// UN ÉVÉNEMENT PEUT ARRIVER APRÈS UN ÉVÉNEMENT PLUS RÉCENT : le film écrit un tir (numéro 117) après le tir 121 du même joueur et de
// la même unité. Compté comme un saut, il ajoute 252 tirs qui n'existent pas. Un tel numéro EN RETARD remplit un TROU : un numéro
// que le saut qui a mené à la tête a laissé sans événement (118 à 120 entre 117 et 121) ; ce tir a déjà été compté par ce saut.
//
// LA RÈGLE DU RETARD, PAR STRUCTURE. Un numéro est en retard s'il se trouve derrière la tête de moins d'un demi-tour, dans un trou
// que l'unité de ce tir a elle-même sauté et qu'aucun retard n'a rempli. Il n'ajoute rien et ne déplace pas la tête. Un trou ne se
// remplit qu'une fois ; un trou sauté entre deux unités (une réapparition, une autre arme tenue) n'est celui d'aucune.
//
// LA TÊTE ET LA POSITION SONT CELLES DU JOUEUR, PAS DE L'UNITÉ : la numérotation continue d'une unité à l'autre ; seuls les trous
// portent l'unité qui les a sautés.
//
// LA RÈGLE DU TOUR, PAR UN FAIT PHYSIQUE. Tout autre numéro derrière la tête de moins d'un demi-tour se lit, par l'arithmétique modulo
// 256, comme un saut avant d'un tour presque entier (`256 - recul` coups). Il ne l'est que si le temps écoulé depuis la tête laisse
// tirer ces coups : aucune arme du titre ne tire plus vite que la cadence maximale de sa table ([cadenceMaximaleDesArmes]). Sinon, ce
// n'est pas un tour : le numéro n'ajoute rien et ne déplace pas la tête. Aucun seuil de durée n'est posé : il suit la cadence de la
// table. Un saut AVANT (un numéro devant la tête de moins d'un demi-tour), même plus rapide que cette cadence, reste compté :
// ce sont des tirs que le film n'écrit pas.
//
// Ce que la règle couvre, mesuré sur le parc :
//
//   - une RELECTURE : le film réécrit un événement déjà écrit (même tireur, même unité, même arme, même numéro) dans les paquets qui
//     suivent, parfois dans le même (508bd2fb : les numéros 3, 2, 4, 3 d'un même paquet après le 2 du précédent) ; compté comme un
//     tour, il ajoutait 253 à 255 tirs ;
//   - un numéro sauté pendant un changement d'unité, qui arrive en retard sans tomber dans un trou enregistré (036c102a : 14, 17,
//     18, puis 16 : +254). 119 tels sauts en moins d'une seconde sur le parc du 2026-12-09, 27 823 tirs.
//
// Un message de tir mal lu qui place la tête en avant ferait perdre ensuite les vrais tirs qui le suivent (084a804d : un numéro 53
// entre les tirs 16 et 19) : le bilan des tirs écarte d'abord le message sans unité, qui n'est pas un tir (bilan_tirs.go).

// cadenceMaximaleDesArmes est la plus grande cadence, en coups par seconde, que la table des armes du titre
// ([continuousWeaponsByTag]) donne à une arme : aucune arme du titre ne tire plus vite.
func cadenceMaximaleDesArmes() float64 {
	cadence := 0.0
	for _, a := range continuousWeaponsByTag {
		cadence = max(cadence, a.rate, a.rate0)
	}
	return cadence
}

// demiTourDeLaNumerotation est la distance en arrière au-dessous de laquelle un numéro peut être en retard : au-delà, le même numéro
// est plus près en avant, et un saut avant de plus de 128 tirs existe (tirs continus qui ne s'écrivent pas).
const demiTourDeLaNumerotation = 128

// numerotationDuTireur suit la numérotation des tirs d'un joueur.
type numerotationDuTireur struct {
	vu bool
	// tete est le dernier numéro compté, position le nombre de tirs comptés jusqu'à lui, unite l'unité qui l'a écrit.
	tete, position int
	unite          uint32
	// instant est l'horodatage, en microsecondes, de l'événement qui a placé la tête.
	instant uint64
	// trous range, par position, l'unité qui a sauté le numéro de cette position.
	trous map[int]uint32
}

// saut rend le nombre de tirs que l'événement de numéro `numero`, écrit par l'unité `unite` à l'instant `instant` (microsecondes, sur
// l'horloge du film), ajoute au compte du joueur. Les événements arrivent dans l'ordre des instants.
func (n *numerotationDuTireur) saut(numero int, unite uint32, instant uint64) int {
	if !n.vu {
		n.vu, n.tete, n.position, n.unite, n.instant = true, numero, 1, unite, instant
		return 1
	}
	if recul := (n.tete - numero + 256) % 256; recul > 0 && recul < demiTourDeLaNumerotation {
		if u, ok := n.trous[n.position-recul]; ok && u == unite {
			delete(n.trous, n.position-recul)
			return 0
		}
	}
	if n.tourImpossible(numero, instant) {
		return 0
	}
	saut := (numero - n.tete + 256) % 256
	if n.unite == unite && saut > 1 {
		if n.trous == nil {
			n.trous = map[int]uint32{}
		}
		for k := 1; k < saut; k++ {
			n.trous[n.position+k] = unite
		}
	}
	n.tete, n.unite, n.position, n.instant = numero, unite, n.position+saut, instant
	for p := range n.trous {
		if p <= n.position-demiTourDeLaNumerotation {
			delete(n.trous, p) // trop loin derrière la tête pour qu'un retard le remplisse
		}
	}
	return saut
}

// tourImpossible dit que le numéro, derrière la tête de moins d'un demi-tour, n'est pas un tour : revenir à lui par un tour demanderait
// plus de coups que la cadence maximale des armes n'en laisse dans le temps écoulé depuis la tête (cf. l'en-tête).
func (n *numerotationDuTireur) tourImpossible(numero int, instant uint64) bool {
	recul := (n.tete - numero + 256) % 256
	if recul == 0 || recul >= demiTourDeLaNumerotation {
		return false
	}
	ecoule := max(float64(int64(instant)-int64(n.instant)), 0) / 1e6 //nolint:gosec // horloge du film
	return float64(256-recul) > 1+cadenceMaximaleDesArmes()*ecoule
}
