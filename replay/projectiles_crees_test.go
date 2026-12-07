package replay

import (
	"encoding/json"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// assemblageDeCreations prepare l assemblage d une passe de creations : les creations donnees, deux joueurs aux slots 561 et 600 (le second est un
// bot) de la frame 0 a la 40, et un axe de 40 frames.
func assemblageDeCreations(cs []types.ProjectileCreation) *assemblage {
	a := &assemblage{origin: origineDuCollage, step: pasDuCollage}
	a.opt.ProjectileCreations = ProjectileCreationInput{Reads: cs, Stats: types.ProjectileCreationStats{Scanned: true, Read: len(cs),
		Desynced: 2, UnreadFrames: 1, WideLocations: 3}}
	a.doc.FrameCount = 40
	a.doc.Tracks = []Track{{Slot: 561, StartFrame: 0, EndFrame: 40, XUID: "1"}, {Slot: 600, StartFrame: 0, EndFrame: 40}}
	return a
}

func uniteDuSlot(slot uint32) *types.LifeKey {
	return &types.LifeKey{Slot: slot, Gen: 1}
}

// TestLesCreationsDeProjectileSePublientToutesAvecTypeCreateurEtFin : chaque creation dans le match est publiee avec sa frame, son type, son
// createur resolu en piste (humain ou bot) et la frame de sa fin ; le createur que la cadence rattache porte `via`. La couverture compte chaque
// creation dans une seule classe de createur. MUTATIONS : une creation non publiee, le `via` retire, la fin non publiee -> ROUGE.
func TestLesCreationsDeProjectileSePublientToutesAvecTypeCreateurEtFin(t *testing.T) {
	humain, bot := uniteDuSlot(561), uniteDuSlot(600)
	cs := []types.ProjectileCreation{
		creationDeTest(2_000_000, 0x7d4f5d49, humain, 2_450_000), // fin lue
		primaireDeTest(2_100_000, *bot, 5_000_000),
		secondaireDeTest(2_900_000, nil), // rattache au bot par la cadence
		creationDeTest(3_000_000, 0x3ada37b4, nil, 0),
		creationDeTest(3_100_000, 0x3ada37b4, uniteDuSlot(900), 0), // createur sans piste
		creationDeTest(500_000, 0x7d4f5d49, humain, 0),             // avant l origine : hors du match
		creationDeTest(9_000_000, 0x7d4f5d49, humain, 0),           // apres la derniere frame : hors du match
	}
	cs[5].HasTag = false
	a := assemblageDeCreations(cs)
	a.opt.ProjectileCreations.Reads = []types.ProjectileCreation{cs[5], cs[0], cs[1], cs[2], cs[3], cs[4], cs[6]} // ordre du flux
	a.poserLesProjectilesCrees()

	end := 14
	want := []ProjectileCreation{
		{T: 10, Tag: "7d4f5d49", By: 561, Attacker: "1", End: &end},
		{T: 11, Tag: tagHex(tagCrematorPrimaire), By: 600},
		{T: 19, Tag: tagHex(tagCrematorSecondaire), By: 600, Via: viaCadence},
		{T: 20, Tag: "3ada37b4"},
		{T: 21, Tag: "3ada37b4"},
	}
	got := a.doc.ProjectileCreations
	if len(got) != len(want) {
		t.Fatalf("%d creations publiees, attendu %d : %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].T != want[i].T || got[i].Tag != want[i].Tag || got[i].By != want[i].By || got[i].Attacker != want[i].Attacker ||
			got[i].Via != want[i].Via || (got[i].End == nil) != (want[i].End == nil) || (want[i].End != nil && *got[i].End != *want[i].End) {
			t.Errorf("creation %d : %+v, attendue %+v", i, got[i], want[i])
		}
	}
	c := *a.projCov.Creations
	attendu := ProjectileCreationCoverage{Read: 7, Desynced: 2, UnreadFrames: 1, WideLocations: 3, OutOfMatch: 2, Published: 5, Authored: 5,
		ByCadence: 1, NoCreator: 1, Ambiguous: 0, AuthorNoTrack: 1, Tagged: 5, Ended: 1}
	if c != attendu {
		t.Errorf("couverture %+v, attendue %+v", c, attendu)
	}
	if c.Authored+c.ByCadence+c.NoCreator != c.Read {
		t.Errorf("une creation compte dans une seule classe de createur : %+v", c)
	}
}

// TestSansLectureDesCreationsRienNeSePublie : la marche des trames n a pas tourne : ni ligne ni couverture, jamais « zero creation ».
func TestSansLectureDesCreationsRienNeSePublie(t *testing.T) {
	a := assemblageDeCreations(nil)
	a.opt.ProjectileCreations.Stats.Scanned = false
	a.poserLesProjectilesCrees()
	if a.doc.ProjectileCreations != nil || a.projCov != nil {
		t.Errorf("rien ne se publie sans lecture : %+v, %+v", a.doc.ProjectileCreations, a.projCov)
	}
}

// TestUneCreationDeProjectileSePublieEnJSON : la forme publiee de `projectileCreations[]` ; les champs sans valeur sont absents.
func TestUneCreationDeProjectileSePublieEnJSON(t *testing.T) {
	fin := 14
	plein, err := json.Marshal(ProjectileCreation{T: 10, Tag: "95c04ef6", By: 600, Attacker: "2", Via: viaCadence, End: &fin})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"t":10,"tag":"95c04ef6","by":600,"attacker":"2","via":"cadence","end":14}`
	if string(plein) != want {
		t.Errorf("projectileCreations[] = %s, attendu %s", plein, want)
	}
	nu, _ := json.Marshal(ProjectileCreation{T: 3})
	if string(nu) != `{"t":3}` {
		t.Errorf("une creation sans type ni createur ni fin : %s", nu)
	}
}
