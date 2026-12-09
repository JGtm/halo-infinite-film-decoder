package replay

// bilan_vehicules.go — LES TIRS DES ARMES DE VEHICULE ET DES TOURELLES, QUE LE FILM N'ECRIT PAS.
//
// Ces armes tirent en continu et n'ecrivent aucun tir (tir_continu_armes.go) : le Ghost, la Banshee et le Chopper (role
// [precisionrules.RoleVehicule] de `regles.tsv`), les tourelles du Warthog, du Wasp et du Wraith ([precisionrules.RoleTourelle]), celles du
// Scorpion et du Falcon ([precisionrules.RoleTourelleExacte]). Le film ecrit trois choses d'elles :
//
//   - le debut et la fin de chaque rafale (`bursts[]`) ; la cadence de l'arme se lit dans son tag (tir_continu_cadence.go) ;
//   - la numerotation des tirs du joueur, qui compte depuis zero au debut du match et avance pendant la rafale, mais repasse par zero tous
//     les 256 tirs : le numero du premier tir ecrit est le nombre de tirs d'avant lui, et le saut que chaque tir ecrit revele perd les tours
//     entiers ;
//   - le compteur « tirs tires » de l'API, au tableau des scores, ecrit a chaque elimination a la tete du joueur
//     ([objectives.EntryResolver.ShotsFiredWrites]).
//
// LA REGLE, en plus du bilan des autres armes :
//
//  0. LES TIRS D'AVANT LE PREMIER TIR ECRIT : quand UNE SEULE de ces armes tire des coups avant le premier tir ecrit du joueur, et qu'aucune
//     autre arme sans tir ecrit ne peut les avoir tires (cf. plus bas), le numero de ce tir est le nombre de tirs d'avant lui ; il va a
//     l'arme de ces rafales. Exact (modulo les tours, que les regles 1 et 2 comptent). Sans rafale ecrite avant, le numero n'est pas compte :
//     mesure du 2026-12-09, le compteur de l'API contredit alors le manque pour 4 joueurs sur 14.
//  1. LA PART LUE, PAR SEGMENT. Les ecritures lisibles du compteur (au plus tard au dernier tir ecrit, au plus tot au premier, hors d'un trou de
//     numerotation ou une rafale de ces armes a deja tire, jamais plus basses qu'une ecriture d'avant) coupent le match en segments. Un
//     segment dont les rafales sont d'UNE SEULE de ces armes, et que personne d'autre ne peut expliquer, est LU : l'ecart entre ce que le
//     compteur et la reference ont gagne sur le segment, ou la reference est le compte du bilan, toutes regles comprises, hors armes de
//     vehicule ([armesDuJoueur.tirsJusqua]), plus le numero du premier tir ecrit. Il donne 256 x l'arrondi de l'ecart / 256 ; pour une arme
//     HORS DU TIC ([continuousWeapon.horsDuTic] : Warthog, Scorpion, Falcon), dont la numerotation avance moins vite que le compteur, l'ecart
//     entier. Exact : le compteur est celui de l'API. Les trous du segment sont couverts.
//  2. LES TROUS NON COUVERTS (bilan_vehicules_estimes.go) : le Ghost, la Banshee et le Chopper a leur cadence, les tourelles du Warthog, du
//     Wasp et du Wraith au modele du tag sous la garde de concordance du saut de numero ; rien pour le Scorpion et le Falcon. Approximatif.
//  3. LA QUEUE (meme fichier) : les rafales apres le dernier tir ecrit, jusqu'a la fin du match. Approximatif ; rien pour le Scorpion et le
//     Falcon.
//
// LE COMPTEUR NE NOMME PAS L'ARME. Ses tours ne vont a ces armes que si aucune autre ne peut les avoir perdus ni gagnes hors du bilan : un
// segment n'est pas lu quand ses rafales sont de deux de ces armes, quand il recouvre une rafale d'une autre arme sans tir ecrit (le Rayon
// de Sentinelle), ou quand le joueur tenait deja une arme dont la passe des munitions donnera les tirs plus tard (bilan_munitions.go) : le
// Rayon, des sa premiere lecture du chargeur, rafale publiee ou non ; le Marteau, des sa premiere lecture de la batterie, quand la couche des
// projectiles crees n'est pas lue. La meme condition garde la regle 0.
//
// Ces tirs vont a la ligne de l'arme du vehicule (celle dont les rafales pesent le plus dans le trou ou le segment). Le saut de numero que
// le tir ecrit revele reste a l'arme de ce tir, comme pour toute arme. Un tour n'est jamais retire : un arrondi negatif ne compte pas.
//
// CE QUE LA REGLE NE COUVRE PAS. Un bot (sa rafale n'a pas de piste nommee) ; un joueur sans aucun tir ecrit (il n'a pas de bilan). Les
// touches ne changent pas.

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

// rafaleDeVehicule est une rafale publiee d'une arme de vehicule : ses frames (bornes comprises), l'arme et sa cadence.
type rafaleDeVehicule struct {
	t0, t1 int
	tag    uint32
	// parFrame est la cadence de la rafale en coups par frame de l'axe : le compte d'une arme a cadence constante sur le tic.
	parFrame float64
	// arme est ce que le tag de l'arme dit de sa cadence ; s0 le regime a la pose de la gachette, garde depuis la rafale precedente de la
	// meme arme (tir_continu_cadence.go).
	arme continuousWeapon
	s0   float64
}

// trouDeVehicule est un trou de numerotation d'un joueur : ]depuis, jusque], et le nombre de numeros que le tir ecrit qui le ferme a sautes.
type trouDeVehicule struct {
	depuis, jusque uint64
	sautes         int
}

// suiviDesVehicules porte, pour les joueurs qui tirent avec ces armes, leurs rafales, leurs rafales d'une autre arme, les trous de leur
// numerotation et le numero de leur premier tir ecrit.
type suiviDesVehicules struct {
	rafales  map[string][]rafaleDeVehicule
	autres   map[string][]intervalleDeRafale
	trous    map[string][]trouDeVehicule
	premiers map[string]int
}

// roleDuVehicule rend le role de l'arme `tag` quand c'est une arme de vehicule de ce bilan.
func roleDuVehicule(tag uint32) (precisionrules.Role, bool) {
	role, ok := precisionrules.RoleDeLArme(tag)
	switch {
	case !ok:
		return "", false
	case role == precisionrules.RoleVehicule, role == precisionrules.RoleTourelle, role == precisionrules.RoleTourelleExacte:
		return role, true
	}
	return "", false
}

// estUneArmeDeVehicule dit que l'arme `tag` est une arme de vehicule de ce bilan.
func estUneArmeDeVehicule(tag uint32) bool {
	_, ok := roleDuVehicule(tag)
	return ok
}

// suivreLesVehicules range, par joueur, les rafales des armes de vehicule que porte un vehicule, et ses rafales d'une autre arme. Le tireur
// est le joueur de la piste de la rafale ; un bot n'a pas de bilan par piste.
func suivreLesVehicules(rafales []FireBurst, r resolveurDeTouches) suiviDesVehicules {
	parCle := map[string]uint32{}
	for _, role := range []precisionrules.Role{precisionrules.RoleVehicule, precisionrules.RoleTourelle, precisionrules.RoleTourelleExacte} {
		for _, tag := range precisionrules.ArmesDuRole(role) {
			parCle[VehicleWeaponKey(tag)] = tag
		}
	}
	v := suiviDesVehicules{rafales: map[string][]rafaleDeVehicule{}, autres: map[string][]intervalleDeRafale{},
		trous: map[string][]trouDeVehicule{}, premiers: map[string]int{}}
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
			v.autres[xuid] = append(v.autres[xuid], intervalleDeRafale{
				debut: r.axe.origin + uint64(max(b.T0, 0))*r.axe.step,   //nolint:gosec // frame positive
				fin:   r.axe.origin + uint64(max(b.T1+1, 0))*r.axe.step, //nolint:gosec // frame positive
			})
			continue
		}
		v.rafales[xuid] = append(v.rafales[xuid], rafaleDeVehicule{t0: b.T0, t1: b.T1, tag: tag,
			parFrame: b.Rate * float64(r.axe.step) / microsecondesParSeconde, arme: continuousWeaponsByTag[tag]})
	}
	for _, s := range v.rafales {
		poserLesRegimes(s, r.axe)
	}
	return v
}

// poserLesRegimes pose le regime de chaque rafale a la pose de la gachette : celui que la rafale precedente de la meme arme a atteint,
// retombe pendant la pause entre les deux.
func poserLesRegimes(rafales []rafaleDeVehicule, axe axeDeFrames) {
	slices.SortStableFunc(rafales, func(a, b rafaleDeVehicule) int { return a.t0 - b.t0 })
	type fin struct {
		s  float64
		t1 int
	}
	pas := float64(axe.step) / microsecondesParSeconde
	derniere := map[uint32]fin{}
	for i := range rafales {
		b := &rafales[i]
		if f, vu := derniere[b.tag]; vu {
			b.s0 = b.arme.retombe(f.s, float64(b.t0-f.t1-1)*pas)
		}
		derniere[b.tag] = fin{s: b.arme.regimeApres(b.s0, float64(b.t1-b.t0+1)*pas), t1: b.t1}
	}
}

// framesDans rend la premiere frame de la rafale dont l'instant tombe dans ]depuis, jusque] (microsecondes du film), et leur nombre.
func (b rafaleDeVehicule) framesDans(axe axeDeFrames, depuis, jusque uint64) (premiere, n int) {
	if jusque < axe.origin {
		return 0, 0
	}
	debut := 0
	if depuis >= axe.origin {
		debut = int((depuis-axe.origin)/axe.step) + 1 //nolint:gosec // ecart borne par la duree du film
	}
	derniere := int((jusque - axe.origin) / axe.step) //nolint:gosec // ecart borne par la duree du film
	debut, fin := max(b.t0, debut), min(b.t1, derniere)
	if fin < debut {
		return 0, 0
	}
	return debut, fin - debut + 1
}

// coupsDans rend les coups que la rafale tire dans ]depuis, jusque], au modele de la numerotation (`auTic`) ou au modele nominal.
func (b rafaleDeVehicule) coupsDans(axe axeDeFrames, depuis, jusque uint64, auTic bool) float64 {
	premiere, n := b.framesDans(axe, depuis, jusque)
	if n == 0 {
		return 0
	}
	if !b.arme.monte() && (!auTic || !b.arme.horsDuTic()) {
		return b.parFrame * float64(n)
	}
	pas := float64(axe.step) / microsecondesParSeconde
	e0 := float64(premiere-b.t0) * pas
	return b.arme.coupsEntre(b.s0, e0, e0+float64(n)*pas, auTic)
}

// coupsParArme rend, par arme, les coups que les rafales tirent dans ]depuis, jusque], au modele de la numerotation ou au modele nominal.
func coupsParArme(rafales []rafaleDeVehicule, axe axeDeFrames, depuis, jusque uint64, auTic bool) map[uint32]float64 {
	out := map[uint32]float64{}
	for _, b := range rafales {
		if _, n := b.framesDans(axe, depuis, jusque); n > 0 {
			out[b.tag] += b.coupsDans(axe, depuis, jusque, auTic)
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

// armesQuiTirent rend, triees, les armes qui tirent au moins un coup dans `coups`.
func armesQuiTirent(coups map[uint32]float64) []uint32 {
	var out []uint32
	for _, tag := range slices.Sorted(maps.Keys(coups)) {
		if coups[tag] > 0 {
			out = append(out, tag)
		}
	}
	return out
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

// compterLesVehicules ajoute, a chaque joueur qui a un bilan et tire avec ces armes, les tirs de la regle de l'en-tete. Il se joue apres les
// regles des autres armes : la reference de la part lue est leur bilan.
func (c *compteurDeTirs) compterLesVehicules() {
	for _, cle := range slices.Sorted(maps.Keys(c.vehicules.rafales)) {
		if _, aUnBilan := c.bilan[cle]; aUnBilan {
			c.compterLesVehiculesDe(cle)
		}
	}
}

// compterLesVehiculesDe applique la regle de l'en-tete au joueur `cle`.
func (c *compteurDeTirs) compterLesVehiculesDe(cle string) {
	c.compterLesTirsDAvant(cle)
	lus := c.lireLesSegments(cle)
	for _, t := range c.vehicules.trous[cle] {
		if !lus.couvrent(t.jusque) {
			c.estimerLeTrou(cle, t)
		}
	}
	c.compterLaQueue(cle)
}

// compterLesTirsDAvant applique la regle 0 au joueur `cle` : le numero de son premier tir ecrit va a l'arme des rafales ecrites avant lui.
func (c *compteurDeTirs) compterLesTirsDAvant(cle string) {
	trous, premier := c.vehicules.trous[cle], c.vehicules.premiers[cle]
	if len(trous) == 0 || premier <= 0 {
		return
	}
	us := trous[0].jusque
	tirent := armesQuiTirent(coupsParArme(c.vehicules.rafales[cle], c.r.axe, 0, us, true))
	if len(tirent) == 1 && c.attribuable(cle, 0, us) {
		c.ajouterAuVehicule(cle, tirent[0], us, premier)
	}
}

// segmentsLus sont les segments ]depuis, jusque] que la part lue couvre.
type segmentsLus [][2]uint64

// couvrent dit qu'un segment lu contient l'instant `us`.
func (s segmentsLus) couvrent(us uint64) bool {
	for _, g := range s {
		if g[0] < us && us <= g[1] {
			return true
		}
	}
	return false
}

// lireLesSegments applique la regle 1 au joueur `cle` et rend les segments lus.
func (c *compteurDeTirs) lireLesSegments(cle string) segmentsLus {
	var lus segmentsLus
	var avant objectives.ShotsFiredWrite
	refAvant := 0
	for _, e := range c.ecrituresLisibles(cle) {
		ref := c.armes[cle].tirsJusqua(e.US, estUneArmeDeVehicule) + c.vehicules.premiers[cle]
		coups := coupsParArme(c.vehicules.rafales[cle], c.r.axe, avant.US, e.US, true)
		if len(coups) == 1 && c.attribuable(cle, avant.US, e.US) {
			tag := slices.Collect(maps.Keys(coups))[0]
			ecart := float64(e.Shots-avant.Shots) - float64(ref-refAvant)
			tirs := toursEntiers(ecart)
			if continuousWeaponsByTag[tag].horsDuTic() {
				tirs = max(int(math.Round(ecart)), 0)
			}
			c.ajouterAuVehicule(cle, tag, e.US, tirs)
			lus = append(lus, [2]uint64{avant.US, e.US})
		}
		avant, refAvant = e, ref
	}
	return lus
}

// ecrituresLisibles rend les ecritures du compteur du joueur `cle` que la regle 1 lit, dans l'ordre (cf. l'en-tete).
func (c *compteurDeTirs) ecrituresLisibles(cle string) []objectives.ShotsFiredWrite {
	trous := c.vehicules.trous[cle]
	if len(trous) == 0 {
		return nil
	}
	premier, avant := trous[0].jusque, min(c.fin, c.dernier[cle]+1)
	var out []objectives.ShotsFiredWrite
	haut := int64(-1)
	for _, w := range c.in.TirsDuTableau[cle] {
		if w.US >= avant || w.Shots < haut {
			continue // apres le dernier tir ecrit, ou plus basse qu'une ecriture d'avant (une emission hors d'ordre)
		}
		haut = w.Shots
		if w.US >= premier && !c.dansUnTrouARafale(cle, w.US) {
			out = append(out, w)
		}
	}
	return out
}

// dansUnTrouARafale dit que l'instant `us` tombe dans un trou de numerotation du joueur `cle` ou une rafale de ces armes a deja tire : le
// compteur ecrit alors des coups de ce trou que le bilan ne compte qu'a sa fermeture.
func (c *compteurDeTirs) dansUnTrouARafale(cle string, us uint64) bool {
	for _, t := range c.vehicules.trous[cle] {
		if t.depuis < us && us < t.jusque && aDesRafales(c.vehicules.rafales[cle], c.r.axe, t.depuis, us) {
			return true
		}
	}
	return false
}

// aDesRafales dit qu'une rafale tire dans ]depuis, jusque].
func aDesRafales(rafales []rafaleDeVehicule, axe axeDeFrames, depuis, jusque uint64) bool {
	for _, b := range rafales {
		if _, n := b.framesDans(axe, depuis, jusque); n > 0 {
			return true
		}
	}
	return false
}

// attribuable dit que les tirs que le compteur gagne dans ]depuis, jusque] ne peuvent venir, hors du bilan, que de ces armes : aucune rafale
// d'une autre arme ne recouvre l'intervalle, le joueur n'a tenu, au plus tard a sa fin, ni le Rayon que la passe des munitions comptera, ni,
// sans la couche des projectiles crees, le Marteau qu'elle comptera (cf. l'en-tete).
func (c *compteurDeTirs) attribuable(cle string, depuis, jusque uint64) bool {
	if recouvre(c.vehicules.autres[cle], depuis, jusque+1) {
		return false
	}
	m := c.in.munitions[cle]
	if m.aRayon && m.rayon <= jusque {
		return false
	}
	return c.in.CreationsLues || !m.aMarteau || m.marteau > jusque
}

// toursEntiers rend les tirs des tours entiers les plus proches de l'ecart `ecart` ; zero quand l'arrondi n'est pas positif.
func toursEntiers(ecart float64) int {
	return max(int(math.Round(ecart/tourDeLaNumerotation)), 0) * tourDeLaNumerotation
}

// ajouterAuVehicule ajoute `tirs` tirs, a l'instant `us`, a la ligne de l'arme de vehicule `tag` du joueur `cle`, et rend cette ligne ; nil
// sans tir.
func (c *compteurDeTirs) ajouterAuVehicule(cle string, tag uint32, us uint64, tirs int) *armeDuBilan {
	if tirs <= 0 {
		return nil
	}
	a := c.armes.arme(cle, uint64(tag)<<32)
	a.ajouter(us, tirs)
	return a
}
