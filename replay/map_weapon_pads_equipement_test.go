package replay

import (
	"encoding/json"
	"strings"
	"testing"
)

// La façade porte les socles d'équipement de la carte et les deux champs qu'un hôte pose sur un socle
// d'arme (la classe de l'équipement qui s'y tient et la lueur de son script de pose) ; absents, ils ne
// s'écrivent pas, donc un document sans eux garde sa forme.
func TestLesSoclesDEquipementDeLaCarteSontPortes(t *testing.T) {
	m := MapWeaponPads{
		Pads: []MapWeaponPadDTO{{EquipClass: "PowerUp", EquipGlow: "0a1b2c3d"}, {}},
		EquipmentPads: []EquipmentPadDTO{{
			Index: 3, ForgeType: "ForgePowerup", X: 1, Y: 2, Z: 3, Class: "PowerUp", Item: "overshield",
			Glow: "0a1b2c3d", Container: "c", Hologram: "h", ModeApplied: true, InFilm: true,
		}},
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"equipmentPads":[`, `"forgeType":"ForgePowerup"`, `"inFilm":true`, `"modeApplied":true`,
		`"equipClass":"PowerUp"`, `"equipGlow":"0a1b2c3d"`} {
		if !strings.Contains(s, want) {
			t.Errorf("%s absent de %s", want, s)
		}
	}
	b, err = json.Marshal(MapWeaponPads{Pads: []MapWeaponPadDTO{{}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "equip") {
		t.Errorf("des champs d'équipement s'écrivent à vide : %s", b)
	}
}
