package replay

import (
	"context"
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// lectureDeGestes est le jeu d entrees des tests des gestes : un coup de mêlée et une amorce publiables, un
// message sans joueur, un avant l origine, un après la dernière frame, un geste inconnu.
func lectureDeGestes() ([]types.GestureRead, axeDeFrames) {
	axe := axeDeFrames{origin: 1_000_000, step: 40_000, frames: 100}
	return []types.GestureRead{
		{TimestampUS: 1_000_000 + 40_000*7 + 12_500, Player: 5, Kind: types.GestureMelee},
		{TimestampUS: 1_000_000 + 40_000*7, Player: 2, Kind: types.GestureThrowStart},
		{TimestampUS: 1_000_000 + 40_000*3, Player: types.GestureNoPlayer, Kind: types.GestureMelee},
		{TimestampUS: 999_999, Player: 1, Kind: types.GestureThrowStart},
		{TimestampUS: 1_000_000 + 40_000*100, Player: 1, Kind: types.GestureMelee},
		{TimestampUS: 1_000_000 + 40_000*99, Player: 31, Kind: types.GestureMelee},
		{TimestampUS: 1_000_000 + 40_000*50, Player: 4, Kind: types.GestureKind(9)},
	}, axe
}

// TestLesGestesSePosentSurLAxeEtSeComptent : un geste dans l axe est publié à sa frame et à sa milliseconde, sous
// l index de joueur du message et son genre ; un message sans index, avant l origine ou après la dernière frame
// est écarté et compté ; les copies du canal entrent dans le lu ; l identité de la couverture tient.
// MUTATIONS : une borne d axe décalée, un message sans joueur publié, la milliseconde prise depuis le début du
// film, les deux genres échangés, une cause écartée non comptée -> ROUGE.
func TestLesGestesSePosentSurLAxeEtSeComptent(t *testing.T) {
	lus, axe := lectureDeGestes()
	in := GestureInput{Reads: lus, Stats: types.GestureStats{Frames: 50, Closed: 40, Stopped: 10,
		Melee: types.GestureCounts{Messages: 4, Copies: 2}, Throw: types.GestureCounts{Messages: 2, Copies: 1}}}
	got, cov := buildGestures(in, axe, sansPiste)
	want := []Gesture{
		{T: 7, Ms: 280, Place: 2, Kind: GestureKindThrowStart},
		{T: 7, Ms: 292, Place: 5, Kind: GestureKindMelee},
		{T: 99, Ms: 3960, Place: 31, Kind: GestureKindMelee},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("gestes %+v, attendu %+v", got, want)
	}
	wantCov := GestureCoverage{Frames: 50, ClosedFrames: 40, StoppedFrames: 10, Read: 9, Copies: 3, WithoutPlayer: 1,
		BeforeOrigin: 1, AfterEnd: 1, Published: 3}
	if cov != wantCov {
		t.Errorf("couverture %+v, attendu %+v", cov, wantCov)
	}
	if cov.Read != cov.Copies+cov.Gated+cov.WithoutPlayer+cov.BeforeOrigin+cov.AfterEnd+cov.Published {
		t.Errorf("l identité de la couverture ne tient pas : %+v", cov)
	}
}

// TestLaPoseDesGestesNeSuitQueLesTrames : sans trame lue le calque et sa couverture sont absents ; avec des trames,
// les gestes se publient quelle que soit la cadence des commandes (pas mesuré à pleine cadence, lent ou non mesuré), et
// `gated`, déprécié, reste à zéro.
// MUTATIONS : la pose sans garde de trames, une porte de cadence rétablie sur les gestes -> ROUGE.
func TestLaPoseDesGestesNeSuitQueLesTrames(t *testing.T) {
	lus, axe := lectureDeGestes()
	pleine := types.ControlHoldStats{StepGaps: types.EcartsDuPasMin, StepUS: 16_650}
	lente := types.ControlHoldStats{StepGaps: types.EcartsDuPasMin, StepUS: 33_364}
	poser := func(in GestureInput, commandes types.ControlHoldStats) *assemblage {
		a := &assemblage{ctx: context.Background(), origin: axe.origin, step: axe.step}
		a.doc.FrameCount = axe.frames
		a.doc.Coverage = &Coverage{}
		a.opt.Gestures = in
		a.opt.ControlHoldStats = commandes
		a.poserLesGestes()
		return a
	}
	if a := poser(GestureInput{Reads: lus}, pleine); a.doc.Gestures != nil || a.doc.Coverage.Gestures != nil {
		t.Error("aucune trame lue : le calque et sa couverture doivent être absents")
	}
	stats := types.GestureStats{Frames: 10}
	for nom, commandes := range map[string]types.ControlHoldStats{"60 Hz": pleine, "30 Hz": lente, "pas non mesuré": {}} {
		a := poser(GestureInput{Reads: lus, Stats: stats}, commandes)
		if len(a.doc.Gestures) != 3 || a.doc.Coverage.Gestures == nil || a.doc.Coverage.Gestures.Gated != 0 ||
			a.doc.Coverage.Gestures.Published != 3 {
			t.Errorf("%s : %d geste(s), couverture %+v, attendu 3 publiés et aucun retenu", nom, len(a.doc.Gestures), a.doc.Coverage.Gestures)
		}
	}
}

// TestLesGestesFontLAllerRetourDesFaits : les comptes du canal et chaque geste (horodatage, index de joueur dont
// l absent, genre) se relisent à l identique ; une liste vide se relit nil.
func TestLesGestesFontLAllerRetourDesFaits(t *testing.T) {
	cas := []struct {
		gs []types.GestureRead
		st types.GestureStats
	}{
		{nil, types.GestureStats{}},
		{nil, types.GestureStats{Frames: 3, Closed: 3}},
		{[]types.GestureRead{
			{TimestampUS: 4_517_903_000, Player: 4, Kind: types.GestureMelee},
			{TimestampUS: 4_517_903_000, Player: 31, Kind: types.GestureThrowStart},
			{TimestampUS: 4_517_999_000, Player: types.GestureNoPlayer, Kind: types.GestureMelee},
			{TimestampUS: 4_518_000_000, Player: 7, Kind: types.GestureMelee, Unit: 0, HasUnit: true},
			{TimestampUS: 4_518_100_000, Player: 7, Kind: types.GestureThrowStart, Unit: 65535, HasUnit: true},
		}, types.GestureStats{Frames: 9000, Closed: 8990, Stopped: 10,
			Melee: types.GestureCounts{Messages: 2, Copies: 1}, Throw: types.GestureCounts{Messages: 1, Copies: 4}}},
	}
	for _, c := range cas {
		w := &gwriter{}
		encodeGestes(w, c.gs, c.st)
		r := &greader{b: w.b}
		gs, st := decodeGestes(r)
		if r.err != nil || r.off != len(r.b) {
			t.Fatalf("relecture invalide : err %v, %d/%d octets", r.err, r.off, len(r.b))
		}
		if !reflect.DeepEqual(gs, c.gs) || st != c.st {
			t.Errorf("relu %+v %+v, attendu %+v %+v", gs, st, c.gs, c.st)
		}
	}
}

// sansPiste est l auteur d un document sans piste : aucun geste n est réaffecté.
func sansPiste(uint16, int) (int, bool) { return 0, false }

// TestLAuteurDUnGesteEstLOccupantDeLaPisteDeSonUnite : l index que le message écrit n est pas toujours le `filmIndex` de
// l auteur ; l unité de l en-tête désigne la piste, et l auteur est son occupant à la frame du geste. Un geste dont l index
// du message diffère est réaffecté et compté ; un geste dont l unité n a pas de piste à cette frame, dont la piste est celle
// d un bot, ou qui n a pas d unité, garde l index du message ; un message sans joueur reste écarté, même avec une piste.
// MUTATIONS : l index du message toujours gardé, la réaffectation d une piste de bot, une piste cherchée hors de ses
// frames, le compte des réaffectés posé sur un geste inchangé -> ROUGE.
func TestLAuteurDUnGesteEstLOccupantDeLaPisteDeSonUnite(t *testing.T) {
	axe := axeDeFrames{origin: 1_000_000, step: 40_000, frames: 100}
	at := func(frame int) uint64 { return 1_000_000 + 40_000*uint64(frame) } //nolint:gosec // frame de test
	tracks := []Track{
		{Slot: 3 + decalageDesSlotsDUnite, XUID: "111", StartFrame: 0, EndFrame: 50},
		{Slot: 4 + decalageDesSlotsDUnite, XUID: "222", StartFrame: 0, EndFrame: 50},
		{Slot: 5 + decalageDesSlotsDUnite, XUID: "", StartFrame: 0, EndFrame: 50}, // un bot
		{Slot: 6 + decalageDesSlotsDUnite, XUID: "111", StartFrame: 60, EndFrame: 90},
	}
	roster := []RosterEntry{{XUID: "111", FilmIndex: 9}, {XUID: "222", FilmIndex: 4}}
	in := GestureInput{Reads: []types.GestureRead{
		{TimestampUS: at(10), Player: 5, Kind: types.GestureMelee, Unit: 3, HasUnit: true},                     // index 5, occupant d index 9
		{TimestampUS: at(11), Player: 4, Kind: types.GestureMelee, Unit: 4, HasUnit: true},                     // d accord
		{TimestampUS: at(12), Player: 2, Kind: types.GestureMelee, Unit: 5, HasUnit: true},                     // piste de bot : index gardé
		{TimestampUS: at(13), Player: 2, Kind: types.GestureThrowStart, Unit: 99, HasUnit: true},               // aucune piste : index gardé
		{TimestampUS: at(14), Player: 2, Kind: types.GestureThrowStart},                                        // pas d unité : index gardé
		{TimestampUS: at(55), Player: 2, Kind: types.GestureMelee, Unit: 3, HasUnit: true},                     // hors des frames de la piste
		{TimestampUS: at(70), Player: 1, Kind: types.GestureMelee, Unit: 6, HasUnit: true},                     // seconde vie du même joueur
		{TimestampUS: at(15), Player: types.GestureNoPlayer, Kind: types.GestureMelee, Unit: 3, HasUnit: true}, // écarté
	}, Stats: types.GestureStats{Frames: 1}}
	got, cov := buildGestures(in, axe, auteurDeLUnite(tracks, roster))
	want := []Gesture{
		{T: 10, Ms: 400, Place: 9, Kind: GestureKindMelee},
		{T: 11, Ms: 440, Place: 4, Kind: GestureKindMelee},
		{T: 12, Ms: 480, Place: 2, Kind: GestureKindMelee},
		{T: 13, Ms: 520, Place: 2, Kind: GestureKindThrowStart},
		{T: 14, Ms: 560, Place: 2, Kind: GestureKindThrowStart},
		{T: 55, Ms: 2200, Place: 2, Kind: GestureKindMelee},
		{T: 70, Ms: 2800, Place: 9, Kind: GestureKindMelee},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("gestes %+v, attendu %+v", got, want)
	}
	if cov.Reassigned != 2 || cov.Published != 7 || cov.WithoutPlayer != 1 {
		t.Errorf("couverture %+v : attendu 2 réaffectés, 7 publiés, 1 sans joueur", cov)
	}
}

// TestAuteurDeLUniteBornesEtExclusions : les bornes de la piste et les entrées du roster qui ne donnent
// jamais d'auteur. Chaque cas tue une mutation de [auteurDeLUnite] :
//   - image de grâce : `t > tr.EndFrame+1` devenu `t > tr.EndFrame` -> ROUGE (geste à EndFrame+1) ;
//   - piste ouverte : `tr.EndFrame != 0 &&` retiré -> ROUGE (une piste sans fin couvre le reste du film) ;
//   - entrée de roster `Bot` : `!e.Bot` retiré -> ROUGE (on n'attribue pas un geste de bot) ;
//   - xuid vide : la piste sans xuid ne donne rien, même quand une entrée du roster porte un xuid vide.
func TestAuteurDeLUniteBornesEtExclusions(t *testing.T) {
	tracks := []Track{
		{Slot: 3 + decalageDesSlotsDUnite, XUID: "111", StartFrame: 10, EndFrame: 50},
		{Slot: 4 + decalageDesSlotsDUnite, XUID: "222", StartFrame: 10, EndFrame: 0}, // piste ouverte
		{Slot: 5 + decalageDesSlotsDUnite, XUID: "333", StartFrame: 10, EndFrame: 50},
		{Slot: 6 + decalageDesSlotsDUnite, XUID: "", StartFrame: 10, EndFrame: 50},
	}
	roster := []RosterEntry{
		{XUID: "111", FilmIndex: 1}, {XUID: "222", FilmIndex: 2},
		{XUID: "333", FilmIndex: 3, Bot: true},
		{XUID: "", FilmIndex: 4},
	}
	auteur := auteurDeLUnite(tracks, roster)
	cas := []struct {
		nom   string
		unite uint16
		t     int
		index int
		ok    bool
	}{
		{"première frame de la piste", 3, 10, 1, true},
		{"avant la piste", 3, 9, 0, false},
		{"dernière frame de la piste", 3, 50, 1, true},
		{"image de grâce", 3, 51, 1, true},
		{"au-delà de l'image de grâce", 3, 52, 0, false},
		{"piste ouverte, longtemps après son début", 4, 90, 2, true},
		{"piste ouverte, avant son début", 4, 9, 0, false},
		{"entrée de roster de bot", 5, 20, 0, false},
		{"piste au xuid vide", 6, 20, 0, false},
		{"unité sans piste", 99, 20, 0, false},
	}
	for _, c := range cas {
		index, ok := auteur(c.unite, c.t)
		if index != c.index || ok != c.ok {
			t.Errorf("%s : unité %d à la frame %d -> (%d, %v), attendu (%d, %v)", c.nom, c.unite, c.t, index, ok, c.index, c.ok)
		}
	}
}
