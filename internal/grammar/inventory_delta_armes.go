package grammar

// inventory_delta_armes.go — L ARME QUE LE FILM ECRIT POUR UN EMPLACEMENT, ET LA CONTENANCE DE SON CHARGEUR.
//
// La porte du canal des munitions (`refuseAmmoIfContaminated`) juge un chargeur au-dela de l enveloppe. Ce depassement n est pas
// une marche qui a derive quand l arme de l emplacement porte vraiment ce chargeur : le Rayon de Sentinelle en porte 250. L arme
// d un emplacement se lit sur ce que le film ECRIT pour lui, jamais sur une proximite de temps ni sur la forme des lectures :
//
//	la creation du corps        remet l etat du slot a zero (un nouveau corps n a pas encore d arme connue) ;
//	la dotation de naissance    le record de creation nomme l arme de chaque emplacement ([types.BirthLoadout]) ;
//	le changement d arme        le composant `weapon-state-type-info` n entre au flux delta que lorsque l arme d un emplacement
//	                            change ([types.HeldWeaponChange]) ;
//	l image-cle admise          l etat complet du bipede nomme l arme de chaque emplacement ([types.KeyframeLoadout.Emplacements]).
//
// L arme d un emplacement a un instant est celle du DERNIER de ces etats a cet instant ou avant. Avant tout etat, elle n est pas
// connue, et un chargeur au-dela de l enveloppe y reste un depassement.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/weaponv3"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// cleDEmplacement designe un emplacement d arme d un slot.
type cleDEmplacement struct {
	slot        uint32
	emplacement int
}

// etatDEmplacement est un etat ecrit d un emplacement : son instant, l arme qu il nomme, et si l arme est connue (faux : la
// creation d un corps, qui remet l emplacement a zero).
type etatDEmplacement struct {
	us     uint64
	arme   uint32
	connue bool
}

// ArmesDesEmplacements dit l arme que le film ecrit pour chaque emplacement d arme d un slot, instant apres instant (cf. l en-tete
// du fichier). Une valeur nil ne connait aucune arme.
type ArmesDesEmplacements struct {
	etats   map[cleDEmplacement][]etatDEmplacement
	remises map[uint32][]uint64
}

// NouvellesArmesDesEmplacements range les etats ecrits du film : les creations de corps, les dotations de naissance, les
// changements d arme et les armes des images-cles admises (un releve de la fenetre de bits, sans emplacements, n en donne
// aucun). A instant egal, l ordre est celui des parametres : la creation, puis la naissance, le changement et l image-cle.
func NouvellesArmesDesEmplacements(creations []BipedCreation, naissances []types.BirthLoadout,
	changements []types.HeldWeaponChange, imagesCles []types.KeyframeLoadout,
) *ArmesDesEmplacements {
	a := &ArmesDesEmplacements{etats: map[cleDEmplacement][]etatDEmplacement{}, remises: map[uint32][]uint64{}}
	for _, c := range creations {
		a.remises[c.Slot] = append(a.remises[c.Slot], c.TimestampUS)
	}
	for _, n := range naissances {
		for _, w := range n.Weapons {
			a.poser(n.Slot, w.Emplacement, n.TimestampUS, w.Family)
		}
	}
	for _, c := range changements {
		a.poser(c.Slot, c.Emplacement, c.TimestampUS, c.Family)
	}
	for _, l := range imagesCles {
		if len(l.Emplacements) != len(l.Families) {
			continue
		}
		for i, e := range l.Emplacements {
			a.poser(l.Slot, e, l.TimestampUS, l.Families[i])
		}
	}
	for k, etats := range a.etats {
		slices.SortStableFunc(etats, func(x, y etatDEmplacement) int { return cmp.Compare(x.us, y.us) })
		a.etats[k] = etats
	}
	for s, r := range a.remises {
		slices.Sort(r)
		a.remises[s] = r
	}
	return a
}

// ArmesEcritesDuFilm lit dans `fc` les etats ecrits des emplacements (creations, dotations de naissance, changements d arme,
// armes des images-cles) : la forme HORS PRODUCTION, pour les enveloppes et les instruments. La cuisson les a deja lus et
// appelle [NouvellesArmesDesEmplacements]. Une lecture en echec n apporte aucun etat : ses emplacements restent inconnus.
func ArmesEcritesDuFilm(fc *FilmContext) *ArmesDesEmplacements {
	creations, _, _ := ScanBipedCreations(fc)                               //nolint:errcheck // echec : aucun etat
	naissances, _, _ := ScanBirthLoadouts(fc, creations)                    //nolint:errcheck // echec : aucun etat
	changements, _, _ := ScanHeldWeaponChanges(fc, nil)                     //nolint:errcheck // echec : aucun etat
	imagesCles, _ := ScanArmesDesImagesCles(fc, weaponv3.FamillesConnues()) //nolint:errcheck // echec : aucun etat
	return NouvellesArmesDesEmplacements(creations, naissances, changements, imagesCles)
}

// poser ajoute un etat ecrit de l emplacement.
func (a *ArmesDesEmplacements) poser(slot uint32, emplacement int, us uint64, arme uint32) {
	k := cleDEmplacement{slot, emplacement}
	a.etats[k] = append(a.etats[k], etatDEmplacement{us: us, arme: arme, connue: true})
}

// A rend l arme (moitie haute de l identifiant) que le film ecrit pour l emplacement `emplacement` du slot a l instant `us`, et
// vrai quand elle est connue : le dernier etat ecrit a cet instant ou avant, pourvu qu aucune creation de corps sur le slot ne
// le suive (une creation au meme instant que l etat le precede). Un emplacement vide rend [NoWeaponVariant].
func (a *ArmesDesEmplacements) A(slot uint32, emplacement int, us uint64) (uint32, bool) {
	if a == nil {
		return 0, false
	}
	etats := a.etats[cleDEmplacement{slot, emplacement}]
	i, _ := slices.BinarySearchFunc(etats, us+1, func(e etatDEmplacement, t uint64) int { return cmp.Compare(e.us, t) })
	if i == 0 {
		return 0, false
	}
	e := etats[i-1]
	remises := a.remises[slot]
	j, _ := slices.BinarySearch(remises, us+1)
	if j > 0 && remises[j-1] > e.us {
		return 0, false
	}
	return e.arme, e.connue
}

// LA CONTENANCE DU CHARGEUR des armes dont le chargeur depasse l enveloppe du canal des munitions delta (120, cf.
// inventory_delta_ammo.go) : la plus haute valeur que le chargeur de l arme peut porter. Une arme sans contenance ici a un
// chargeur qui tient sous l enveloppe.
//
// PROVENANCE. Le chargeur plein lu dans les films, aux images-cles admises (etat complet du bipede, qui nomme l arme de chaque
// emplacement et son chargeur) et dans les trames delta sous l arme que le film ecrit pour l emplacement : Rayon de Sentinelle
// 250 en mode classique (film temoin f447bb2d, HI_1_13_0 ; rechargement par pas de 50), aucune lecture au-dessus sur les 61
// films mesures le 2026-12-08. Le tag `weap` n est pas lu : la brique des fichiers du jeu ne lit pas le bloc de ses chargeurs.
const (
	// tagDuRayonDeSentinelle est le tag `weap` du Rayon de Sentinelle.
	tagDuRayonDeSentinelle uint32 = 0xa0955e9e
	// contenanceDuRayonDeSentinelle est la contenance de son chargeur.
	contenanceDuRayonDeSentinelle uint32 = 250
)

// contenanceDuChargeur rend la contenance du chargeur de l arme de tag `weap` `tag`, et vrai quand elle depasse l enveloppe du
// canal des munitions delta (cf. l en-tete des constantes) ; faux pour toute autre arme.
func contenanceDuChargeur(tag uint32) (uint32, bool) {
	if tag == tagDuRayonDeSentinelle {
		return contenanceDuRayonDeSentinelle, true
	}
	return 0, false
}

// chargeurPorte dit que le chargeur `mag`, lu a l emplacement `emplacement` du record, tient dans la contenance de l arme que le
// film ecrit pour cet emplacement a cet instant.
func (sc *invDeltaScanner) chargeurPorte(rec *types.InventoryDelta, emplacement int, mag uint32) bool {
	arme, connue := sc.armes.A(rec.Slot, emplacement, rec.TimestampUS)
	if !connue {
		return false
	}
	c, ok := contenanceDuChargeur(arme)
	return ok && mag <= c
}
