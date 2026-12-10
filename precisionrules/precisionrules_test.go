package precisionrules

import (
	"strings"
	"testing"
)

// TestLaTableEmbarquee : la table se charge, porte sa date et ses lignes, et donne leur role aux armes et aux projectiles
// que le compte des tirs traite a part.
func TestLaTableEmbarquee(t *testing.T) {
	p := Source()
	if p.Date == "" || p.Armes < 8 || p.Projectiles < 15 {
		t.Fatalf("provenance %+v : une date, 8 armes et 15 projectiles au moins attendus", p)
	}
	armes := map[uint32]Role{
		0xa0955e9e: RoleRayon, 0x4ff3937e: RoleEpee, 0x841ac5e5: RoleMarteau, 0x230447b1: RoleCremateur,
		0x80977ba5: RoleDechiqueteur, 0xc3542946: RolePlasma, 0x2ac9c2ff: RoleMultiProjectile,
	}
	for tag, role := range armes {
		if got, ok := RoleDeLArme(tag); !ok || got != role {
			t.Errorf("arme %08x : %q (connue %v), attendu %q", tag, got, ok, role)
		}
	}
	if _, ok := RoleDeLArme(0x48c19d2d); ok {
		t.Error("le MA40 n'a aucun role a part : ses tirs sont ceux du film")
	}
	projectiles := map[uint32]Projectile{
		0x7d4f5d49: {RoleMarteau, NatureSecondaire}, 0x8f27d0e1: {RoleMarteau, NatureTete},
		0x218acc87: {RoleCremateur, NaturePrimaire}, 0x95c04ef6: {RoleCremateur, NatureSecondaire},
		0x3ca42f5d: {RoleDechiqueteur, NatureProjectile}, 0x8940e23c: {RolePlasma, NatureProjectile},
	}
	for tag, want := range projectiles {
		if got, ok := ProjectileDe(tag); !ok || got != want {
			t.Errorf("projectile %08x : %+v (connu %v), attendu %+v", tag, got, ok, want)
		}
	}
	if _, ok := ProjectileDe(0x572976be); ok {
		t.Error("un projectile de balle n'est a aucun role")
	}
}

func TestLesProjectilesDUnRole(t *testing.T) {
	if got := len(ProjectilesDe(RoleMarteau, NatureSecondaire)); got != 4 {
		t.Errorf("secondaires du Marteau : %d, attendu 4", got)
	}
	if got := len(ProjectilesDe(RoleCremateur, "")); got != 3 {
		t.Errorf("projectiles du Cremateur : %d, attendu 3 (deux primaires, un secondaire)", got)
	}
}

func TestLesArmesDUnRole(t *testing.T) {
	if got := ArmesDuRole(RoleEpee); len(got) != 2 || got[0] != 0x0c55765f || got[1] != 0x4ff3937e {
		t.Errorf("armes de l'Epee : %08x, attendu les deux tags tries", got)
	}
	if got := ArmesDuRole(RoleRayon); len(got) != 1 || got[0] != 0xa0955e9e {
		t.Errorf("armes du Rayon : %08x", got)
	}
}

func TestChargerRefuseUneLigneMalFormee(t *testing.T) {
	const bonne = "arme\ta0955e9e\trayon\t\t\tphysique\tnote"
	if _, err := charger("# date=2026-12-06\n" + bonne + "\n"); err != nil {
		t.Fatalf("ligne bien formee refusee : %v", err)
	}
	for nom, l := range map[string]string{
		"colonne manquante": "arme\ta0955e9e\trayon\t\tphysique\tnote",
		"section inconnue":  "chose\ta0955e9e\trayon\t\t\tphysique\tnote",
		"tag invalide":      "arme\tzzzz\trayon\t\t\tphysique\tnote",
		"role inconnu":      "arme\ta0955e9e\tvolant\t\t\tphysique\tnote",
		"nature manquante":  "projectile\t7d4f5d49\tmarteau\t\t\tphysique\tnote",
		"statut inconnu":    "arme\ta0955e9e\trayon\t\t\tdevine\tnote",
		"doublon":           bonne + "\n" + bonne,
	} {
		if _, err := charger(l + "\n"); err == nil {
			t.Errorf("%s : ligne acceptee (%s)", nom, strings.ReplaceAll(l, "\t", " "))
		}
	}
}

// TestLesGroupesDeTouches : les groupes, leurs effets et leurs coefficients se lisent ; l'ajuste ne vaut que dans les modes a armes
// aleatoires, et seulement quand il differe de la physique.
func TestLesGroupesDeTouches(t *testing.T) {
	g, ok := GroupeDeLEffet(0x17d6bd23)
	if !ok || g.Nom != "rayon_fiesta" {
		t.Fatalf("effet du Rayon : %+v (connu %v)", g, ok)
	}
	if v, approx := g.Coefficient(true); v != 1.08 || !approx {
		t.Errorf("Rayon en Fiesta : %v (approximatif %v), attendu 1.08 et vrai", v, approx)
	}
	if v, approx := g.Coefficient(false); v != 1 || approx {
		t.Errorf("Rayon hors Fiesta : %v (approximatif %v), attendu 1 et faux", v, approx)
	}
	if v, approx := GroupeNomme("needler_explosion").Coefficient(true); v != 0 || approx {
		t.Errorf("explosion du Needler : %v (approximatif %v), attendu 0 et faux : elle ne compte aucune touche", v, approx)
	}
	if v, approx := GroupeNomme("needler_aiguilles").Coefficient(true); v != 1 || approx {
		t.Errorf("aiguilles du Needler en Fiesta : %v (approximatif %v), attendu 1 et faux : une touche par aiguille", v, approx)
	}
	if _, ok := GroupeDeLEffet(0x0000563f); ok {
		t.Error("un effet d'arme de vehicule n'est d'aucun groupe")
	}
	if got := EffetsDuGroupe("plombs"); len(got) != 3 {
		t.Errorf("plombs : %08x, attendu 3 effets", got)
	}
	if Cible("arme_a_main_directe>vehicule") != 0.9 || Constante("cremateur_secondaire_fiesta") != 0.55 || Tag("cremateur_primaire_fiesta") != 0x218acc87 ||
		Texte("nom_du_marteau") != "Gravity Hammer" {
		t.Error("cibles et regles nommees mal lues")
	}
}

func TestChargerRefuseUnGroupeIncoherent(t *testing.T) {
	for nom, ligne := range map[string]string{
		"statut physique alors que les coefficients different": "groupe\tg\t1\t2\t\tphysique\tn\n",
		"effet d'un groupe non declare":                        "effet\t0000d580\tabsent\t\t\tphysique\tn\n",
		"coefficient illisible":                                "groupe\tg\tx\t2\t\tajuste\tn\n",
	} {
		if _, err := charger(ligne); err == nil {
			t.Errorf("%s : aucune erreur", nom)
		}
	}
}

// TestLesRolesDesTourelles : les tourelles du Warthog, du Wasp et du Wraith sont estimables (role `tourelle`) ; celles du Scorpion et du
// Falcon n'ont que la part lue (role `tourelle_exacte`) ; le Ghost, la Banshee et le Chopper restent au role `vehicule`.
func TestLesRolesDesTourelles(t *testing.T) {
	for tag, role := range map[uint32]Role{
		0x0c6fd911: RoleTourelle, 0xd3c407ed: RoleTourelle, 0x001b33e8: RoleTourelle,
		0x00015cd3: RoleTourelleExacte, 0xe2066f44: RoleTourelleExacte,
		0x00015435: RoleVehicule, 0x0000aa68: RoleVehicule, 0xb40e9618: RoleVehicule,
	} {
		if got, ok := RoleDeLArme(tag); !ok || got != role {
			t.Errorf("arme %08x : %q (connue %v), attendu %q", tag, got, ok, role)
		}
	}
}

// TestLesArmesParMessage : le Disrupteur, le Fusil electrique (variante classee comprise) et le Ravageur se comptent par la regle par message ;
// les autres armes non.
func TestLesArmesParMessage(t *testing.T) {
	for tag, want := range map[uint32]bool{0x84bd29ed: true, 0x9387a8b9: true, 0x1a22fee6: true, 0xc30d87c7: true, 0x48c19d2d: false, 0x2ac9c2ff: false} {
		if got := ArmeParMessage(tag); got != want {
			t.Errorf("arme %08x : %v, attendu %v", tag, got, want)
		}
	}
	if _, ok := GroupeDeLEffet(0x7ff0849c); ok {
		t.Error("les effets du Fusil electrique n'ont plus de groupe : la regle suit l'arme creditee")
	}
	if _, ok := GroupeDeLEffet(0x7e6a7461); !ok {
		t.Error("le degat continu garde son groupe")
	}
	if _, err := charger("arme_touche\t84bd29ed\tx\t\t\tphysique\tn\n"); err == nil {
		t.Error("une valeur sur une ligne arme_touche est refusee")
	}
}
