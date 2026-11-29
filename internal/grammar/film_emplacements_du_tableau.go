package grammar

// film_emplacements_du_tableau.go — LES DEFINITIONS D EMPLACEMENTS DU TABLEAU DES SCORES, LUES DANS LA VARIANTE.
//
// # CE QUE LE FILM ECRIT
//
// La variante de partie de `chunk_00` declare, pour chaque emplacement du tableau des scores (le statborg), une
// definition : le nom de la statistique, son identifiant (le murmur3 du nom en minuscules), le genre de l entree, la facon dont les
// manches s agregent, le sens du classement, l affichage et la precision de la valeur stockee. La liste est la
// sous-structure 21 de la structure 3 de la variante ; chaque element est une structure dont le chemin est
// `3.21.0.i`, et ses champs sont lus aux id de [idsDeChampDEmplacement].
//
// Les chemins et les id sont ceux de libfilmshell (OpenSpartan, MIT : `src/variant_stats.rs`, `StatDefinition`). La liste lue
// ici egale celle du temoin sur les 47 films des builds `HI_1_12_0` et `HI_1_13_0` du parc. Le temoin ne la trouve pas sur les
// films des builds `HI_1_8_0` a `HI_1_11_0` ; la lecture par chemins la lit sur ces dix films, et elle s y verifie d elle-meme
// (l identifiant de chaque definition est le murmur3 du nom en minuscules). Cf. `film_emplacements_du_tableau_test.go`.
//
// # CE QUE CETTE LISTE NE DIT PAS
//
// Les films sans section d identification (formats anciens) ne portent pas la variante : leur liste est absente, jamais
// devinee par version. La liste dit ce que la variante du film declare, emplacement par emplacement ; elle n etablit pas, a
// elle seule, quel composant du statborg porte un compteur de zone : le rang d une definition n est pas, sans autre preuve,
// l index de composant de `namedStatSlots` (la definition 21 est `Spawns` sur tous les films mesures, alors que le composant
// 21 cote A est `zone_secures` en zones).

import (
	"unicode/utf8"

	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// Les champs d une definition d emplacement, dans l ordre de [idsDeChampDEmplacement].
const (
	champEmplacementID = iota
	champEmplacementBase
	champEmplacementAgregation
	champEmplacementTri
	champEmplacementAffichage
	champEmplacementNom
	champEmplacementPrecision
	champsDEmplacement
)

// idsDeChampDEmplacement : l id Bond de chaque champ d une definition, dans l ordre des constantes ci-dessus
// (identifiant 0, genre 1, agregation 3, tri 12, affichage 13, nom 15, precision 17).
var idsDeChampDEmplacement = [champsDEmplacement]int{0, 1, 3, 12, 13, 15, 17}

// feuilleDEmplacement range la valeur d un champ de la derniere definition ouverte. Une valeur hors d une definition
// ouverte, ou d un champ que la lecture ne suit pas, est ignoree.
func (a *lectureDesInfos) feuilleDEmplacement(rel []int, e int64, octets []byte) {
	n := len(a.emplacements)
	if n == 0 {
		return
	}
	d := &a.emplacements[n-1]
	champ := func(i int) bool { return cheminEgal(rel, a.m.emplacementChamps[i]) }
	switch {
	case champ(champEmplacementID):
		d.ID = uint32(e) //nolint:gosec // l identifiant est un mot de 32 bits
	case champ(champEmplacementBase):
		d.Base = e
	case champ(champEmplacementAgregation):
		d.Agregation = e
	case champ(champEmplacementTri):
		d.Tri = e
	case champ(champEmplacementAffichage):
		d.Affichage = e
	case champ(champEmplacementNom):
		if utf8.Valid(octets) {
			d.Nom = string(octets)
		}
	case champ(champEmplacementPrecision):
		d.Precision = e
	}
}

// ouvrirUnEmplacement ouvre la definition d un element de la liste : ses champs absents valent zero.
func (a *lectureDesInfos) ouvrirUnEmplacement(rel []int) {
	if cheminEgal(rel, a.m.emplacement) {
		a.emplacements = append(a.emplacements, profile.DefinitionDEmplacement{})
	}
}
