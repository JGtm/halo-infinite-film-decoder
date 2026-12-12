// Package bonename — NOM DES OS DU SPARTAN DE HALO INFINITE.
//
// CE QUE CE PAQUET RESOUT. Un message `damage_aftermath` du film porte l'index de l'os que le dégât touche : le numéro d'un noeud du
// squelette du modèle de rendu du Spartan, jamais son nom. Le document publie le nom (`damage[].bone`, `hits[].bone`), lu ici.
//
// D'OU VIENT LA TABLE. `data/bones.tsv` : les 120 noeuds du modèle (provenance et méthode de récupération des noms dans son en-tête).
// Les indices sont ceux du modèle courant du Spartan ; un index hors de la table n'a pas de nom.
package bonename

import (
	_ "embed"
	"strconv"
	"strings"
)

//go:embed data/bones.tsv
var brut string

// Colonnes d'une ligne du fichier.
const (
	colIndex = iota
	colNom
	colonnes
)

// noms : l'index d'os -> son nom, dans l'ordre des index.
var noms = charger(brut)

// charger lit la table : une ligne par os, les lignes de commentaire (`#`) et les lignes vides sont ignorées. Une ligne mal formée, un nom
// vide ou un index qui ne suit pas le précédent est une erreur du fichier embarqué : elle arrête le programme au chargement plutôt que de
// servir une table décalée.
func charger(texte string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(texte, "\r", ""), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if len(c) != colonnes || c[colNom] == "" {
			panic("bonename: malformed line: " + l)
		}
		i, err := strconv.Atoi(c[colIndex])
		if err != nil || i != len(out) {
			panic("bonename: index out of sequence: " + l)
		}
		out = append(out, c[colNom])
	}
	return out
}

// Name rend le nom de l'os d'index `index`, et faux quand l'index n'est pas dans la table.
func Name(index int) (string, bool) {
	if index < 0 || index >= len(noms) {
		return "", false
	}
	return noms[index], true
}

// Len rend le nombre d'os connus.
func Len() int { return len(noms) }
