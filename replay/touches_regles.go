package replay

// touches_regles.go — LE COMPTE DES TOUCHES PAR ARME : LES REGLES PHYSIQUES, LES COEFFICIENTS AJUSTES, LES CIBLES QUI NE SONT PAS DES JOUEURS.
//
// L'API compte une touche par projectile qui touche ; le film n'ecrit que des messages de degat. Le compte du bilan (`shotStats[].weapons[].hits`)
// se lit sur ces messages par les regles de precisionrules/data/regles.tsv (mesure du 2026-12-06 contre l'API) :
//
//   - REGLES PHYSIQUES, tous les modes : une touche par message de degat d'arme sur un bipede (joueur, bot, corps hors de sa vie publiee),
//     coup direct compte autant de fois qu'il est ecrit ; les plombs d'un fusil a pompe, une par victime et par instant ; une explosion ou un
//     effet d'un groupe, une par (auteur, instant, effet, unite blessee) ; l'impact direct d'une roquette ou d'un Hydra vaut zero (la zone le
//     compte). Ne comptent pas : les degats sur soi, apres la fin du film moins sa queue ([queueDuFilmUS]), la melee, l'epee, les grenades,
//     les collisions (tout effet dont la cause n'est pas une arme, le Marteau excepte), le degat continu du Disrupteur, les zones sur un objet
//     ou un vehicule. Une victime deja morte compte.
//   - LE MARTEAU : l'effet dont l'etiquette de damagetag nomme le Marteau compte sur un bipede, une fois par (auteur, instant, effet, unite
//     blessee) ; l'Epee non.
//   - COEFFICIENTS AJUSTES des modes a armes aleatoires ([Options.RandomStarts]) : chaque groupe de la table a sa valeur. Une valeur qui
//     differe de la physique rend la touche approximative.
//   - CIBLES OBJET OU VEHICULE : un coup direct hors zone, sans plombs, compte le coefficient de sa categorie de cible (table `cible`), tous
//     modes, approximatif. La categorie se lit sur l'effet (Rayon, Calcineur), sur la classe de l'effet (arme de vehicule) ou sur le type de la
//     cible (vehicule publie ou autre objet).
//   - BOTS : un bot est un bipede (sa victime se publie, son auteur a sa fiche) ; tout compte de bot est approximatif (bilan_tirs.go).
//
// COMMENT LE MODE EST RECONNU. Le document du decodeur ne connait pas le mode : [Options.RandomStarts] est une donnee que l'appelant pose, comme
// `TeamSize` (LevelUp la tire du nom de variante et de la liste des mots de `regulation.toml`). Sans elle, seules les regles physiques et les
// cibles s'appliquent.

import (
	"strings"

	"github.com/JGtm/halo-infinite-film-decoder/damageeffects"
	"github.com/JGtm/halo-infinite-film-decoder/damagetag"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
	"github.com/JGtm/halo-infinite-film-decoder/types"
	"github.com/JGtm/halo-infinite-film-decoder/weaponcanon"
)

// Les groupes de la table que le code traite par leur nom : leur regle n'est pas qu'un coefficient.
const (
	groupePlombs       = "plombs"
	groupeMarteau      = "marteau"
	groupeDegatContinu = "degat_continu"
	categorieRayon     = "rayon>objet_ou_vehicule"
	categorieCalcineur = "calcineur>objet_ou_vehicule"
	categorieVehicule  = "arme_de_vehicule>objet_ou_vehicule"
	categorieMainObjet = "arme_a_main_directe>objet"
	categorieMainVehic = "arme_a_main_directe>vehicule"
)

// classeDeCible dit ce que l'unite blessee d'un message est pour le compte des touches.
type classeDeCible int

const (
	uniteBipede classeDeCible = iota
	uniteSoi
	uniteVehicule
	uniteObjet
)

// pisteAilleurs dit qu'une piste tient le slot de l'unite `unite` a un AUTRE moment : un corps hors de sa vie publiee, que l'API compte comme
// un bipede.
func (r resolveurDeTouches) pisteAilleurs(unite uint16) bool {
	for _, tr := range r.tracks {
		if tr.Slot == uint32(unite)+decalageDesSlotsDUnite {
			return true
		}
	}
	return false
}

// classerLaCible range l'unite blessee du message `d` a la frame `t` : soi (l'auteur, ou son unite), un bipede, un vehicule, un objet.
func (r resolveurDeTouches) classerLaCible(d grammar.DegatLu, t int, tireur string, res issueDuDestinataire) classeDeCible {
	if d.AResponsable && d.Responsable == d.Victime {
		return uniteSoi
	}
	victime, piste := r.victime(d.Victime, t)
	switch {
	case piste && res == destinataireResolu && victime == tireur && tireur != "":
		return uniteSoi
	case piste, r.pisteAilleurs(d.Victime):
		return uniteBipede
	}
	if _, ok := r.vehiculeDeLUnite(d.Victime, d.GenVictime, t); ok {
		return uniteVehicule
	}
	return uniteObjet
}

// cleDeCompte identifie un message pour ne le compter qu'une fois : l'auteur (son index), l'instant exact, l'effet (zero pour les plombs) et
// l'unite blessee.
type cleDeCompte struct {
	joueur int
	ts     uint64
	effet  uint32
	unite  uint16
}

// compteurDeTouches porte ce que le compte des touches d'un film lit et tient a jour.
type compteurDeTouches struct {
	r      resolveurDeTouches
	in     HitInput
	armes  armesDesTirs
	bilan  bilanDesTirs
	bilanA armesDuBilan
	fin    uint64
	vus    map[cleDeCompte]bool
	// marteau est l'identifiant de l'arme du Marteau : la touche d'un effet du Marteau lui est rangee, quelle que soit la derniere arme tenue.
	marteau uint64
	// parRegle dit que le dernier message examine est passe par une regle qui attend ses repetitions ([compteurDeTouches.premiere] : plombs,
	// explosions, groupes, Marteau) ; repete, qu'il en etait la repetition.
	parRegle, repete bool
	// directes range les coups directs deja vus (auteur, unite blessee, instant) : un coup direct hors regle ecrit deux fois est un doublon.
	directes map[cleDeTouche]int
}

// compterLesTouches ajoute au bilan par arme les touches des messages `msgs` selon les regles de l'en-tete.
func compterLesTouches(msgs []messageEtPoints, r resolveurDeTouches, in HitInput, armes armesDesTirs, bilan bilanDesTirs, bilanA armesDuBilan) {
	c := &compteurDeTouches{r: r, in: in, armes: armes, bilan: bilan, bilanA: bilanA, fin: r.axe.finDuMatchUS(), vus: map[cleDeCompte]bool{}, directes: map[cleDeTouche]int{}}
	if tags := precisionrules.ArmesDuRole(precisionrules.RoleMarteau); len(tags) > 0 {
		c.marteau = weaponcanon.IDCatalogue(tags[0])
	}
	for _, m := range msgs {
		c.unMessage(m.d)
	}
}

// effetDuMessage dit ce que l'effet d'un message est pour le compte : son groupe, s'il est du Marteau, et s'il compte comme une touche d'arme.
func effetDuMessage(tag uint32) (groupe precisionrules.Groupe, enGroupe, marteau, arme bool) {
	if l, ok := damagetag.Lookup(tag); ok && strings.Contains(l.Name, precisionrules.Texte("nom_du_marteau")) {
		return precisionrules.GroupeNomme(groupeMarteau), true, true, true
	}
	groupe, enGroupe = precisionrules.GroupeDeLEffet(tag)
	return groupe, enGroupe, false, damageeffects.EstUneTouche(tag)
}

// unMessage compte le message `d`.
func (c *compteurDeTouches) unMessage(d grammar.DegatLu) {
	if d.Joueur < 0 || !d.ATag || !d.AVictime || d.TS >= c.fin {
		return
	}
	groupe, enGroupe, marteau, arme := effetDuMessage(d.Tag)
	if !arme || enGroupe && groupe.Nom == groupeDegatContinu {
		return
	}
	t := c.r.frameBornee(d.TS)
	tireur, res := c.r.auteurDuMessage(d, t)
	cle, bot := tireur, false
	if res != destinataireResolu {
		k, estBot, ok := c.r.cleDuTireur(int(d.Joueur), d.TS)
		if !ok || !estBot {
			return
		}
		cle, bot, tireur = k, true, ""
	}
	c.parRegle, c.repete = false, false
	valeur, approx, ok := c.valeurDeLaTouche(d, t, tireur, res, groupe, enGroupe, marteau)
	c.compterLeMessage(cle, bot, ok, d, tireur)
	if !ok || valeur == 0 {
		return
	}
	id := c.armeDeLaTouche(d, tireur, marteau)
	c.bilan.fiche(cle, bot, c.r, int(d.Joueur))
	a := c.bilanA.arme(cle, id)
	a.hits += valeur
	if approx {
		a.hitsApprox += valeur
	}
}

// compterLeMessage ajoute le message `d` au rapport des doublons du joueur `cle`. Une seule population des deux cotes, sans coefficient de
// cible ni de mode, et sans les messages que les regles ecartent (objets en zone, vehicules, soi, apres la coupure). La repetition qu'une regle
// attend (plombs, explosions, groupes, Marteau : [compteurDeTouches.premiere]) n'est pas un doublon et n'entre nulle part. Hors regle, la
// premiere ecriture d'une touche (auteur, unite, instant) compte un message et une touche distincte ; la meme touche ecrite de nouveau compte un
// message et aucune touche distincte, sauf la deuxieme ecriture d'une arme qui ecrit ses coups par paires ([precisionrules.PaireAttendue] : le
// Rayon de Sentinelle), qui est une touche distincte. Un bot n'a pas de rapport.
func (c *compteurDeTouches) compterLeMessage(cle string, bot, ok bool, d grammar.DegatLu, tireur string) {
	if bot || !ok || c.parRegle && c.repete {
		return
	}
	s := c.bilan.de(cle)
	s.messagesDuCompte++
	if !c.parRegle {
		k := cleDeTouche{int(d.Joueur), d.Victime, d.TS}
		c.directes[k]++
		if c.directes[k] > 1 && (c.directes[k] != 2 || !c.paireAttendue(d, tireur)) {
			return
		}
	}
	s.touchesDistinctes++
}

// paireAttendue dit que l'arme du message `d` ecrit ses coups directs par paires exactes ([precisionrules.PaireAttendue]).
func (c *compteurDeTouches) paireAttendue(d grammar.DegatLu, tireur string) bool {
	return precisionrules.PaireAttendue(tagDeLArme(c.armeDeLaTouche(d, tireur, false)))
}

// armeDeLaTouche rend l'arme a laquelle la touche est rangee : le Marteau pour son effet, sinon la regle de [armeDeLaTouche].
func (c *compteurDeTouches) armeDeLaTouche(d grammar.DegatLu, tireur string, marteau bool) uint64 {
	if marteau && c.marteau != 0 {
		return c.marteau
	}
	dernier, aTir := c.armes.dernierTir(tireur, int(d.Joueur), d.TS)
	id, _ := armeDeLaTouche(d.Tag, dernier, aTir)
	return id
}

// valeurDeLaTouche rend ce que le message vaut au bilan, si cette valeur est approximative, et si le message compte.
func (c *compteurDeTouches) valeurDeLaTouche(d grammar.DegatLu, t int, tireur string, res issueDuDestinataire, groupe precisionrules.Groupe,
	enGroupe, marteau bool) (valeur float64, approx, compte bool) {
	eff, _ := damageeffects.Lookup(d.Tag)
	zone := eff.Rayon > 0
	plombs := enGroupe && groupe.Nom == groupePlombs
	switch cible := c.r.classerLaCible(d, t, tireur, res); cible {
	case uniteSoi:
		return 0, false, false
	case uniteBipede:
		return c.surUnBipede(d, groupe, enGroupe, plombs, marteau, zone)
	default:
		if zone || plombs || marteau {
			return 0, false, false
		}
		objet, aObjet := c.r.objetTouche(d)
		return coefficientDeLaCible(d, cible, objet, aObjet), true, true
	}
}

// surUnBipede compte un message sur un bipede.
func (c *compteurDeTouches) surUnBipede(d grammar.DegatLu, groupe precisionrules.Groupe, enGroupe, plombs, marteau, zone bool) (valeur float64, approx, compte bool) {
	switch {
	case plombs:
		return c.premiere(cleDeCompte{joueur: int(d.Joueur), ts: d.TS, unite: d.Victime}, 1, false)
	case enGroupe:
		v, ap := groupe.Coefficient(c.in.RandomStarts)
		return c.premiere(cleDeCompte{int(d.Joueur), d.TS, d.Tag, d.Victime}, v, ap)
	case marteau || zone:
		return c.premiere(cleDeCompte{int(d.Joueur), d.TS, d.Tag, d.Victime}, 1, false)
	}
	return 1, false, true
}

// premiere rend la valeur du message la premiere fois que sa cle se presente, et zero ensuite (le doublon ne compte pas).
func (c *compteurDeTouches) premiere(k cleDeCompte, valeur float64, approx bool) (float64, bool, bool) {
	c.parRegle = true
	if c.vus[k] {
		c.repete = true
		return 0, false, false
	}
	c.vus[k] = true
	return valeur, approx, true
}

// coefficientDeLaCible rend le coefficient du coup direct de l'effet `tag` sur un objet ou un vehicule.
func coefficientDeLaCible(d grammar.DegatLu, cible classeDeCible, objet types.ObjectCreation, aObjet bool) float64 {
	tag := d.Tag
	switch {
	case tag == precisionrules.Tag("effet_rayon_a") || tag == precisionrules.Tag("effet_rayon_b"):
		return precisionrules.Cible(categorieRayon)
	case tag == precisionrules.Tag("effet_calcineur"):
		return precisionrules.Cible(categorieCalcineur)
	}
	if l, ok := damagetag.Lookup(tag); ok && l.Class == damagetag.ClassVehicule {
		return precisionrules.Cible(categorieVehicule)
	}
	if cible == uniteVehicule {
		return precisionrules.Cible(categorieMainVehic)
	}
	if aObjet {
		if objet.HasTag {
			if v, ok := precisionrules.CibleSiConnue("objet_tag:" + formaterLEffet(objet.Tag)); ok {
				return v
			}
		}
		if v, ok := precisionrules.CibleSiConnue("objet:" + familleDObjet(objet.Archetype)); ok {
			return v
		}
	}
	return precisionrules.Cible(categorieMainObjet)
}

// objetTouche rend la creation de l'objet que le message `d` touche (la derniere avant lui), et si le film l'a ecrite.
func (r resolveurDeTouches) objetTouche(d grammar.DegatLu) (types.ObjectCreation, bool) {
	return r.objets.derniereCreation(types.LifeKey{Slot: uint32(d.Victime) + decalageDesSlotsDUnite, Gen: uint32(d.GenVictime)}, d.TS)
}
