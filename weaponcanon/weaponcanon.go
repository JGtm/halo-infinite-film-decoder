// Package weaponcanon dit, pour une arme du jeu, ce que son canon tire : combien de tirs une pression de gâchette
// produit, combien de projectiles sort un tir, à quelle cadence, et combien de canons l'arme a.
//
// Un film nomme l'arme qui tire par un identifiant de 64 bits : le haut est l'identifiant global du tag `weap` de
// l'arme, le bas ne porte que la variante (le MA5K vaut `…e7232c0f` au catalogue du jeu et `…e7232c0b` dans les films).
// La table est donc cherchée sur les 32 bits hauts ([Lookup]).
//
// ORIGINE : `data/canons.tsv`, table de nombres calculée sur une installation de Halo Infinite en lisant le bloc
// `barrels` de chacun des tags `weap` (brique `halo-infinite-files-reader`, paquet `hiweapon`, dont les décalages ont
// été mesurés par llampwall, projet hindsight / infinite-theater-3d). Elle ne contient aucun octet du jeu : un
// identifiant et six nombres par arme. Le décodeur ne touche JAMAIS au disque du jeu ; la table est embarquée.
//
// RÉGÉNÉRATION. À chaque mise à jour de contenu du jeu (une arme neuve, un réglage de cadence changé). Sur une machine
// qui a le jeu installé et cgo :
//
//	HALO_INFINITE_DEPLOY=<dossier deploy du jeu> WEAPONCANON_ECRIRE=1 \
//	  go test -tags gamefiles ./weaponcanon -run '^TestRegenerer$' -count=1
//	HALO_INFINITE_DEPLOY=<dossier deploy du jeu> \
//	  go test -tags gamefiles ./weaponcanon -run '^TestFraicheur$' -count=1
//
// Le second dit si la table embarquée est celle que le jeu installé donne (les lignes de commentaire sont ignorées).
//
// CANON RETENU. Une arme à plusieurs canons (tir principal et tir secondaire) est décrite par son PREMIER canon ; la
// colonne des canons dit combien l'arme en a. Une arme sans canon (le Marteau, l'Épée) a zéro canon et des zéros ailleurs :
// la table la connaît, elle ne tire rien.
package weaponcanon

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed data/canons.tsv
var brut string

// suffixeCatalogue est le bas des identifiants de la table : la variante par défaut du catalogue.
const suffixeCatalogue = 0x42c9679f

// Canon est ce que tire le premier canon d'une arme.
type Canon struct {
	// Canons est le nombre de canons de l'arme ; 0 : l'arme ne tire pas (les autres champs valent alors 0).
	Canons int
	// TirsParPression sont les bornes du nombre de tirs qu'une pression de gâchette produit (une rafale en fait
	// plusieurs ; 0 : le tag n'en pose pas, comme pour une arme automatique).
	TirsParPression [2]int
	// ProjectilesParTir est le nombre de projectiles lancés par un tir.
	ProjectilesParTir int
	// Cadence sont les bornes de la cadence du canon, en tirs par seconde.
	Cadence [2]float32
}

// Provenance dit d'où vient la table embarquée.
type Provenance struct {
	Date  string
	Armes int
}

var (
	canons    map[uint32]Canon
	provenant Provenance
)

func init() {
	var err error
	if canons, provenant.Date, err = charger(brut); err != nil {
		panic("weaponcanon: data/canons.tsv illisible : " + err.Error())
	}
	provenant.Armes = len(canons)
}

// Lookup rend le canon de l'arme que `idArme` désigne (identifiant de 64 bits d'un film ou du catalogue : seuls les 32
// bits hauts, le tag `weap`, comptent), ou faux quand la table ne connaît pas ce tag.
func Lookup(idArme uint64) (Canon, bool) {
	c, ok := canons[uint32(idArme>>32)]
	return c, ok
}

// Source rend la provenance de la table embarquée.
func Source() Provenance { return provenant }

// IDCatalogue rend l'identifiant de la table pour le tag `weap` donné : le tag en haut, la variante du catalogue en bas.
func IDCatalogue(tag uint32) uint64 { return uint64(tag)<<32 | suffixeCatalogue }

const colonnes = 7

// charger lit la table : une ligne par arme (identifiant de 16 chiffres hexadécimaux, canons, tirs par pression
// minimum et maximum, projectiles par tir, cadence minimum et maximum). Les lignes de commentaire (`#`) et les lignes
// vides sont ignorées. Une ligne mal formée est une erreur du fichier embarqué : elle arrête le programme au
// chargement plutôt que de servir une table tronquée.
func charger(texte string) (map[uint32]Canon, string, error) {
	out := map[uint32]Canon{}
	date := ""
	for n, l := range strings.Split(texte, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.TrimSpace(l) == "" {
			continue
		}
		if strings.HasPrefix(l, "#") {
			for f := range strings.FieldsSeq(l) {
				if v, ok := strings.CutPrefix(f, "date="); ok {
					date = v
				}
			}
			continue
		}
		tag, c, err := ligne(l)
		if err != nil {
			return nil, "", fmt.Errorf("ligne %d : %w", n+1, err)
		}
		if _, deja := out[tag]; deja {
			return nil, "", fmt.Errorf("ligne %d : tag %08x en double", n+1, tag)
		}
		out[tag] = c
	}
	return out, date, nil
}

// ligne lit une ligne de données.
func ligne(l string) (uint32, Canon, error) {
	f := strings.Split(l, "\t")
	if len(f) != colonnes {
		return 0, Canon{}, fmt.Errorf("%d colonne(s) au lieu de %d", len(f), colonnes)
	}
	id, err := strconv.ParseUint(f[0], 16, 64)
	if err != nil || id&0xffffffff != suffixeCatalogue {
		return 0, Canon{}, fmt.Errorf("identifiant %q : 16 chiffres hexadécimaux finissant par %08x attendus", f[0], suffixeCatalogue)
	}
	var e [4]int
	for i := range e {
		if e[i], err = strconv.Atoi(f[1+i]); err != nil || e[i] < 0 {
			return 0, Canon{}, fmt.Errorf("colonne %d : %q n'est pas un entier positif", 2+i, f[1+i])
		}
	}
	var r [2]float32
	for i := range r {
		v, err := strconv.ParseFloat(f[5+i], 32)
		if err != nil || v < 0 {
			return 0, Canon{}, fmt.Errorf("colonne %d : %q n'est pas un nombre positif", 6+i, f[5+i])
		}
		r[i] = float32(v)
	}
	return uint32(id >> 32), Canon{Canons: e[0], TirsParPression: [2]int{e[1], e[2]}, ProjectilesParTir: e[3], Cadence: r}, nil
}
