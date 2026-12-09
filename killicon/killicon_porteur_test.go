package killicon

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/damagetag"
)

// killicon_porteur_test.go : ce que le garde des chassis multiples et la table de couverture de
// killicon_test.go laissent de côté pour les règles PORTEUR, à part parce que killicon_test.go est
// à sa taille gelée (internal/depottest). Repris de la copie du décodeur d'Installation 08
// (contributeur llampwall), adapté à notre table.
//
// LE GARDE (TestUnEffetPartageParPlusieursChassisNObtientAucuneIcone). Une ligne qui déclare UN
// seul porteur (`vehi` sans `+N`) et qu'une règle PORTEUR nomme est tranchée par son porteur,
// comme le veut la doctrine PORTEUR (PORTEUR passe avant BANQUE). Le cas : le lance-grenades du
// Falcon (`vehi 1a043c29`), dont les trois lignes citent aussi la banque `tur_un_gausscannon` :
// les sons de passage de son projectile `daf31772` sont ceux de la mitrailleuse lourde, pas d'un
// second véhicule.
//
// LA COUVERTURE (TestCouvertureParClasse). VEHICULE 50 -> 53 avec icône : la règle
// `PORTEUR 1a043c29` nomme ses trois tags `246b03de`, `674a7d69` et `a859230a`. ARME 115/106 ->
// 117/108 : les deux tags de dégât du Scrap Cannon `4785ef5e` et `8cf1b446` (proj 107f91c3, tiré
// par six weap tous nommés Scrap Cannon) prennent le nom, et la règle `NOM Scrap Cannon` sert
// killfeed-14, la vignette que le bloc UI display info de ces armes nomme (`gatling_mortar`).
// MELEE 14/14 -> 16/16 : les dégâts de mêlée d'abordage et d'éjection du Spartan (`00002805`,
// `00002b4f`, bipd 058c3b04 +0x920 / +0x958), dont le damage type name est `melee` (efd2250b),
// comme la mêlée de l'arsenal.

// tranchePar1Porteur dit si le détail d'une étiquette déclare un seul porteur qu'une règle PORTEUR
// nomme.
func tranchePar1Porteur(detail string) bool {
	p, ok := uniquePorteur(detail)
	if !ok {
		return false
	}
	for _, r := range Rules() {
		if r.Genre == GenrePorteur && r.Key == p {
			return true
		}
	}
	return false
}

// TestReprisesDeLaCopieInstallation08 fige ce que la reprise du fil des morts change en sortie :
// la clé d'arme de la grenade à pointes, la vignette du Scrap Cannon, celle du lance-grenades du
// Falcon et la classe « mêlée » de l'abordage et de l'éjection.
func TestReprisesDeLaCopieInstallation08(t *testing.T) {
	icones := []struct {
		tag    uint32
		sprite string
		cle    string
	}{
		{0x119861b4, "killfeed-49", "hinf_spike_grenade"},
		{0xee2d686d, "killfeed-49", "hinf_spike_grenade"},
		{0x4785ef5e, "killfeed-14", ""},
		{0x8cf1b446, "killfeed-14", ""},
		{0x246b03de, "killfeed-87", "hinf_falcon_gl"},
		{0x674a7d69, "killfeed-87", "hinf_falcon_gl"},
		{0xa859230a, "killfeed-87", "hinf_falcon_gl"},
	}
	for _, c := range icones {
		ic, ok := Lookup(c.tag)
		if !ok {
			t.Errorf("tag %08x : aucune icône", c.tag)
			continue
		}
		if ic.Sprite != c.sprite || ic.WeaponKey != c.cle {
			t.Errorf("tag %08x : %q / %q, attendu %q / %q", c.tag, ic.Sprite, ic.WeaponKey, c.sprite, c.cle)
		}
	}
	for _, tag := range []uint32{0x00002805, 0x00002b4f} {
		l, ok := damagetag.Lookup(tag)
		if !ok || l.Class != damagetag.ClassMelee || !l.Publishable() {
			t.Errorf("tag %08x : classe %v, attendu une mêlée publiable", tag, l.Class)
		}
	}
	for _, tag := range []uint32{0x4785ef5e, 0x8cf1b446} {
		l, ok := damagetag.Lookup(tag)
		if !ok || l.Class != damagetag.ClassArme || l.Name != "Scrap Cannon" {
			t.Errorf("tag %08x : %v %q, attendu l'arme Scrap Cannon", tag, l.Class, l.Name)
		}
	}
}
