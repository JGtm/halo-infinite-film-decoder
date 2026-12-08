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
	_ "embed"
	"slices"
	"strconv"
	"strings"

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

//go:embed data/contenances.tsv
var contenancesBrutes string

// contenances : la contenance du chargeur des armes de la table `data/contenances.tsv`, par tag `weap`.
var contenances = lireLesContenances(contenancesBrutes)

// lireLesContenances lit la table embarquee : une ligne par arme (tag `weap` en 8 chiffres hexadecimaux, contenance, note),
// les lignes de commentaire et les lignes vides ignorees. Une ligne mal formee arrete le programme au chargement plutot que de
// servir une table tronquee.
func lireLesContenances(texte string) map[uint32]uint32 {
	out := map[uint32]uint32{}
	for l := range strings.SplitSeq(texte, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		tag, errTag := strconv.ParseUint(f[0], 16, 32)
		n, errN := strconv.ParseUint(f[min(1, len(f)-1)], 10, 32)
		if len(f) != 3 || len(f[0]) != 8 || errTag != nil || errN != nil {
			panic("grammar: data/contenances.tsv illisible : " + l)
		}
		out[uint32(tag)] = uint32(n)
	}
	return out
}

// chargeurPorte dit que le chargeur `mag`, lu a l emplacement `emplacement` du record, tient dans la contenance de l arme que le
// film ecrit pour cet emplacement a cet instant.
func (sc *invDeltaScanner) chargeurPorte(rec *types.InventoryDelta, emplacement int, mag uint32) bool {
	arme, connue := sc.armes.A(rec.Slot, emplacement, rec.TimestampUS)
	if !connue {
		return false
	}
	c, ok := contenances[arme]
	return ok && mag <= c
}
