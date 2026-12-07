package replay

// document_hits_arme.go — L'ARME D'UNE TOUCHE : L'EFFET D'ABORD, LE DERNIER TIR EN DERNIER.
//
// Le film ne dit pas quelle arme a fait une touche : il écrit l'effet de dégât, que l'arme à l'origine nomme presque
// toujours. L'arme d'une touche se cherche donc dans cet ordre, et la première source qui répond gagne :
//
//  1. LE NOM DE L'EFFET dans la table du décodeur ([damagetag.Lookup]) : le nom d'arme de l'étiquette, rendu en
//     identifiant par le catalogue des armes ([filmshell.Armes]). Une étiquette qui porte plusieurs noms (« Bandit Evo / M392
//     Bandit » : un effet que plusieurs armes partagent) est départagée par l'arme du dernier tir de l'auteur quand elle est l'un
//     des noms, sinon par la famille quand tous les noms en sont une (la tête de famille du catalogue : le M392 Bandit est un
//     Bandit Evo), sinon elle ne dit rien ;
//  2. LE PROPRIÉTAIRE de l'effet ([damageeffects.Effet.Proprietaire]), repris de libfilmshell : l'arme qui l'inflige quand une
//     seule le fait. Même départage, sur l'ensemble des tags de cette arme ; il dit quelque chose quand ces tags désignent une
//     seule famille du catalogue ;
//  3. LE DERNIER TIR de l'auteur dans les deux secondes qui précèdent ([armesDesTirs.dernierTir]) : la règle d'origine.
//
// Les deux premières sources valent mieux que la troisième : un tir continu ou un projectile en vol touche après les deux
// secondes, un dégât sur la durée touche dix fois pour un tir. Mesure (parc de l'hôte, 1 449 505 touches) : l'effet nomme
// l'arme pour 96,7 % des touches, l'effet ou le propriétaire pour 99,0 % ; sur les touches qui portaient une arme de tir, 99,8 %
// s'accordent.
//
// LA COMPARAISON SE FAIT SUR LES 32 BITS HAUTS de l'identifiant d'arme : le tag de l'arme. Les bas ne se retrouvent pas d'une
// source à l'autre (le MA5K vaut `…e7232c0f` au catalogue, `…e7232c0b` dans les films). Quand l'arme que désignent l'effet ou son
// propriétaire est celle du dernier tir, l'identifiant publié est celui du tir, tel que le film l'écrit ; sinon, celui du catalogue.
//
// Aucune source ne répond : la touche n'a pas d'arme, comme avant.

import (
	"slices"
	"strings"
	"sync"

	"github.com/JGtm/halo-infinite-film-decoder/damageeffects"
	"github.com/JGtm/halo-infinite-film-decoder/damagetag"
	"github.com/JGtm/halo-infinite-film-decoder/filmshell"
)

// sourceDeLArme dit d'où vient l'arme d'une touche.
type sourceDeLArme uint8

const (
	// armeAucune : aucune source ne nomme l'arme.
	armeAucune sourceDeLArme = iota
	// armeParEffet : le nom de l'effet, dans la table du décodeur.
	armeParEffet
	// armeParProprietaire : le propriétaire de l'effet, repris de libfilmshell.
	armeParProprietaire
	// armeParDernierTir : le dernier tir de l'auteur dans les deux secondes.
	armeParDernierTir
)

// String rend le nom de la source, pour les messages.
func (s sourceDeLArme) String() string {
	switch s {
	case armeParEffet:
		return "effet"
	case armeParProprietaire:
		return "proprietaire"
	case armeParDernierTir:
		return "dernier tir"
	}
	return sourceAucune
}

// sourceAucune est le nom de la source quand aucune ne nomme l'arme.
const sourceAucune = "aucune"

// separateurDeNoms sépare les noms d'une étiquette d'effet partagé.
const separateurDeNoms = " / "

// armesDuCatalogue est le catalogue des armes retourné dans les deux sens que les touches lisent.
type armesDuCatalogue struct {
	parNom map[string]uint64
	// parTag range les identifiants du catalogue par tag d'arme (32 bits hauts), triés.
	parTag map[uint32][]uint64
}

// catalogueDesArmes construit les tables une fois, du catalogue exporté par [filmshell.Armes].
var catalogueDesArmes = sync.OnceValue(func() armesDuCatalogue {
	c := armesDuCatalogue{parNom: map[string]uint64{}, parTag: map[uint32][]uint64{}}
	for id, nom := range filmshell.Armes() {
		c.parNom[nom] = id
		c.parTag[tagDeLArme(id)] = append(c.parTag[tagDeLArme(id)], id)
	}
	for _, ids := range c.parTag {
		slices.Sort(ids)
	}
	return c
})

// tagDeLArme rend le tag de l'arme : les 32 bits hauts de son identifiant.
func tagDeLArme(id uint64) uint32 { return uint32(id >> 32) }

// armeDeLaTouche rend l'identifiant de l'arme de la touche d'effet `tag` et la source qui la nomme. `dernier` est l'identifiant
// du dernier tir de l'auteur dans les deux secondes, valable quand `aTir`.
func armeDeLaTouche(tag uint32, dernier uint64, aTir bool) (uint64, sourceDeLArme) {
	if ids, tous := armesNommeesParLEffet(tag); len(ids) > 0 {
		if id, ok := choisirLArme(ids, tous, dernier, aTir); ok {
			return id, armeParEffet
		}
	}
	if e, ok := damageeffects.Lookup(tag); ok {
		if ids := idsDesTags(e.ArmesDuProprietaire()); len(ids) > 0 {
			if id, ok := choisirLArme(ids, true, dernier, aTir); ok {
				return id, armeParProprietaire
			}
		}
	}
	if aTir {
		return dernier, armeParDernierTir
	}
	return 0, armeAucune
}

// desaccordDuTir dit que l'arme que l'effet ou son propriétaire désigne n'est pas celle du dernier tir de l'auteur.
func desaccordDuTir(id uint64, src sourceDeLArme, dernier uint64, aTir bool) bool {
	return aTir && (src == armeParEffet || src == armeParProprietaire) && tagDeLArme(id) != tagDeLArme(dernier)
}

// armesNommeesParLEffet rend les identifiants du catalogue des armes que l'étiquette de l'effet nomme, et si tous ses noms sont
// au catalogue. Une étiquette qui n'est pas celle d'une arme publiable ne nomme rien.
func armesNommeesParLEffet(tag uint32) (ids []uint64, tous bool) {
	l, ok := damagetag.Lookup(tag)
	if !ok || l.Class != damagetag.ClassArme || !l.Publishable() || l.Name == "" {
		return nil, false
	}
	cat := catalogueDesArmes()
	tous = true
	for nom := range strings.SplitSeq(l.Name, separateurDeNoms) {
		if id, ok := cat.parNom[nom]; ok {
			ids = append(ids, id)
		} else {
			tous = false
		}
	}
	return ids, tous
}

// idsDesTags rend les identifiants du catalogue des armes dont le tag est l'un de `tags`.
func idsDesTags(tags []uint32) []uint64 {
	var out []uint64
	cat := catalogueDesArmes()
	for _, t := range tags {
		out = append(out, cat.parTag[t]...)
	}
	return out
}

// choisirLArme choisit l'arme parmi les candidates `ids` d'un effet : l'arme du dernier tir quand son tag est celui d'une
// candidate (publiée telle que le film l'écrit) ; sinon la tête de famille quand `tous` les candidats sont connus et n'en
// forment qu'une ; sinon rien.
func choisirLArme(ids []uint64, tous bool, dernier uint64, aTir bool) (uint64, bool) {
	if aTir {
		for _, id := range ids {
			if tagDeLArme(id) == tagDeLArme(dernier) {
				return dernier, true
			}
		}
	}
	if !tous {
		return 0, false
	}
	tetes := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if t, ok := filmshell.IDCanonique(id); ok {
			id = t
		}
		if !slices.Contains(tetes, id) {
			tetes = append(tetes, id)
		}
	}
	if len(tetes) != 1 {
		return 0, false
	}
	return tetes[0], true
}
