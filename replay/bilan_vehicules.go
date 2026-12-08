package replay

// bilan_vehicules.go — LES TIRS DU GHOST, DE LA BANSHEE ET DU CHOPPER, QUE LE FILM N'ECRIT PAS.
//
// Ces armes de vehicule tirent en continu et n'ecrivent aucun tir (tir_continu_armes.go). Le film ecrit trois choses d'elles :
//
//   - le debut et la fin de chaque rafale (`bursts[]`), avec la cadence de l'arme lue dans son tag ;
//   - la numerotation des tirs du joueur, qui compte depuis zero au debut du match et avance pendant la rafale, mais repasse par zero tous
//     les 256 tirs : le numero du premier tir ecrit est le nombre de tirs d'avant lui, et le saut que chaque tir ecrit revele perd les tours
//     entiers ;
//   - le compteur « tirs tires » de l'API, au tableau des scores, ecrit a chaque elimination a la tete du joueur
//     ([objectives.EntryResolver.ShotsFiredWrites]).
//
// LA REGLE (role [precisionrules.RoleVehicule] de `regles.tsv`), en plus du bilan des autres armes :
//
//  1. TOURS LUS : l'ecriture lue est la derniere ecriture du compteur faite au plus tard au dernier tir ecrit du joueur et hors d'un trou de
//     numerotation ou une rafale de ces armes a deja tire (le compteur y a des coups que le bilan ne compte qu'a la fermeture du trou) ; a
//     defaut, la derniere lisible d'avant. Quand des rafales d'UNE SEULE de ces armes la precedent, 256 x l'arrondi de (compteur - reference)
//     / 256, ou la reference est le compte du bilan a cet instant, toutes regles comprises, hors armes de vehicule
//     ([armesDuJoueur.tirsJusqua]), plus le numero du premier tir ecrit. Exact : le compteur est celui de l'API. Deux de ces armes avant
//     l'ecriture : le compteur ne dit pas a laquelle vont les tours, pas de lecture.
//  2. TOURS ESTIMES : pour chaque trou qui contient une rafale et que la lecture ne couvre pas, 256 x l'arrondi de (cadence x duree des rafales
//     du trou - saut de numero) / 256 ; le saut du trou d'avant le premier tir ecrit est le numero de ce tir. Approximatif.
//  3. LA QUEUE : les rafales tirees apres le dernier tir ecrit, jusqu'a la fin du match ([axeDeFrames.finDuMatchUS]) : cadence x duree,
//     arrondi. Approximatif.
//
// LE COMPTEUR NE NOMME PAS L'ARME. Ses tours ne vont a ces armes que si aucune autre ne peut les avoir perdus ni gagnes hors du bilan a cet
// instant : sinon la lecture n'est pas faite et la regle 2 vaut pour tous les trous. C'est le cas quand le joueur a tire, avant l'ecriture,
// une rafale d'une autre arme sans tir ecrit (tourelles, Rayon de Sentinelle : leurs tours perdus ne sont pas au bilan a cet instant), ou
// quand il tenait avant elle une arme dont la passe des munitions donnera les tirs plus tard (bilan_munitions.go) : le Rayon, des sa
// premiere lecture du chargeur, rafale publiee ou non ; le Marteau, des sa premiere lecture de la batterie, quand la couche des projectiles
// crees n'est pas lue.
//
// Ces tirs vont a la ligne de l'arme du vehicule (celle dont les rafales pesent le plus dans le trou ou la queue). Le saut de numero que
// le tir ecrit revele reste a l'arme de ce tir, comme pour toute arme. Un tour n'est jamais retire : un arrondi negatif ne compte pas.
//
// CE QUE LA REGLE NE COUVRE PAS. Les tourelles du Warthog, du Wasp, du Falcon, du Scorpion et du Wraith (leur cadence reelle n'est pas
// prouvee : la tourelle du Warthog monte en regime) ; un bot (sa rafale n'a pas de piste nommee) ; un joueur sans aucun tir ecrit (il n'a pas
// de bilan). Les tirs d'avant le premier tir ecrit ne sont pas ajoutes au bilan. Les touches ne changent pas.

import (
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

// trouDeVehicule est un trou de numerotation d'un joueur : ]depuis, jusque], et le nombre de numeros que le tir ecrit qui le ferme a sautes.
type trouDeVehicule struct {
	depuis, jusque uint64
	sautes         int
}

// suiviDesVehicules porte, pour les joueurs qui tirent avec ces armes, leurs rafales, l'instant de leur premiere rafale d'une autre arme, les
// trous de leur numerotation et le numero de leur premier tir ecrit.
type suiviDesVehicules struct {
	rafales  map[string][]rafaleDeVehicule
	autres   map[string]uint64
	trous    map[string][]trouDeVehicule
	premiers map[string]int
}

// suivreLesVehicules range, par joueur, les rafales des armes de role [precisionrules.RoleVehicule] que porte un vehicule, et l'instant du
// debut de sa premiere rafale d'une autre arme. Le tireur est le joueur de la piste de la rafale ; un bot n'a pas de bilan par piste.
func suivreLesVehicules(rafales []FireBurst, r resolveurDeTouches) suiviDesVehicules {
	parCle := map[string]uint32{}
	for _, tag := range precisionrules.ArmesDuRole(precisionrules.RoleVehicule) {
		parCle[VehicleWeaponKey(tag)] = tag
	}
	v := suiviDesVehicules{rafales: map[string][]rafaleDeVehicule{}, autres: map[string]uint64{}, trous: map[string][]trouDeVehicule{},
		premiers: map[string]int{}}
	if r.axe.step == 0 {
		return v
	}
	for _, b := range rafales {
		xuid, piste := unitePortee(b.Slot, b.T0, r.tracks)
		if !piste || xuid == "" {
			continue
		}
		tag, ok := parCle[b.Weapon]
		if !ok || b.Vehicle == nil {
			debut := r.axe.origin + uint64(max(b.T0, 0))*r.axe.step //nolint:gosec // frame positive
			if d, vu := v.autres[xuid]; !vu || debut < d {
				v.autres[xuid] = debut
			}
			continue
		}
		v.rafales[xuid] = append(v.rafales[xuid], rafaleDeVehicule{t0: b.T0, t1: b.T1, tag: tag,
			parFrame: b.Rate * float64(r.axe.step) / microsecondesParSeconde})
	}
	return v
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

// premierTir retient, pour un joueur qui tire avec ces armes, le numero de son premier tir ecrit (les tirs d'avant lui) et le trou ]0, us]
// qu'il ferme.
func (v *suiviDesVehicules) premierTir(cle string, us uint64, numero int) {
	if v.rafales[cle] == nil {
		return
	}
	v.premiers[cle] = numero
	v.trous[cle] = append(v.trous[cle], trouDeVehicule{jusque: us, sautes: numero})
}

// noter retient, pour un joueur qui tire avec ces armes, le trou ]depuis, us] que le tir ecrit de l'instant `us` ferme.
func (v *suiviDesVehicules) noter(cle string, depuis, us uint64, sautes int) {
	if v.rafales[cle] == nil {
		return
	}
	v.trous[cle] = append(v.trous[cle], trouDeVehicule{depuis: depuis, jusque: us, sautes: sautes})
}

// compterLesVehicules ajoute, a chaque joueur qui a un bilan et tire avec ces armes, les tours et la queue de la regle de l'en-tete. Il se
// joue apres les regles des autres armes : la reference des tours lus est leur bilan.
func (c *compteurDeTirs) compterLesVehicules() {
	for _, cle := range slices.Sorted(maps.Keys(c.vehicules.rafales)) {
		if _, aUnBilan := c.bilan[cle]; aUnBilan {
			c.compterLesVehiculesDe(cle)
		}
	}
}

// compterLesVehiculesDe applique la regle de l'en-tete au joueur `cle`.
func (c *compteurDeTirs) compterLesVehiculesDe(cle string) {
	rafales, axe, dernier := c.vehicules.rafales[cle], c.r.axe, c.dernier[cle]
	ecriture, lue := c.ecritureLue(cle)
	lus := false
	for _, t := range c.vehicules.trous[cle] {
		tag, coups, aRafale := armeQuiPese(coupsParArme(rafales, axe, t.depuis, t.jusque))
		switch {
		case !aRafale:
		case lue && t.jusque <= ecriture.US:
			if !lus {
				lus = true
				c.ajouterAuVehicule(cle, tag, ecriture.US, c.toursLus(cle, ecriture), false)
			}
		default:
			c.ajouterAuVehicule(cle, tag, t.jusque, toursEntiers(coups-float64(t.sautes)), true)
		}
	}
	if c.fin > 0 {
		for tag, coups := range coupsParArme(rafales, axe, dernier, c.fin-1) {
			c.ajouterAuVehicule(cle, tag, c.fin-1, int(math.Round(coups)), true)
		}
	}
}

// ecritureLue rend l'ecriture du compteur que la regle 1 lit pour le joueur `cle` : la derniere lisible faite au plus tard a son dernier
// tir ecrit, quand ses tours ne peuvent venir que d'une seule de ces armes ; faux sinon (cf. l'en-tete).
func (c *compteurDeTirs) ecritureLue(cle string) (objectives.ShotsFiredWrite, bool) {
	lisible := func(us uint64) bool { return !c.dansUnTrouARafale(cle, us) }
	e, lue := derniereEcriture(c.in.TirsDuTableau[cle], min(c.fin, c.dernier[cle]+1), lisible)
	if !lue || !c.lectureAttribuable(cle, e.US) {
		return e, false
	}
	return e, len(coupsParArme(c.vehicules.rafales[cle], c.r.axe, 0, e.US)) == 1
}

// dansUnTrouARafale dit que l'instant `us` tombe dans un trou de numerotation du joueur `cle` ou une rafale de ces armes a deja tire : le
// compteur ecrit alors des coups de ce trou que le bilan ne compte qu'a sa fermeture.
func (c *compteurDeTirs) dansUnTrouARafale(cle string, us uint64) bool {
	for _, t := range c.vehicules.trous[cle] {
		if t.depuis < us && us < t.jusque && len(coupsParArme(c.vehicules.rafales[cle], c.r.axe, t.depuis, us)) > 0 {
			return true
		}
	}
	return false
}

// lectureAttribuable dit que les tours que le compteur ecrit a l'instant `us` ne peuvent venir que de ces armes : le joueur n'a tire avant
// lui aucune rafale d'une autre arme, n'a tenu ni le Rayon que la passe des munitions comptera, ni, sans la couche des projectiles crees,
// le Marteau qu'elle comptera (cf. l'en-tete).
func (c *compteurDeTirs) lectureAttribuable(cle string, us uint64) bool {
	if debut, vu := c.vehicules.autres[cle]; vu && debut <= us {
		return false
	}
	m := c.in.munitions[cle]
	if m.aRayon && m.rayon <= us {
		return false
	}
	return c.in.CreationsLues || !m.aMarteau || m.marteau > us
}

// derniereEcriture rend la derniere ecriture du compteur de tirs avant l'instant `avant` que `lisible` admet et qui ne descend sous aucune
// ecriture d'avant (une valeur plus basse est une emission hors d'ordre) ; faux sans ecriture.
func derniereEcriture(ecritures []objectives.ShotsFiredWrite, avant uint64, lisible func(uint64) bool) (objectives.ShotsFiredWrite, bool) {
	var e objectives.ShotsFiredWrite
	lue, haut := false, int64(-1)
	for _, w := range ecritures {
		if w.US >= avant || w.Shots < haut {
			continue
		}
		haut = w.Shots
		if lisible(w.US) {
			e, lue = w, true
		}
	}
	return e, lue
}

// toursLus rend les tirs des tours que le compteur ecrit `e` donne de plus que la reference du joueur `cle` a cet instant (cf. l'en-tete).
func (c *compteurDeTirs) toursLus(cle string, e objectives.ShotsFiredWrite) int {
	reference := c.armes[cle].tirsJusqua(e.US, estUneArmeDeVehicule) + c.vehicules.premiers[cle]
	return toursEntiers(float64(e.Shots) - float64(reference))
}

// estUneArmeDeVehicule dit que l'arme `tag` est de role [precisionrules.RoleVehicule].
func estUneArmeDeVehicule(tag uint32) bool {
	role, ok := precisionrules.RoleDeLArme(tag)
	return ok && role == precisionrules.RoleVehicule
}

// toursEntiers rend les tirs des tours entiers les plus proches de l'ecart `ecart` ; zero quand l'arrondi n'est pas positif.
func toursEntiers(ecart float64) int {
	return max(int(math.Round(ecart/tourDeLaNumerotation)), 0) * tourDeLaNumerotation
}

// ajouterAuVehicule ajoute `tirs` tirs, a l'instant `us`, a la ligne de l'arme de vehicule `tag` du joueur `cle`, approximatifs quand `approx`.
func (c *compteurDeTirs) ajouterAuVehicule(cle string, tag uint32, us uint64, tirs int, approx bool) {
	if tirs <= 0 {
		return
	}
	a := c.armes.arme(cle, uint64(tag)<<32)
	a.ajouter(us, tirs)
	if approx {
		a.shotsApprox += tirs
	}
}
