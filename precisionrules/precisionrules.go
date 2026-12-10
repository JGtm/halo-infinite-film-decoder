// Package precisionrules porte, EMBARQUEES DANS LE BINAIRE, les regles qui ramenent ce que le film ecrit au compte de l'API de
// Halo : quelles armes ne se comptent pas par leurs tirs ecrits, quels projectiles crees valent un tir, et quels effets de degat
// valent une touche, avec quel coefficient.
//
// POURQUOI UNE TABLE. Le film n'ecrit ni le nombre de tirs ni le nombre de touches que l'API compte. Les ecarts se mesurent par
// arme (regression des chiffres de l'API sur ce que le film ecrit) ; chaque valeur retenue est donc une donnee datee, pas une
// constante du code. `data/regles.tsv` porte l'en-tete de provenance de ces mesures. Le paquet ne decide rien : il nomme le role
// d'une arme ou d'un projectile et donne un coefficient ; l'assemblage du document les applique.
//
// UNE ARME PAR MESSAGE. La section `arme_touche` nomme les armes dont chaque message de degat est une touche, sans groupe ni coefficient.
//
// PHYSIQUE OU AJUSTE. Une regle `physique` decrit ce que le jeu fait (un tir par projectile sorti du canon, une touche par message
// de degat). Une valeur `ajuste` vient d'un ajustement de la mesure : un compte qui en depend est approximatif, et le bilan du
// document le dit.
package precisionrules

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed data/regles.tsv
var brut string

// Role est ce qui distingue le compte des tirs d'une arme de celui des armes ordinaires (un tir ecrit, un tir).
type Role string

// Les roles des armes.
const (
	// RoleRayon : aucun tir ecrit ; le chargeur baisse d'une cartouche par coup.
	RoleRayon Role = "rayon"
	// RoleEpee : aucun tir.
	RoleEpee Role = "epee"
	// RoleMarteau : un tir par projectile secondaire cree.
	RoleMarteau Role = "marteau"
	// RoleCremateur : un tir par projectile cree, primaire ou secondaire.
	RoleCremateur Role = "cremateur"
	// RoleDechiqueteur : un tir par projectile cree.
	RoleDechiqueteur Role = "dechiqueteur"
	// RolePlasma : un tir par projectile cree quand le tir en cree, sinon un.
	RolePlasma Role = "plasma"
	// RoleMultiProjectile : tirs ecrits fois les projectiles par tir du canon ([weaponcanon]).
	RoleMultiProjectile Role = "multi"
	// RoleVehicule : arme de vehicule a tir continu qui n ecrit aucun tir ; les tours de 256 que la numerotation perd se lisent sur le
	// compteur de tirs du tableau des scores, a defaut a la cadence de l arme.
	RoleVehicule Role = "vehicule"
	// RoleTourelle : tourelle de vehicule a tir continu qui n ecrit aucun tir et dont la cadence se tire du tag d arme (Warthog, Wasp, Wraith) ; la
	// part exacte se lit sur le compteur de tirs du tableau des scores, les trous qu il ne couvre pas et la queue se comptent a la cadence du tag
	// d arme, sous la garde de concordance du saut de numero.
	RoleTourelle Role = "tourelle"
	// RoleTourelleExacte : tourelle de vehicule a tir continu dont seule la part lue sur le compteur de tirs se compte (Scorpion, Falcon : leur
	// cadence n est pas etablie par la mesure).
	RoleTourelleExacte Role = "tourelle_exacte"
)

// Nature est la place d'un projectile cree dans le tir de son arme.
type Nature string

// Les natures de projectile cree.
const (
	NatureTete       Nature = "tete"
	NaturePrimaire   Nature = "primaire"
	NatureSecondaire Nature = "secondaire"
	// NatureProjectile : le projectile unique d'un tir (Dechiqueteur, Pistolet a plasma).
	NatureProjectile Nature = "projectile"
)

// Projectile dit a quelle arme et a quelle place d'un tir un type de projectile cree appartient.
type Projectile struct {
	Role   Role
	Nature Nature
}

// Provenance dit d'ou vient la table embarquee.
type Provenance struct {
	Date                        string
	Armes, Projectiles, Groupes int
	Effets                      int
}

// Groupe est une famille d'effets de degat dont la touche se compte avec un coefficient : Physique dans tous les modes, Fiesta dans les
// modes a armes aleatoires (cf. [Groupe.Coefficient]).
type Groupe struct {
	Nom              string
	Physique, Fiesta float64
}

// Coefficient rend la valeur de la touche et si elle est approximative : la valeur ajustee de la mesure, seulement quand le mode est a
// armes aleatoires ET qu'elle differe de la physique.
func (g Groupe) Coefficient(armesAleatoires bool) (valeur float64, approx bool) {
	if armesAleatoires && g.Fiesta != g.Physique {
		return g.Fiesta, true
	}
	return g.Physique, false
}

type table struct {
	armes       map[uint32]Role
	projectiles map[uint32]Projectile
	groupes     map[string]Groupe
	effets      map[uint32]string
	paires      map[uint32]bool
	parMessage  map[uint32]bool
	cibles      map[string]float64
	regles      map[string]string
	prov        Provenance
}

var regles = func() table {
	t, err := charger(brut)
	if err != nil {
		panic("precisionrules: data/regles.tsv illisible : " + err.Error())
	}
	return t
}()

// RoleDeLArme rend le role de l'arme de tag `weap` donne (les 32 bits hauts de son identifiant), ou faux quand l'arme se compte
// comme une arme ordinaire.
func RoleDeLArme(tag uint32) (Role, bool) {
	r, ok := regles.armes[tag]
	return r, ok
}

// PaireAttendue dit que l'arme de tag `weap` donne ecrit ses coups directs par paires exactes de messages (meme effet, meme victime, meme
// instant) : les deux messages sont deux touches, la paire n'est pas un doublon. Le rapport des doublons (`shotStats[].duplicates`) ne s'en
// sert plus : il a repris la forme de la v1.9.1, les messages sur les touches. La fonction et la section `paire` restent publiques, comme
// donnee de l'arme.
func PaireAttendue(tag uint32) bool { return regles.paires[tag] }

// ProjectileDe rend ce que le type de projectile cree `tag` est a son arme, ou faux quand il n'est a aucun role.
func ProjectileDe(tag uint32) (Projectile, bool) {
	p, ok := regles.projectiles[tag]
	return p, ok
}

// ProjectilesDe rend, tries, les types de projectile du role `role` ; `nature` vide les prend toutes.
func ProjectilesDe(role Role, nature Nature) []uint32 {
	var out []uint32
	for tag, p := range regles.projectiles {
		if p.Role == role && (nature == "" || p.Nature == nature) {
			out = append(out, tag)
		}
	}
	slices.Sort(out)
	return out
}

// ArmesDuRole rend, tries, les tags `weap` des armes du role `role`.
func ArmesDuRole(role Role) []uint32 {
	var out []uint32
	for tag, r := range regles.armes {
		if r == role {
			out = append(out, tag)
		}
	}
	slices.Sort(out)
	return out
}

// Source rend la provenance de la table embarquee.
func Source() Provenance { return regles.prov }

const colonnes = 7

// charger lit la table. Les lignes de commentaire (`#`) et les lignes vides sont ignorees. Une ligne mal formee est une erreur du
// fichier embarque : elle arrete le programme au chargement plutot que de servir une table tronquee.
func charger(texte string) (table, error) {
	t := table{armes: map[uint32]Role{}, projectiles: map[uint32]Projectile{}, groupes: map[string]Groupe{}, effets: map[uint32]string{},
		paires: map[uint32]bool{}, parMessage: map[uint32]bool{}, cibles: map[string]float64{}, regles: map[string]string{}}
	for n, l := range strings.Split(texte, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.TrimSpace(l) == "" {
			continue
		}
		if strings.HasPrefix(l, "#") {
			for f := range strings.FieldsSeq(l) {
				if v, ok := strings.CutPrefix(f, "date="); ok {
					t.prov.Date = v
				}
			}
			continue
		}
		if err := t.ligne(l); err != nil {
			return table{}, fmt.Errorf("ligne %d : %w", n+1, err)
		}
	}
	return t, nil
}

// ligne lit une ligne de donnees.
func (t *table) ligne(l string) error {
	f := strings.Split(l, "\t")
	if len(f) != colonnes {
		return fmt.Errorf("%d colonne(s) au lieu de %d", len(f), colonnes)
	}
	if f[5] != "physique" && f[5] != "ajuste" {
		return fmt.Errorf("statut %q : physique ou ajuste attendu", f[5])
	}
	switch f[0] {
	case "groupe", "cible", "regle":
		return t.ligneDeTouche(f)
	}
	tag, err := strconv.ParseUint(f[1], 16, 32)
	if err != nil || len(f[1]) != 8 {
		return fmt.Errorf("cle %q : 8 chiffres hexadecimaux attendus", f[1])
	}
	switch f[0] {
	case "arme":
		return t.ligneDArme(f, uint32(tag))
	case "projectile":
		return t.ligneDeProjectile(f, uint32(tag))
	case "effet":
		return t.ligneDEffet(f, uint32(tag))
	case "arme_touche":
		return t.ligneDArmeTouche(f, uint32(tag))
	case "paire":
		return t.ligneDePaire(f, uint32(tag))
	}
	return fmt.Errorf("section %q inconnue", f[0])
}

// ligneDArme lit une ligne `arme` : le role de l'arme de tag `tag`.
func (t *table) ligneDArme(f []string, tag uint32) error {
	role, ok := roleConnu(f[2])
	if !ok {
		return fmt.Errorf("role %q inconnu", f[2])
	}
	if _, deja := t.armes[tag]; deja {
		return fmt.Errorf("arme %s en double", f[1])
	}
	t.armes[tag] = role
	t.prov.Armes++
	return nil
}

// ligneDeProjectile lit une ligne `projectile` : le role et la nature du projectile de tag `tag`.
func (t *table) ligneDeProjectile(f []string, tag uint32) error {
	p, ok := projectileLu(f[2])
	if !ok {
		return fmt.Errorf("projectile %q : role:nature attendu", f[2])
	}
	if _, deja := t.projectiles[tag]; deja {
		return fmt.Errorf("projectile %s en double", f[1])
	}
	t.projectiles[tag] = p
	t.prov.Projectiles++
	return nil
}

// ligneDEffet lit une ligne `effet` : le groupe de l'effet de tag `tag`, declare avant lui.
func (t *table) ligneDEffet(f []string, tag uint32) error {
	if _, ok := t.groupes[f[2]]; !ok {
		return fmt.Errorf("effet %s : groupe %q inconnu (le groupe se declare avant ses effets)", f[1], f[2])
	}
	if _, deja := t.effets[tag]; deja {
		return fmt.Errorf("effet %s en double", f[1])
	}
	t.effets[tag] = f[2]
	t.prov.Effets++
	return nil
}

// ligneDePaire lit une ligne `paire` : l'arme de tag `tag` ecrit deux messages de degat identiques (meme effet, meme victime, meme instant) pour
// une seule touche, ce qui compte pour deux touches ; la valeur est ce nombre de messages, 2.
func (t *table) ligneDePaire(f []string, tag uint32) error {
	if f[2] != "2" {
		return fmt.Errorf("paire %s : valeur %q, 2 attendu", f[1], f[2])
	}
	if t.paires[tag] {
		return fmt.Errorf("paire %s en double", f[1])
	}
	t.paires[tag] = true
	return nil
}

// roleConnu rend le role de ce nom.
func roleConnu(nom string) (Role, bool) {
	switch r := Role(nom); r {
	case RoleRayon, RoleEpee, RoleMarteau, RoleCremateur, RoleDechiqueteur, RolePlasma, RoleMultiProjectile, RoleVehicule, RoleTourelle,
		RoleTourelleExacte:
		return r, true
	}
	return "", false
}

// projectileLu lit un `role:nature`.
func projectileLu(s string) (Projectile, bool) {
	role, nature, ok := strings.Cut(s, ":")
	r, connu := roleConnu(role)
	if !ok || !connu {
		return Projectile{}, false
	}
	switch n := Nature(nature); n {
	case NatureTete, NaturePrimaire, NatureSecondaire, NatureProjectile:
		return Projectile{Role: r, Nature: n}, true
	}
	return Projectile{}, false
}

// ligneDeTouche lit une ligne des sections de touches dont la cle n'est pas un tag : `groupe` (cle = nom, valeur = coefficient physique,
// ajuste = coefficient des modes a armes aleatoires), `cible` (cle = categorie de cible hors joueur, valeur = coefficient) et `regle` (cle =
// nom, valeur = texte ou nombre lu par [Constante], [Texte] et [Tag]).
func (t *table) ligneDeTouche(f []string) error {
	switch f[0] {
	case "groupe":
		phys, err := strconv.ParseFloat(f[2], 64)
		if err != nil {
			return fmt.Errorf("groupe %s : coefficient physique %q", f[1], f[2])
		}
		fiesta, err := strconv.ParseFloat(f[3], 64)
		if err != nil {
			return fmt.Errorf("groupe %s : coefficient ajuste %q", f[1], f[3])
		}
		if (fiesta != phys) != (f[5] == "ajuste") {
			return fmt.Errorf("groupe %s : statut %q incoherent avec les deux coefficients", f[1], f[5])
		}
		if _, deja := t.groupes[f[1]]; deja {
			return fmt.Errorf("groupe %s en double", f[1])
		}
		t.groupes[f[1]] = Groupe{Nom: f[1], Physique: phys, Fiesta: fiesta}
		t.prov.Groupes++
	case "cible":
		v, err := strconv.ParseFloat(f[2], 64)
		if err != nil || f[5] != "ajuste" {
			return fmt.Errorf("cible %s : coefficient %q (statut ajuste attendu)", f[1], f[2])
		}
		t.cibles[f[1]] = v
	case "regle":
		t.regles[f[1]] = f[2]
	}
	return nil
}

// GroupeDeLEffet rend le groupe de l'effet de degat de tag `tag`, ou faux quand il n'est d'aucun groupe (un coup direct ordinaire).
func GroupeDeLEffet(tag uint32) (Groupe, bool) {
	nom, ok := regles.effets[tag]
	if !ok {
		return Groupe{}, false
	}
	return regles.groupes[nom], true
}

// GroupeNomme rend le groupe de ce nom ; il panique s'il manque, la table embarquee en est garante.
func GroupeNomme(nom string) Groupe {
	g, ok := regles.groupes[nom]
	if !ok {
		panic("precisionrules: groupe " + nom + " absent de data/regles.tsv")
	}
	return g
}

// EffetsDuGroupe rend, tries, les effets du groupe `nom`.
func EffetsDuGroupe(nom string) []uint32 {
	var out []uint32
	for tag, g := range regles.effets {
		if g == nom {
			out = append(out, tag)
		}
	}
	slices.Sort(out)
	return out
}

// Cible rend le coefficient de la categorie de cible `cat` (touche sur un objet ou un vehicule) ; il panique si elle manque.
func Cible(cat string) float64 {
	v, ok := regles.cibles[cat]
	if !ok {
		panic("precisionrules: cible " + cat + " absente de data/regles.tsv")
	}
	return v
}

// CibleSiConnue rend le coefficient de la categorie `cat` et si la table la porte (les categories `objet:<famille>` et `objet_tag:<tag>`
// se lisent ainsi : une famille ou un tag sans ligne retombe sur la regle generale).
func CibleSiConnue(cat string) (float64, bool) {
	v, ok := regles.cibles[cat]
	return v, ok
}

// Texte rend la valeur de la regle `cle` ; il panique si elle manque.
func Texte(cle string) string {
	v, ok := regles.regles[cle]
	if !ok {
		panic("precisionrules: regle " + cle + " absente de data/regles.tsv")
	}
	return v
}

// Constante rend la valeur numerique de la regle `cle`.
func Constante(cle string) float64 {
	v, err := strconv.ParseFloat(Texte(cle), 64)
	if err != nil {
		panic("precisionrules: regle " + cle + " non numerique : " + err.Error())
	}
	return v
}

// Tag rend la valeur de la regle `cle` lue comme un tag de huit chiffres hexadecimaux.
func Tag(cle string) uint32 {
	v, err := strconv.ParseUint(Texte(cle), 16, 32)
	if err != nil {
		panic("precisionrules: regle " + cle + " n'est pas un tag : " + err.Error())
	}
	return uint32(v)
}

// ligneDArmeTouche lit une ligne `arme_touche` : l'arme de tag `tag` se compte par la regle par message ([ArmeParMessage]).
func (t *table) ligneDArmeTouche(f []string, tag uint32) error {
	if f[2] != "" {
		return fmt.Errorf("arme_touche %s : valeur %q, vide attendu", f[1], f[2])
	}
	if t.parMessage[tag] {
		return fmt.Errorf("arme_touche %s en double", f[1])
	}
	t.parMessage[tag] = true
	return nil
}

// ArmeParMessage dit que les touches creditees a l'arme de tag `weap` donne (les 32 bits hauts de son identifiant, variantes comprises) se
// comptent par la regle par message : chaque message de degat sur un bipede est une touche, une par (auteur, horodatage, unite) sur un
// vehicule, aucune sur un autre objet, sans coefficient.
func ArmeParMessage(tag uint32) bool { return regles.parMessage[tag] }
