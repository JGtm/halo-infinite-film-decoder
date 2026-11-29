package replay

import (
	"context"
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/chattername"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

const (
	origineEssaiUS = 1_000_000
	pasEssaiUS     = 100_000
	imagesEssai    = 2000
	pasEssaiMS     = 100
)

func axeEssai() zoneCtx {
	return zoneCtx{origin: origineEssaiUS, step: pasEssaiUS, frames: imagesEssai, intervalMS: pasEssaiMS}
}

// usEssai rend l horodatage moteur d une frame de l axe d essai, plus un decalage en microsecondes.
func usEssai(frame int, decalageUS int) uint64 {
	return uint64(origineEssaiUS + frame*pasEssaiUS + decalageUS)
}

func lectureGroupe(slot uint32, ts uint64, groupe int, nom, etat uint32, eq int) grammar.EtatDeMarqueurLu {
	return grammar.EtatDeMarqueurLu{Slot: slot, Gen: 1, TimestampUS: ts, Group: groupe, Name: nom, State: etat,
		Team: grammar.EquipeDeFiltre(eq), Chained: true}
}

// Les identifiants de chaine de la lecture sont ceux de libfilmshell (OpenSpartan, MIT, `src/navpoint.rs`) : les
// noms du jeu hachent aux memes valeurs.
func TestZoneMarkerIdentifiantsDeLibfilmshell(t *testing.T) {
	for _, c := range []struct {
		nom string
		got uint32
		den uint32
	}{
		{"control_point", zoneMarkerNameControlPoint, 0x29460f42},
		{"has_progress", zoneMarkerNameHasProgress, 0x0b556074},
		{"contested", zoneMarkerStateContested, 0x63e8e53f},
	} {
		if c.got != c.den {
			t.Errorf("%s : %08x, libfilmshell %08x", c.nom, c.got, c.den)
		}
	}
	for i, etat := range []uint32{1009084850, 2514386435, 3778205279} { // les etats lus sur le parc : a, b, c
		if got := zoneMarkerLetterOf(etat); got != i {
			t.Errorf("etat %d : lettre %d, attendue %d", etat, got, i)
		}
	}
	if zoneMarkerLetterOf(chattername.Hash("control_point")) != -1 || zoneMarkerLetterOf(0) != -1 {
		t.Error("un etat qui n est la lettre d aucune de a a z n a pas de lettre")
	}
	if zoneMarkerLetterOf(chattername.Hash("z")) != 25 {
		t.Error("z est la lettre 25")
	}
}

// Le premier groupe donne l equipe qui tient, le groupe de capture celle qui capture et l etat disputee ; les lectures d
// un meme paquet s appliquent ensemble ; un etat inchange n ajoute rien.
func TestZoneMarkerStates(t *testing.T) {
	const slot = 1701
	prog, cont := zoneMarkerNameHasProgress, zoneMarkerStateContested
	reads := []grammar.EtatDeMarqueurLu{
		lectureGroupe(slot, usEssai(10, 0), 0, 7, 8, -1),      // creation : personne ne tient
		lectureGroupe(slot, usEssai(10, 0), 1, prog, 9, 0),    // l equipe 0 capture
		lectureGroupe(slot, usEssai(20, 0), 0, 7, 8, 0),       // l equipe 0 tient
		lectureGroupe(slot, usEssai(20, 0), 2, prog, 9, -1),   // plus de capture, meme paquet
		lectureGroupe(slot, usEssai(30, 0), 1, prog, cont, 1), // l equipe 1 dispute
		lectureGroupe(slot, usEssai(40, 0), 0, 7, 8, 0),       // meme equipe : rien ne change
		lectureGroupe(slot, usEssai(5000, 0), 0, 7, 8, 1),     // hors de l axe : ecarte
	}
	got := zoneMarkerStates(reads, axeEssai())
	zero, un := 0, 1
	want := []ZoneMarkerState{
		{T: 10, Owner: nil, Capturing: &zero},
		{T: 20, Owner: &zero, Capturing: nil},
		{T: 30, Owner: &zero, Capturing: &un, Contested: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("etats %+v, attendus %+v", got, want)
	}
}

// Une lecture avant l origine de l axe se ramene a la premiere frame.
func TestZoneMarkerStatesAvantLOrigine(t *testing.T) {
	got := zoneMarkerStates([]grammar.EtatDeMarqueurLu{lectureGroupe(1, 10, 0, 7, 8, 1)}, axeEssai())
	un := 1
	if len(got) != 1 || got[0].T != 0 || got[0].Owner == nil || *got[0].Owner != un {
		t.Fatalf("etats %+v", got)
	}
}

// Seul un marqueur qui porte un groupe de capture ou la lettre est un marqueur de zone ; les lettres passent en tete.
func TestZoneMarkersOfPubliesLesMarqueursDeZone(t *testing.T) {
	c := axeEssai()
	a, b := chattername.Hash("a"), chattername.Hash("b")
	reads := []grammar.EtatDeMarqueurLu{
		lectureGroupe(10, usEssai(1, 0), 0, 7, 8, 0),
		lectureGroupe(10, usEssai(1, 0), 1, zoneMarkerNameHasProgress, 9, 1), // sans lettre, avec capture
		lectureGroupe(11, usEssai(2, 0), 0, 7, 8, 1),
		lectureGroupe(11, usEssai(2, 0), 3, zoneMarkerNameControlPoint, b, -1), // lettre B
		lectureGroupe(12, usEssai(3, 0), 0, 7, 8, 0),                           // ni lettre ni capture : pas un marqueur de zone
		lectureGroupe(13, usEssai(4, 0), 3, zoneMarkerNameControlPoint, a, -1), // lettre A
	}
	got := zoneMarkersOf(zoneMarkerTracks(reads), c)
	if len(got) != 3 {
		t.Fatalf("%d marqueurs publies, attendus 3 : %+v", len(got), got)
	}
	if got[0].Letter == nil || *got[0].Letter != 0 || got[1].Letter == nil || *got[1].Letter != 1 || got[2].Letter != nil {
		t.Errorf("ordre A, B, sans lettre attendu : %+v", got)
	}
}

// Un slot recycle (autre generation) est un autre marqueur.
func TestZoneMarkerTracksSepareLesGenerations(t *testing.T) {
	r1 := lectureGroupe(5, usEssai(1, 0), 0, 7, 8, 0)
	r2 := lectureGroupe(5, usEssai(2, 0), 0, 7, 8, 1)
	r2.Gen = 2
	if got := zoneMarkerTracks([]grammar.EtatDeMarqueurLu{r1, r2}); len(got) != 2 {
		t.Fatalf("%d marqueurs, attendus 2", len(got))
	}
}

// Les changements transmis au controle sont ceux du premier groupe, sans repetition ni camp absent, en millisecondes
// depuis l origine.
func TestZoneLetterMarkersOfChangements(t *testing.T) {
	c := axeEssai()
	reads := []grammar.EtatDeMarqueurLu{
		lectureGroupe(1, usEssai(0, 0), 3, zoneMarkerNameControlPoint, chattername.Hash("c"), -1),
		lectureGroupe(1, usEssai(0, 0), 0, 7, 8, -1),
		lectureGroupe(1, usEssai(10, 0), 0, 7, 8, 0),
		lectureGroupe(1, usEssai(15, 0), 0, 7, 8, 0),                         // meme camp : pas un changement
		lectureGroupe(1, usEssai(20, 0), 1, zoneMarkerNameHasProgress, 9, 1), // pas le premier groupe
		lectureGroupe(1, usEssai(30, 0), 0, 7, 8, 1),
	}
	got := zoneLetterMarkersOf(zoneMarkerTracks(reads), c)
	want := []ZoneLetterMarker{{Letter: 2, Changes: []ZoneLetterChange{{TimeMS: 1000, Team: 0}, {TimeMS: 3000, Team: 1}}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("marqueurs %+v, attendus %+v", got, want)
	}
}

// documentEssai porte les trois zones d essai (rangs 2, 0, 1) et une couverture de zones.
func documentEssai() *ReplayDocument {
	doc := &ReplayDocument{MatchID: "essai", FrameCount: imagesEssai, FrameIntervalMS: pasEssaiMS,
		ZoneStates: troisZones(), Coverage: &Coverage{Zones: &ZonesCoverage{}}}
	return doc
}

// lecturesDuMarqueur reproduit les changements d une zone d essai sur un marqueur de lettre `rang`, avec un decalage
// d horloge de `decalageUS`.
func lecturesDuMarqueur(slot uint32, rang int, frames, camps []int, decalageUS int) []grammar.EtatDeMarqueurLu {
	out := []grammar.EtatDeMarqueurLu{
		lectureGroupe(slot, usEssai(0, 0), 0, 7, 8, -1),
		lectureGroupe(slot, usEssai(0, 0), 3, zoneMarkerNameControlPoint, chattername.Hash(string(rune('a'+rang))), -1),
	}
	for i, f := range frames {
		out = append(out, lectureGroupe(slot, usEssai(f, decalageUS), 0, 7, 8, camps[i]))
	}
	return out
}

// Trois marqueurs aux lettres justes s accordent avec les trois rangs publies : lus 3, accordes 3, sans rattachement 0,
// et le rang publie n est jamais touche.
func TestAttachZoneMarkersAccord(t *testing.T) {
	var reads []grammar.EtatDeMarqueurLu
	reads = append(reads, lecturesDuMarqueur(1, 2, []int{100, 500, 900}, []int{0, 1, 0}, 30_000)...)
	reads = append(reads, lecturesDuMarqueur(2, 0, []int{200, 600}, []int{1, 0}, -20_000)...)
	reads = append(reads, lecturesDuMarqueur(3, 1, []int{300, 700, 1100, 1300}, []int{0, 1, 0, 1}, 10_000)...)
	doc := documentEssai()
	attachZoneMarkers(context.Background(), doc, ZoneInput{Scanned: true, Markers: reads}, axeEssai())
	cov := doc.Coverage.Zones
	if cov.LettersRead != 3 || cov.LettersAgreed != 3 || cov.LettersUnmatched != 0 || cov.Markers != 3 {
		t.Fatalf("couverture %+v", *cov)
	}
	if len(doc.ZoneMarkers) != 3 || doc.ZoneMarkers[0].Letter == nil || *doc.ZoneMarkers[0].Letter != 0 {
		t.Errorf("marqueurs %+v", doc.ZoneMarkers)
	}
	for i, want := range []int{2, 0, 1} {
		if r := doc.ZoneStates[i].LetterRank; r == nil || *r != want {
			t.Errorf("zone %d : le rang publie a change", i)
		}
	}
}

// Des lettres decalees d un cran sont lues, jamais accordees : le controle voit le desaccord.
func TestAttachZoneMarkersDesaccord(t *testing.T) {
	var reads []grammar.EtatDeMarqueurLu
	reads = append(reads, lecturesDuMarqueur(1, 0, []int{100, 500, 900}, []int{0, 1, 0}, 0)...)
	reads = append(reads, lecturesDuMarqueur(2, 1, []int{200, 600}, []int{1, 0}, 0)...)
	reads = append(reads, lecturesDuMarqueur(3, 2, []int{300, 700, 1100, 1300}, []int{0, 1, 0, 1}, 0)...)
	doc := documentEssai()
	attachZoneMarkers(context.Background(), doc, ZoneInput{Scanned: true, Markers: reads}, axeEssai())
	cov := doc.Coverage.Zones
	if cov.LettersRead != 3 || cov.LettersAgreed != 0 || cov.LettersUnmatched != 0 {
		t.Fatalf("couverture %+v", *cov)
	}
}

// Sans balayage de zones, ou sans couverture, rien n est pose : un film hors zones ne porte aucun compteur.
func TestAttachZoneMarkersSansBalayage(t *testing.T) {
	reads := lecturesDuMarqueur(1, 2, []int{100}, []int{0}, 0)
	doc := documentEssai()
	attachZoneMarkers(context.Background(), doc, ZoneInput{Scanned: false, Markers: reads}, axeEssai())
	if doc.ZoneMarkers != nil || *doc.Coverage.Zones != (ZonesCoverage{}) {
		t.Fatalf("non balaye : %+v %+v", doc.ZoneMarkers, *doc.Coverage.Zones)
	}
	doc = documentEssai()
	doc.Coverage = nil
	attachZoneMarkers(context.Background(), doc, ZoneInput{Scanned: true, Markers: reads}, axeEssai())
	if doc.ZoneMarkers != nil {
		t.Fatal("sans couverture de zones, rien n est publie")
	}
}

// decodeFilmZoneMarkers : hors garde ou sur une marche en echec, rien ; sinon les lectures telles que la marche les rend.
func TestDecodeFilmZoneMarkers(t *testing.T) {
	m := grammar.MarqueursLus{Lectures: []grammar.EtatDeMarqueurLu{lectureGroupe(1, 5, 0, 7, 8, 0)},
		Stats: grammar.StatsDesMarqueurs{Trames: 4, Records: 1}}
	ctx := context.Background()
	if got := decodeFilmZoneMarkers(ctx, "m", m, nil, false); len(got.Lectures) != 0 || got.Stats != (grammar.StatsDesMarqueurs{}) {
		t.Errorf("hors garde : %+v", got)
	}
	if got := decodeFilmZoneMarkers(ctx, "m", m, context.Canceled, true); len(got.Lectures) != 0 {
		t.Errorf("marche en echec : %+v", got)
	}
	if got := decodeFilmZoneMarkers(ctx, "m", m, nil, true); !reflect.DeepEqual(got, m) {
		t.Errorf("garde ouverte : %+v", got)
	}
}

// Les faits portent les marqueurs a l octet : un aller-retour du codec les rend tels quels, denominateurs compris.
func TestZoneMarkersAllerRetourDuCodec(t *testing.T) {
	in := grammar.MarqueursLus{
		Lectures: []grammar.EtatDeMarqueurLu{
			lectureGroupe(1701, usEssai(10, 0), 0, 7, 8, -1),
			lectureGroupe(1702, usEssai(11, 5), 3, zoneMarkerNameControlPoint, chattername.Hash("b"), 1),
		},
		Stats: grammar.StatsDesMarqueurs{Trames: 90, TramesNonLues: 3, Records: 12},
	}
	in.Lectures[1].Chained = false
	var w gwriter
	encodeZoneMarkers(&w, in)
	r := &greader{b: w.b}
	got := decodeZoneMarkers(r)
	if r.err != nil || !reflect.DeepEqual(got, in) {
		t.Fatalf("aller-retour : %+v (err %v), attendu %+v", got, r.err, in)
	}
	w = gwriter{}
	encodeZoneMarkers(&w, grammar.MarqueursLus{})
	if got := decodeZoneMarkers(&greader{b: w.b}); got.Lectures != nil || got.Stats != (grammar.StatsDesMarqueurs{}) {
		t.Errorf("vide : %+v", got)
	}
}

// Une cuisson qui ne demande pas les zones ne garde aucun marqueur ; celle qui les demande les garde tels quels.
func TestZoneMarkersSuiventLaGardeDesZones(t *testing.T) {
	m := grammar.MarqueursLus{Lectures: []grammar.EtatDeMarqueurLu{lectureGroupe(1, 5, 0, 7, 8, 0)},
		Stats: grammar.StatsDesMarqueurs{Trames: 3}}
	in := FilmInputs{ZoneMarkers: m}
	in.restreindreAuxGardes(GardesDeCuisson{Zones: true})
	if !reflect.DeepEqual(in.ZoneMarkers, m) {
		t.Errorf("garde ouverte : %+v", in.ZoneMarkers)
	}
	in.restreindreAuxGardes(GardesDeCuisson{})
	if len(in.ZoneMarkers.Lectures) != 0 || in.ZoneMarkers.Stats != (grammar.StatsDesMarqueurs{}) {
		t.Errorf("garde fermee : %+v", in.ZoneMarkers)
	}
}
