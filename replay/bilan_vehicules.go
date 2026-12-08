package replay

// bilan_vehicules.go — LES TIRS DU GHOST, DE LA BANSHEE ET DU CHOPPER, QUE LE FILM N'ECRIT PAS.
//
// Ces armes de vehicule tirent en continu et n'ecrivent aucun tir (tir_continu_armes.go). Le film ecrit trois choses d'elles :
//
//   - le debut et la fin de chaque rafale (`bursts[]`), avec la cadence de l'arme lue dans son tag ;
//   - la numerotation des tirs du joueur, qui avance pendant la rafale mais repasse par zero tous les 256 tirs : le saut que le tir ecrit
//     suivant revele perd les tours entiers ;
//   - le compteur « tirs tires » de l'API, au tableau des scores, ecrit a chaque elimination a la tete du joueur
//     ([objectives.EntryResolver.ShotsFiredWrites]) : a sa derniere ecriture, l'ecart entre ce compteur et la numerotation dit le nombre
//     de tours perdus jusque-la.
//
// LA REGLE (role [precisionrules.RoleVehicule] de `regles.tsv`), en plus du bilan de la numerotation :
//
//  1. TOURS LUS : quand un trou de numerotation qui contient une rafale de ces armes se ferme avant la derniere ecriture du compteur,
//     256 x l'arrondi de (compteur ecrit - numerotation a cet instant) / 256. Exact : le compteur est celui de l'API.
//  2. TOURS ESTIMES : pour chaque trou qui contient une rafale et se ferme apres cette ecriture (tous les trous sans ecriture), 256 x
//     l'arrondi de (cadence x duree des rafales du trou - saut de numero) / 256. Approximatif.
//  3. LA QUEUE : les rafales tirees apres le dernier tir ecrit et apres la derniere ecriture, jusqu'a la fin du match
//     ([axeDeFrames.finDuMatchUS]) : cadence x duree, arrondi. Approximatif.
//
// Ces tirs vont a la ligne de l'arme du vehicule (celle dont les rafales pesent le plus dans le trou ou la queue). Le saut de numero que
// le tir ecrit revele reste a l'arme de ce tir, comme pour toute arme. Un tour n'est jamais retire : un arrondi negatif ne compte pas.
//
// CE QUE LA REGLE NE COUVRE PAS. Les tourelles du Warthog, du Wasp, du Falcon, du Scorpion et du Wraith (leur cadence reelle n'est pas
// prouvee : la tourelle du Warthog monte en regime) ; un bot (sa rafale n'a pas de piste nommee) ; un joueur sans aucun tir ecrit (il n'a pas
// de bilan). Les touches ne changent pas.

import (
	"cmp"
	"maps"
	"math"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
)

// tourDeLaNumerotation est le nombre de numeros de tir avant le retour a zero.
const tourDeLaNumerotation = 2 * demiTourDeLaNumerotation

// microsecondesParSeconde convertit la cadence d'une rafale (coups par seconde) en coups par microseconde du film.
const microsecondesParSeconde = 1_000_000

// rafaleDeVehicule est une rafale publiee d'une arme de role vehicule : ses frames (bornes comprises), l'arme et sa cadence.
type rafaleDeVehicule struct {
	t0, t1 int
	tag    uint32
	// parFrame est la cadence de la rafale en coups par frame de l'axe.
	parFrame float64
}

// rafalesDesVehicules rend, par joueur, les rafales des armes de role [precisionrules.RoleVehicule] que porte un vehicule. Le tireur est le
// joueur de la piste de la rafale ; un bot n'a pas de bilan par piste.
func rafalesDesVehicules(rafales []FireBurst, r resolveurDeTouches) map[string][]rafaleDeVehicule {
	parCle := map[string]uint32{}
	for _, tag := range precisionrules.ArmesDuRole(precisionrules.RoleVehicule) {
		parCle[VehicleWeaponKey(tag)] = tag
	}
	out := map[string][]rafaleDeVehicule{}
	for _, b := range rafales {
		tag, ok := parCle[b.Weapon]
		if !ok || b.Vehicle == nil || r.axe.step == 0 {
			continue
		}
		xuid, piste := unitePortee(b.Slot, b.T0, r.tracks)
		if !piste || xuid == "" {
			continue
		}
		out[xuid] = append(out[xuid], rafaleDeVehicule{t0: b.T0, t1: b.T1, tag: tag,
			parFrame: b.Rate * float64(r.axe.step) / microsecondesParSeconde})
	}
	return out
}

// framesDans rend le nombre de frames de la rafale dont l'instant tombe dans ]depuis, jusque] (microsecondes du film).
func (b rafaleDeVehicule) framesDans(axe axeDeFrames, depuis, jusque uint64) int {
	if jusque < axe.origin {
		return 0
	}
	premiere := 0
	if depuis >= axe.origin {
		premiere = int((depuis-axe.origin)/axe.step) + 1 //nolint:gosec // ecart borne par la duree du film
	}
	derniere := int((jusque - axe.origin) / axe.step) //nolint:gosec // ecart borne par la duree du film
	// Frames de la rafale (bornes comprises) ramenees a la fenetre ; ce n'est pas le recouvrement piste <-> vie du nommage.
	debut, fin := max(b.t0, premiere), min(b.t1, derniere)
	if fin < debut {
		return 0
	}
	return fin - debut + 1
}

// coupsParArme rend, par arme, les coups que les rafales tirent dans ]depuis, jusque] a leur cadence.
func coupsParArme(rafales []rafaleDeVehicule, axe axeDeFrames, depuis, jusque uint64) map[uint32]float64 {
	out := map[uint32]float64{}
	for _, b := range rafales {
		if n := b.framesDans(axe, depuis, jusque); n > 0 {
			out[b.tag] += b.parFrame * float64(n)
		}
	}
	return out
}

// armeQuiPese rend l'arme qui tire le plus de coups, et leur somme ; faux sans coup.
func armeQuiPese(coups map[uint32]float64) (uint32, float64, bool) {
	tags := slices.Sorted(maps.Keys(coups))
	var choisie uint32
	total, plus := 0.0, -1.0
	for _, tag := range tags {
		total += coups[tag]
		if coups[tag] > plus {
			choisie, plus = tag, coups[tag]
		}
	}
	return choisie, total, len(tags) > 0
}

// trouDeVehicule est un trou de numerotation d'un joueur : ]depuis, jusque], et le nombre de numeros que le tir ecrit qui le ferme a sautes.
type trouDeVehicule struct {
	depuis, jusque uint64
	sautes         int
}

// positionDatee est la position de la numerotation d'un joueur apres son tir ecrit de l'instant `us`.
type positionDatee struct {
	us       uint64
	position int
}

// suiviDesVehicules porte, pour les joueurs qui tirent avec ces armes, les rafales, les trous et les positions de la numerotation.
type suiviDesVehicules struct {
	rafales   map[string][]rafaleDeVehicule
	trous     map[string][]trouDeVehicule
	positions map[string][]positionDatee
}

// noter retient, pour un joueur qui tire avec ces armes, le trou ]depuis, us] que le tir ecrit de l'instant `us` ferme et la position de sa
// numerotation apres lui.
func (v *suiviDesVehicules) noter(cle string, depuis, us uint64, sautes, position int) {
	if v.rafales[cle] == nil {
		return
	}
	v.trous[cle] = append(v.trous[cle], trouDeVehicule{depuis: depuis, jusque: us, sautes: sautes})
	v.positions[cle] = append(v.positions[cle], positionDatee{us: us, position: position})
}

// compterLesVehicules ajoute, a chaque joueur qui a un bilan et tire avec ces armes, les tours et la queue de la regle de l'en-tete.
func (c *compteurDeTirs) compterLesVehicules() {
	for _, cle := range slices.Sorted(maps.Keys(c.vehicules.rafales)) {
		if _, aUnBilan := c.bilan[cle]; aUnBilan {
			c.compterLesVehiculesDe(cle)
		}
	}
}

// compterLesVehiculesDe applique la regle de l'en-tete au joueur `cle`.
func (c *compteurDeTirs) compterLesVehiculesDe(cle string) {
	rafales, axe := c.vehicules.rafales[cle], c.r.axe
	ecriture, lue := derniereEcriture(c.in.TirsDuTableau[cle], c.fin)
	lus := false
	for _, t := range c.vehicules.trous[cle] {
		tag, coups, aRafale := armeQuiPese(coupsParArme(rafales, axe, t.depuis, t.jusque))
		switch {
		case !aRafale:
		case lue && t.jusque <= ecriture.US:
			if !lus {
				lus = true
				c.ajouterAuVehicule(cle, tag, c.toursLus(cle, ecriture), false)
			}
		default:
			c.ajouterAuVehicule(cle, tag, toursEntiers(coups-float64(t.sautes)), true)
		}
	}
	depuis := c.dernier[cle]
	if lue {
		depuis = max(depuis, ecriture.US)
	}
	if c.fin > 0 {
		for tag, coups := range coupsParArme(rafales, axe, depuis, c.fin-1) {
			c.ajouterAuVehicule(cle, tag, int(math.Round(coups)), true)
		}
	}
}

// derniereEcriture rend la derniere ecriture du compteur de tirs avant la fin du match `fin` qui ne descend sous aucune ecriture d'avant
// (une valeur plus basse est une emission hors d'ordre) ; faux sans ecriture.
func derniereEcriture(ecritures []objectives.ShotsFiredWrite, fin uint64) (objectives.ShotsFiredWrite, bool) {
	var e objectives.ShotsFiredWrite
	lue := false
	for _, w := range ecritures {
		if w.US < fin && (!lue || w.Shots >= e.Shots) {
			e, lue = w, true
		}
	}
	return e, lue
}

// toursLus rend les tirs des tours que la numerotation du joueur `cle` a perdus jusqu'a l'ecriture du compteur `e`.
func (c *compteurDeTirs) toursLus(cle string, e objectives.ShotsFiredWrite) int {
	ps := c.vehicules.positions[cle]
	i, _ := slices.BinarySearchFunc(ps, e.US+1, func(p positionDatee, us uint64) int { return cmp.Compare(p.us, us) })
	position := 0
	if i > 0 {
		position = ps[i-1].position
	}
	return toursEntiers(float64(e.Shots) - float64(position))
}

// toursEntiers rend les tirs des tours entiers les plus proches de l'ecart `ecart` ; zero quand l'arrondi n'est pas positif.
func toursEntiers(ecart float64) int {
	return max(int(math.Round(ecart/tourDeLaNumerotation)), 0) * tourDeLaNumerotation
}

// ajouterAuVehicule ajoute `tirs` tirs a la ligne de l'arme de vehicule `tag` du joueur `cle`, approximatifs quand `approx`.
func (c *compteurDeTirs) ajouterAuVehicule(cle string, tag uint32, tirs int, approx bool) {
	if tirs <= 0 {
		return
	}
	a := c.armes.arme(cle, uint64(tag)<<32)
	a.shots += tirs
	if approx {
		a.shotsApprox += tirs
	}
}
