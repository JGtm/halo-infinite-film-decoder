package replay

// flag_fall_test.go — LA CHUTE DU DRAPEAU LACHE ET LA HAUTEUR DES OBJETS LIBRES.
//
// Un drapeau lache ne publiait que son point de repos : le client le faisait sauter la au lacher.
// La vie libre qui explique le lacher porte pourtant chaque echantillon repliques de l'objet,
// hauteur comprise. Un span `dropped` la publie (`path`, un point par frame, x/y/z) ; chaque point
// d'un objet d'objectif libre (le crane) porte sa hauteur `z`, que la piste lisait deja.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// flagTestFallLife est une vie libre nee a `frame` (100 ms par frame), un echantillon (x, y, z)
// toutes les 5 frames.
func flagTestFallLife(frame int, pts ...[3]float32) flagFreeLife {
	l := flagFreeLife{ID: 0x2a392328, Key: types.LifeKey{Slot: 7}}
	for i, p := range pts {
		at := uint64(frame+i*5) * 100_000
		l.Pts = append(l.Pts, flagFreeSample{TUS: at, X: p[0], Y: p[1], Z: p[2]})
	}
	l.T0US, l.T1US = l.Pts[0].TUS, l.Pts[len(l.Pts)-1].TUS
	return l
}

func flagFallScan() (FlagCarryScan, flagCarryCtx) {
	tracks := []Track{flagTestTrack(10, "1", 0, 99, 95, 95)}
	deaths := []types.Death{{XUID: 1, TimeMS: 4000}}
	scan := FlagCarryScan{
		Scanned: true, Signals: flagTestSignals(),
		Events: []objectives.NamedEvent{
			{TimeMS: 1000, Slot: 12, Stat: objectives.StatFlagSteals},
		},
		Identity: objectives.FlatRoundIdentity(map[int]string{12: "1"}),
		Spawns:   flagTestSpawns(),
	}
	return scan, flagTestCtx(tracks, deaths, 100)
}

// TestLeLacherPublieSaChute : le span `dropped` porte la vie libre qui l'explique, un point par
// frame dans l'ordre, hauteur comprise, et finit au point de repos que le span publie deja.
func TestLeLacherPublieSaChute(t *testing.T) {
	scan, ctx := flagFallScan()
	scan.Free = []flagFreeLife{flagTestFallLife(40,
		[3]float32{95.2, 95.2, 12}, [3]float32{96, 94, 7.5}, [3]float32{97, 93, 3})}
	got, _ := buildFlagCarries(scan, ctx)
	f := flagOfTeam(t, got, 1)
	sp := f.Spans[2]
	if sp.State != FlagStateDropped {
		t.Fatalf("etat %q, attendu `dropped`", sp.State)
	}
	if len(sp.Path) != 3 {
		t.Fatalf("chute de %d points, attendu 3 : %+v", len(sp.Path), sp.Path)
	}
	for i := 1; i < len(sp.Path); i++ {
		if sp.Path[i].T <= sp.Path[i-1].T {
			t.Errorf("chute hors ordre de frames : %+v", sp.Path)
		}
	}
	if first := sp.Path[0]; first.X != 95.2 || first.Z != 12 {
		t.Errorf("premier point %+v, attendu (95.2, ., 12)", first)
	}
	last := sp.Path[2]
	if last.X != sp.X || last.Y != sp.Y || last.Z != 3 {
		t.Errorf("dernier point %+v, attendu le point de repos (%v,%v) a la hauteur 3", last, sp.X, sp.Y)
	}
}

// TestLaChuteEstUneParFrame : deux echantillons de la meme frame se dessineraient au meme endroit
// de l'axe ; le plus recent seul vaut.
func TestLaChuteEstUneParFrame(t *testing.T) {
	scan, ctx := flagFallScan()
	l := flagTestFallLife(40, [3]float32{95.2, 95.2, 12}, [3]float32{97, 93, 3})
	l.Pts = []flagFreeSample{
		{TUS: 4_000_000, X: 95.2, Y: 95.2, Z: 12},
		{TUS: 4_050_000, X: 95.8, Y: 94.6, Z: 9}, // meme frame que le precedent (100 ms par frame)
		{TUS: 4_500_000, X: 97, Y: 93, Z: 3},
	}
	l.T0US, l.T1US = 4_000_000, 4_500_000
	scan.Free = []flagFreeLife{l}
	got, _ := buildFlagCarries(scan, ctx)
	p := flagOfTeam(t, got, 1).Spans[2].Path
	if len(p) != 2 || p[0].Z != 9 || p[1].Z != 3 {
		t.Errorf("chute %+v, attendu 2 points (le plus recent de la frame 40 : z=9 ; puis z=3)", p)
	}
}

// TestLeLacherSansVieLibreNePublieAucuneChute : sans vie libre qui explique le lacher, le champ
// est omis (jamais un tableau vide qui se lirait « chute vide »).
func TestLeLacherSansVieLibreNePublieAucuneChute(t *testing.T) {
	scan, ctx := flagFallScan()
	got, _ := buildFlagCarries(scan, ctx)
	sp := flagOfTeam(t, got, 1).Spans[2]
	if sp.Path != nil {
		t.Errorf("chute %+v sans vie libre, attendu aucune", sp.Path)
	}
	raw, err := json.Marshal(sp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"path"`) {
		t.Errorf("le champ `path` doit etre omis quand il est vide : %s", raw)
	}
}

// TestObjectiveObjectsPublientLaHauteur : chaque point d'une vie libre du crane porte la hauteur
// que la piste repliquee donne, et une vie de deux echantillons dans la meme frame garde le dernier.
func TestObjectiveObjectsPublientLaHauteur(t *testing.T) {
	l := flagFreeLife{ID: ooTestCrane, Key: types.LifeKey{Slot: 3},
		T0US: 10_000_000, T1US: 12_000_000,
		Pts: []flagFreeSample{
			{TUS: 10_000_000, X: 1, Y: 2, Z: 8},
			{TUS: 11_000_000, X: 2, Y: 2, Z: 5},
			{TUS: 11_400_000, X: 3, Y: 2, Z: 1.5}, // meme frame que le precedent : celui-ci seul vaut
			{TUS: 12_000_000, X: 4, Y: 2, Z: 0.25},
		}}
	life, ok := objectiveObjectLifeOf(l, familleCrane, Label{Text: enFr("ball", "ball")}, ooClock())
	if !ok {
		t.Fatal("vie non publiee")
	}
	want := []ObjectiveObjectPoint{{T: 10, X: 1, Y: 2, Z: 8}, {T: 11, X: 3, Y: 2, Z: 1.5}, {T: 12, X: 4, Y: 2, Z: 0.25}}
	if len(life.Pts) != len(want) {
		t.Fatalf("points %+v, attendu %+v", life.Pts, want)
	}
	for i := range want {
		if life.Pts[i] != want[i] {
			t.Errorf("point %d = %+v, attendu %+v", i, life.Pts[i], want[i])
		}
	}
}

// TestLaVieLibreGardeLaHauteurDeCreationEtDePiste : la vie libre lit la hauteur du record de
// creation (position i0) puis celle de chaque point de la piste repliquee.
func TestLaVieLibreGardeLaHauteurDeCreationEtDePiste(t *testing.T) {
	c := gwTestCreation(7, 0, 5_000_000, 0x2a392328, 10, 20)
	c.Z = 6
	tr := types.ProjectileTrack{Slot: 7, Gen: 0, Pts: []types.ProjectileSample{
		{TimestampUS: 5_000_000, X: 10, Y: 20, Z: 6},
		{TimestampUS: 5_500_000, X: 11, Y: 21, Z: 2},
	}}
	l := flagFreeLifeOf(0x2a392328, types.LifeKey{Slot: 7}, c, []types.ProjectileTrack{tr}, 1<<62)
	if len(l.Pts) != 2 || l.Pts[0].Z != 6 || l.Pts[1].Z != 2 {
		t.Errorf("echantillons %+v, attendu les hauteurs 6 puis 2", l.Pts)
	}
}

// TestLaHauteurEstOmiseQuandElleEstNulle : un champ neuf est OPTIONNEL. Un artefact d'un schema
// anterieur, relu puis reecrit, ne doit pas gagner une hauteur zero qu'il n'a jamais portee ; le
// client lit « z absent » comme « hauteur inconnue » et garde son ancien dessin.
func TestLaHauteurEstOmiseQuandElleEstNulle(t *testing.T) {
	sans, err := json.Marshal(ObjectiveObjectPoint{T: 3, X: 1, Y: 2})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sans), `"z"`) {
		t.Errorf("un point sans hauteur ne doit pas ecrire `z` : %s", sans)
	}
	avec, err := json.Marshal(ObjectiveObjectPoint{T: 3, X: 1, Y: 2, Z: 4.5})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(avec), `"z":4.5`) {
		t.Errorf("un point avec hauteur doit l'ecrire : %s", avec)
	}
}
