package replay

// document_off_unit_nature.go : LA NATURE D UN OBJET TOUCHE, lue a sa creation dans le film (`offUnitDamage[].objectKind`, `objectTag`,
// `objectName`).
//
// Le record de creation d un objet du monde ecrit le mot de 32 bits de son bloc de proprietes multijoueur : l identifiant du tag de l objet
// (cf. grammar.canalDesObjetsCrees). Une ligne `offUnitDamage` de cible `object` prend les attributs de la DERNIERE creation de sa cle (slot,
// generation) avant l instant du message. Un objet que le film ne cree pas dans les trames (present des la premiere image-cle) n a pas de nature
// publiee : l absence n est pas « objet sans type ».
//
// `objectKind` est la famille de l archetype de la creation : `equipment`, `groundWeapon`, `vehicle` ou `other` (les archetypes d objet sans nom
// connu). `objectTag` est le mot de type, huit chiffres hexadecimaux ; absent quand le bloc n est pas lu. `objectName` n est posee que pour une arme
// au sol dont le tag est celui d une arme de la table des armes du depot.

import (
	"cmp"
	"slices"
	"sync"

	"github.com/JGtm/halo-infinite-film-decoder/filmshell"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les familles d objet publiees dans `objectKind`.
const (
	ObjectKindEquipment    = "equipment"
	ObjectKindGroundWeapon = "groundWeapon"
	ObjectKindVehicle      = "vehicle"
	ObjectKindOther        = "other"
)

// familleDObjet rend la famille publiee de l archetype `ti`.
func familleDObjet(ti uint32) string {
	switch ti {
	case grammar.EquipmentTypeIndex:
		return ObjectKindEquipment
	case grammar.GroundWeaponTypeIndex:
		return ObjectKindGroundWeapon
	case grammar.VehicleTypeIndex:
		return ObjectKindVehicle
	}
	return ObjectKindOther
}

// objetsParCle range les creations d objet par cle (slot, generation), chaque liste dans l ordre des instants.
type objetsParCle map[types.LifeKey][]types.ObjectCreation

// rangerLesObjets range les creations `cs` par cle.
func rangerLesObjets(cs []types.ObjectCreation) objetsParCle {
	if len(cs) == 0 {
		return nil
	}
	m := make(objetsParCle, len(cs))
	for _, c := range cs {
		m[c.Life] = append(m[c.Life], c)
	}
	for _, l := range m {
		slices.SortStableFunc(l, func(a, b types.ObjectCreation) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	}
	return m
}

// derniereCreation rend la derniere creation de la cle `k` a l instant `ts` ou avant, et si elle existe.
func (m objetsParCle) derniereCreation(k types.LifeKey, ts uint64) (types.ObjectCreation, bool) {
	l := m[k]
	i, _ := slices.BinarySearchFunc(l, ts, func(c types.ObjectCreation, ts uint64) int { return cmp.Compare(c.TimestampUS, ts+1) })
	if i == 0 {
		return types.ObjectCreation{}, false
	}
	return l[i-1], true
}

// armesParTag range les noms canoniques de la table des armes du depot par mot de poids fort de l identifiant (le tag de l arme).
var armesParTag = sync.OnceValue(func() map[uint32]string {
	m, _ := construireLesArmesParTag()
	return m
})

// construireLesArmesParTag range, par tag, le nom CANONIQUE (la tete de famille d une variante) de l arme, et rend le nombre de tags que
// plusieurs familles se partagent. Les identifiants se parcourent du plus petit au plus grand et le premier nom d un tag reste : le choix ne
// depend pas de l ordre de la table.
func construireLesArmesParTag() (map[uint32]string, int) {
	var ids []uint64
	noms := map[uint64]string{}
	for id, nom := range filmshell.Armes() {
		ids = append(ids, id)
		noms[id] = nom
	}
	slices.Sort(ids)
	m := map[uint32]string{}
	partages := map[uint32]bool{}
	for _, id := range ids {
		tag := uint32(id >> 32) //nolint:gosec // mot de poids fort d un identifiant d arme
		nom := noms[id]
		if canonique, variante := filmshell.NomCanonique(nom); variante {
			nom = canonique
		}
		if deja, ok := m[tag]; !ok {
			m[tag] = nom
		} else if deja != nom {
			partages[tag] = true
		}
	}
	return m, len(partages)
}

// nomDeLArmeDeTag rend le nom de l arme dont le tag est `tag` dans la table des armes du depot, ou faux.
func nomDeLArmeDeTag(tag uint32) (string, bool) {
	nom, ok := armesParTag()[tag]
	return nom, ok
}

// poserLaNature pose sur la ligne `l` (cible `object`, message a l instant `ts`) la nature de l objet et compte ce qui s en lit dans `cov`.
func poserLaNature(l *OffUnitDamage, d grammar.DegatLu, objets objetsParCle, cov *HitCoverage) {
	k := types.LifeKey{Slot: l.Slot, Gen: l.Gen}
	c, ok := objets.derniereCreation(k, d.TS)
	if !ok {
		cov.OffUnitObjectNoCreation++
		return
	}
	l.ObjectKind = familleDObjet(c.Archetype)
	cov.OffUnitObjectKinded++
	if !c.HasTag {
		return
	}
	l.ObjectTag = formaterLEffet(c.Tag)
	cov.OffUnitObjectTagged++
	if l.ObjectKind == ObjectKindGroundWeapon {
		if nom, ok := nomDeLArmeDeTag(c.Tag); ok {
			l.ObjectName = nom
			cov.OffUnitObjectNamed++
		}
	}
}
