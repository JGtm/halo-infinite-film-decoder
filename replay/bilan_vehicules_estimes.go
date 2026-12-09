package replay

// bilan_vehicules_estimes.go — LES PARTS ESTIMEES DES TIRS DES ARMES DE VEHICULE ET DES TOURELLES (regles 2 et 3 de bilan_vehicules.go).
//
// Ce que le compteur de tirs ne couvre pas se compte a la cadence de l'arme, et c'est une ESTIMATION : chaque part porte ses tirs dans
// [WeaponStat.ShotsApprox] et declenche son repli nomme du registre (`internal/facts/fallback`), compte par film dans `coverage.fallbacks`.
//
//   - LE GHOST, LA BANSHEE ET LE CHOPPER : pour chaque trou de numerotation a rafale que la part lue ne couvre pas, 256 x l'arrondi de
//     (cadence x duree des rafales du trou - saut de numero) / 256 ; le saut du trou d'avant le premier tir ecrit est le numero de ce tir.
//     Puis la queue : cadence x duree des rafales apres le dernier tir ecrit, jusqu'a la fin du match ([axeDeFrames.finDuMatchUS]), arrondi.
//   - LES TOURELLES DU WARTHOG, DU WASP ET DU WRAITH : pour chaque trou non couvert, les tours que le modele de la numerotation choisit, plus
//     l'ecart entre le modele nominal et lui (le sixieme que la numerotation du Warthog ne compte pas) ; SEULEMENT SI le saut de numero
//     s'accorde au modele de la numerotation, modulo 256, a [precisionrules] `garde_tourelle_part` des coups ou `garde_tourelle_tirs` tirs
//     pres. Une rafale publiee sans aucun coup tire (mesure du 2026-12-09 : 10 trous sur 65 au Warthog en HI_1_13_0) ne s'accorde pas : la
//     garde l'ecarte. Puis la queue, au modele nominal, sans garde possible (aucun tir ecrit ne la ferme).
//   - LES TOURELLES DU SCORPION ET DU FALCON : rien (decision du 2026-12-09 : leur cadence n'est pas etablie par la mesure). Un trou ou une
//     queue ou l'une d'elles tire aussi ne s'estime pas du tout ([toutesEstimables]) : ses coups iraient a la ligne d'une autre arme.

import (
	"math"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
)

// partEstimee nomme la regle d'une part estimee : chacune a son repli au registre.
type partEstimee int

const (
	toursALaCadence partEstimee = iota
	queueALaCadence
	toursDeLaTourelle
	queueDeLaTourelle
)

// estimerLeTrou applique la regle 2 au trou `t` du joueur `cle`, que la part lue ne couvre pas.
func (c *compteurDeTirs) estimerLeTrou(cle string, t trouDeVehicule) {
	rafales, axe := c.vehicules.rafales[cle], c.r.axe
	auTic := coupsParArme(rafales, axe, t.depuis, t.jusque, true)
	if !toutesEstimables(auTic) {
		return
	}
	tag, coups, aRafale := armeQuiPese(auTic)
	if !aRafale {
		return
	}
	switch role, _ := roleDuVehicule(tag); role {
	case precisionrules.RoleVehicule:
		c.estimer(cle, tag, t.jusque, toursEntiers(coups-float64(t.sautes)), toursALaCadence)
	case precisionrules.RoleTourelle:
		if !concorde(coups, t.sautes) {
			return
		}
		_, nominal, _ := armeQuiPese(coupsParArme(rafales, axe, t.depuis, t.jusque, false))
		c.estimer(cle, tag, t.jusque, toursEntiers(coups-float64(t.sautes))+max(int(math.Round(nominal-coups)), 0), toursDeLaTourelle)
	}
}

// concorde dit que le saut de numero `sautes` d'un trou s'accorde, modulo 256, aux `coups` que le modele de la numerotation y compte : a
// la part `garde_tourelle_part` des coups ou a `garde_tourelle_tirs` tirs pres (`regles.tsv`).
func concorde(coups float64, sautes int) bool {
	reste := coups - float64(sautes)
	reste -= tourDeLaNumerotation * math.Round(reste/tourDeLaNumerotation)
	return math.Abs(reste) <= max(precisionrules.Constante("garde_tourelle_tirs"), precisionrules.Constante("garde_tourelle_part")*coups)
}

// compterLaQueue applique la regle 3 au joueur `cle` : ses rafales apres son dernier tir ecrit, jusqu'a la fin du match, au modele nominal.
func (c *compteurDeTirs) compterLaQueue(cle string) {
	if c.fin == 0 {
		return
	}
	queue := coupsParArme(c.vehicules.rafales[cle], c.r.axe, c.dernier[cle], c.fin-1, false)
	if !toutesEstimables(queue) {
		return
	}
	for tag, coups := range queue {
		switch role, _ := roleDuVehicule(tag); role {
		case precisionrules.RoleVehicule:
			c.estimer(cle, tag, c.fin-1, int(math.Round(coups)), queueALaCadence)
		case precisionrules.RoleTourelle:
			c.estimer(cle, tag, c.fin-1, int(math.Round(coups)), queueDeLaTourelle)
		}
	}
}

// estimer ajoute `tirs` tirs approximatifs, a l'instant `us`, a la ligne de l'arme de vehicule `tag` du joueur `cle`, et compte le repli de
// la part `part`.
func (c *compteurDeTirs) estimer(cle string, tag uint32, us uint64, tirs int, part partEstimee) {
	a := c.ajouterAuVehicule(cle, tag, us, tirs)
	if a == nil {
		return
	}
	a.shotsApprox += tirs
	switch part {
	case toursALaCadence:
		c.replis.Declenche(fallback.NomToursDuVehiculeALaCadence)
	case queueALaCadence:
		c.replis.Declenche(fallback.NomQueueDuVehiculeALaCadence)
	case toursDeLaTourelle:
		c.replis.Declenche(fallback.NomToursDeLaTourelleAuModeleDuTag)
	case queueDeLaTourelle:
		c.replis.Declenche(fallback.NomQueueDeLaTourelleAuModeleDuTag)
	}
}

// toutesEstimables dit que chaque arme qui tire des coups dans `coups` a un modele que la regle estime (role [precisionrules.RoleVehicule]
// ou [precisionrules.RoleTourelle]). Un trou ou une queue ou tire aussi une arme a part lue seule (le Scorpion, le Falcon) ne s'estime pas :
// ses coups iraient a la ligne d'une autre arme.
func toutesEstimables(coups map[uint32]float64) bool {
	for tag, n := range coups {
		if n <= 0 {
			continue
		}
		if role, _ := roleDuVehicule(tag); role != precisionrules.RoleVehicule && role != precisionrules.RoleTourelle {
			return false
		}
	}
	return true
}
