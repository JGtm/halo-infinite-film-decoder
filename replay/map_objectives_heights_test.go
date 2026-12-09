package replay

// Hauteur et type d'une zone d'objectif (reprise 13) : le mur d'une colline s'étend sur la hauteur de sa
// forme, et le client choisit son mur par le type de l'objet de la zone.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// TestBuildMapObjectives_ZoneHeights : une zone servie porte l'extension verticale de sa forme (UpZ et
// DownZ), et les deux clés s'écrivent même à zéro.
func TestBuildMapObjectives_ZoneHeights(t *testing.T) {
	mo := BuildMapObjectives(entreeObjectifs(), []ObjectiveRoleSpec{{Role: mapvar.RoleStrongholdZone}})
	if mo == nil || len(mo.Zones) != 1 {
		t.Fatalf("une zone attendue, obtenu %+v", mo)
	}
	if z := mo.Zones[0]; z.UpZ != 2 || z.DownZ != 1 {
		t.Errorf("hauteurs = haut %v bas %v, attendu 2 et 1", z.UpZ, z.DownZ)
	}
	raw, err := json.Marshal(ObjectiveZoneDTO{})
	if err != nil {
		t.Fatal(err)
	}
	if s := string(raw); !strings.Contains(s, `"upZ":0`) || !strings.Contains(s, `"downZ":0`) {
		t.Errorf("une hauteur nulle doit quand même se servir : %s", s)
	}
}

// TestBuildMapObjectives_ZoneTypeID : une zone servie porte l'identifiant de type mvar de son objet (le
// mur est celui de l'objet), et la clé s'écrit même à zéro.
func TestBuildMapObjectives_ZoneTypeID(t *testing.T) {
	e := entreeObjectifs()
	for i := range e.Objectives {
		if e.Objectives[i].Role == mapvar.RoleStrongholdZone {
			e.Objectives[i].TypeID = 1818458590 // zone de capture de Bastions
		}
	}
	mo := BuildMapObjectives(e, []ObjectiveRoleSpec{{Role: mapvar.RoleStrongholdZone}})
	if mo == nil || len(mo.Zones) != 1 {
		t.Fatalf("une zone attendue, obtenu %+v", mo)
	}
	if got := mo.Zones[0].TypeID; got != 1818458590 {
		t.Errorf("typeId = %d, attendu 1818458590", got)
	}
	raw, err := json.Marshal(ObjectiveZoneDTO{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"typeId":0`) {
		t.Errorf("un identifiant de type nul doit quand même se servir : %s", raw)
	}
}
