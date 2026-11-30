// Package variantoption — NOM DES OPTIONS DE LA VARIANTE DE PARTIE LUES DANS LE FILM HALO INFINITE.
//
// CE QUE LE FILM PORTE. La variante de partie du film ecrit chaque option par le hachage de son nom (MurmurHash3 x86 32
// bits, graine 0, sur le nom en minuscules), jamais par le nom : le film ne porte aucune chaine d option.
//
// CE QUE LA TABLE PROUVE. `data/noms.tsv` rend, pour un hachage, le nom dont le hachage l egale. Chaque ligne se rejoue : le
// test [TestChaqueNomEstProuveParSonHachage] recalcule le hachage de chaque nom, et un nom dont le hachage differe n entre
// pas dans le fichier. La table vient de libfilmshell (OpenSpartan, licence MIT, `src/game/options_data.rs`) : son credit et
// son texte de licence sont dans le fichier de donnees et dans `NOTICE.md`.
//
// CE QUE LA TABLE NE DIT PAS. Une option dont le hachage n est pas dans la table reste sans nom : elle se publie avec son seul
// hachage et se compte. Un nom n est jamais devine.
//
// AUCUN FICHIER DU JEU N EST REPRODUIT : la table ne porte que des noms d option et leur hachage.
package variantoption

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/JGtm/halo-infinite-film-decoder/chattername"
)

//go:embed data/noms.tsv
var brut string

// Colonnes d une ligne du fichier.
const (
	colHachage = iota
	colNom
	colonnes
)

// noms : hachage de l option -> nom.
var noms = charger(brut)

// charger lit la table : une ligne par option, lignes de commentaire (`#`) et vides ignorees. Une ligne mal formee, un
// hachage en double ou un nom vide est une erreur du fichier embarque : elle arrete le programme au chargement plutot que de
// servir une table tronquee ou ecrasee.
func charger(texte string) map[uint32]string {
	out := map[uint32]string{}
	for _, l := range strings.Split(texte, "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if len(c) != colonnes || c[colNom] == "" {
			panic("variantoption : ligne mal formee : " + l)
		}
		h, err := strconv.ParseUint(c[colHachage], 16, 32)
		if err != nil {
			panic("variantoption : hachage mal forme : " + l)
		}
		if _, deja := out[uint32(h)]; deja {
			panic("variantoption : hachage en double : " + l)
		}
		out[uint32(h)] = c[colNom]
	}
	return out
}

// Hash rend le hachage d un nom d option : le murmur3 x86 32 bits, graine 0, du nom en minuscules. C est la fonction qui
// donne au film le hachage qu il ecrit.
func Hash(nom string) uint32 { return chattername.Hash(strings.ToLower(nom)) }

// Name rend le nom de l option de hachage `hachage`, et `false` quand la table ne le nomme pas. Un refus N EST PAS une
// erreur : l option se publie avec son seul hachage, et le document la compte.
func Name(hachage uint32) (string, bool) {
	n, ok := noms[hachage]
	return n, ok
}

// Len rend le nombre d options nommees.
func Len() int { return len(noms) }

// verifier rend une erreur pour la premiere ligne dont le hachage enregistre n est pas celui de son nom, ou nil.
func verifier() error {
	for h, n := range noms {
		if Hash(n) != h {
			return fmt.Errorf("le hachage de %q est %08x, le fichier porte %08x", n, Hash(n), h)
		}
	}
	return nil
}
