package weaponcanon

// lunette.go — LES DEUX REGLAGES DU JEU QUI DISENT SI UN COUP SORT DE LA LUNETTE. Un coup qui retire quelque chose a son
// joueur le sort de la lunette quand l arme qu il tient porte le bit 5 du mot `+0x8a8` de la racine de son tag `weap`,
// sauf si le degat porte le bit 15 du mot `+0x4c` de son tag `jpt!`. Le film n ecrit pas cette sortie. Table relevee par
// llampwall (voir NOTICE.md), controlee sur les fichiers du jeu par `lunette_gamefiles_test.go` ; les versions d une
// meme arme different, la cle est donc le tag et jamais le nom.

import (
	"maps"
	"slices"
)

// DegatQuiLaisseLaLunette est le degat continu du Disrupteur, seul degat installe qui laisse la lunette levee.
const DegatQuiLaisseLaLunette uint32 = 0x7e6a7461

var armesQuUnCoupSort = map[uint32]bool{
	0x00008593: true, 0x00008594: true, 0x00008597: true, 0x0000d3c6: true, 0x00016415: true,
	0x0a1992bc: true, 0x0d20c469: true, 0x1a22fee6: true, 0x26a3092e: true, 0x2b1824d5: true,
	0x2cf2bfd1: true, 0x3e070217: true, 0x611bbae4: true, 0x6acdc44d: true, 0x6ea1b051: true,
	0x74c317fd: true, 0x7ef26779: true, 0x9387a8b9: true, 0x9ee5ff15: true, 0xacd151c1: true,
	0xadb78225: true, 0xdaf193c7: true, 0xe4fcc0a4: true, 0xf245fa85: true, 0xf2746488: true,
	0xfd98554c: true,
}

// UnCoupSortDeLaLunette dit si un coup sort de la lunette le porteur de l arme de tag `weap`.
func UnCoupSortDeLaLunette(weap uint32) bool { return armesQuUnCoupSort[weap] }

// ArmesQuUnCoupSortDeLaLunette rend les tags `weap` concernes, tries.
func ArmesQuUnCoupSortDeLaLunette() []uint32 { return slices.Sorted(maps.Keys(armesQuUnCoupSort)) }
