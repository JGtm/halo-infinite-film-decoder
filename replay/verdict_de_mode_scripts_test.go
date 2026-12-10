package replay

// verdict_de_mode_scripts_test.go — LE VERDICT DU DRAPEAU PAR LES SCRIPTS QUE LE FILM DECLARE.
//
// Un film de drapeau declare un script d'evenements de drapeau dans son chunk 0, avec ou sans rafales de capture ; un
// film d'un autre mode n'en declare aucun, quels que soient ses compteurs de drapeau. Les scripts, quand ils sont lus,
// prevalent donc sur les trois comptes ; sans eux, le verdict reste celui des trois comptes.
//
// MUTATIONS QUI DOIVENT LES FAIRE ROUGIR : ignorer `Scripts` dans [flagFilmSignalsOf] ; exiger les rafales quand les
// scripts sont lus ; ne pas poser `Scripts` dans [FilmInputs.applyTo].

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

var (
	scriptsDeGrandeBataille = []string{"bigteambattle.lua", "btbflagevents.lua", "flageventstubs.lua", "parcel_flag.lua"}
	scriptsDEscarmouche     = []string{"arenasharedevents.lua", "slayerevents.lua"}
)

// recsDeDrapeau : un vol (`24 A`) et une capture (`21 A`), sans rafale de capture.
func recsDeDrapeau() []types.StatRecord {
	return []types.StatRecord{recDeMode(1000, 12, 24, 1, 0), recDeMode(9000, 12, 21, 1, 0)}
}

func TestLeVerdictDuDrapeauSeLitDansLesScriptsDuFilm(t *testing.T) {
	cas := []struct {
		nom     string
		scripts []string
		bursts  []int
		want    bool
	}{
		{"drapeau sans rafale", scriptsDeGrandeBataille, nil, true},
		{"drapeau, rafales moins nombreuses que les captures", scriptsDeGrandeBataille, []int{9000}, true},
		{"autre mode, compteurs de drapeau et rafale", scriptsDEscarmouche, []int{9000}, false},
		{"scripts inconnus, trois comptes tenus", nil, []int{9000}, true},
		{"scripts inconnus, aucune rafale", nil, nil, false},
	}
	for _, c := range cas {
		in := FlagInput{Scanned: true, Records: recsDeDrapeau(), Bursts: c.bursts, Scripts: c.scripts}
		signals := flagFilmSignalsOf(in, &objectives.ReplisALaConsultation{})
		if got := signals.IsFlagFilm(); got != c.want {
			t.Errorf("%s : verdict %v, attendu %v (signaux %+v)", c.nom, got, c.want, signals)
		}
		if signals.FlagScript != (c.want && c.scripts != nil) {
			t.Errorf("%s : flagScript %v pour les scripts %v", c.nom, signals.FlagScript, c.scripts)
		}
	}
}

// Les gardes du balayage et de l'assemblage lisent le meme verdict : les scripts des faits se posent sur les options
// par [FilmInputs.applyTo], et la garde du drapeau s'ouvre pour un film sans rafale.
func TestLesScriptsDesFaitsOuvrentLaGardeDuDrapeau(t *testing.T) {
	in := FlagInput{Scanned: true, Records: recsDeDrapeau()}
	if drapeauBalayable(in, &objectives.ReplisALaConsultation{}) {
		t.Fatal("sans scripts ni rafale, le film ne se reconnait pas : garde du drapeau fermee")
	}
	var opt Options
	opt.Flag = in
	(FilmInputs{Scripts: scriptsDeGrandeBataille}).applyTo(&opt)
	if len(opt.Flag.Scripts) != len(scriptsDeGrandeBataille) {
		t.Fatalf("scripts de l'entree %v, attendus ceux des faits", opt.Flag.Scripts)
	}
	if !GardesDe(opt).Drapeau {
		t.Error("garde du drapeau fermee : le film declare un script d'evenements de drapeau")
	}
}

func TestLEntreeDuDrapeauAvecScriptsPorteLesScripts(t *testing.T) {
	pont := &PontParManche{}
	if EntreeDuDrapeau(recsDeDrapeau(), nil, pont).Scripts != nil {
		t.Error("l'entree sans scripts n'en porte pas")
	}
	got := EntreeDuDrapeauAvecScripts(recsDeDrapeau(), nil, scriptsDeGrandeBataille, pont)
	if len(got.Scripts) != len(scriptsDeGrandeBataille) || !got.Scanned {
		t.Errorf("entree %+v : elle porte les scripts du film", got)
	}
}

// GardesDuMode lit la famille du mode declare, pas un mot-cle : un film de drapeau sans rafale s'ouvre par les scripts
// (verdict, test ci-dessus), et l'hote qui connait le mode declare obtient la meme garde du drapeau sans passer par le
// nom de la variante. Un mode sans objectif porte n'ouvre aucun calque.
// MUTATIONS — une famille lue pour une autre : ROUGE ; le mode declare qui change le verdict : ROUGE (dernier cas).
func TestGardesDuModeSuitLaFamilleDuModeDeclare(t *testing.T) {
	cas := []struct {
		nom  string
		mode objectives.DeclaredMode
		want GardesDesPorteurs
	}{
		{"drapeau", objectives.DeclareMode(15, nil), GardesDesPorteurs{Drapeau: true}},
		{"crane", objectives.DeclareMode(18, nil), GardesDesPorteurs{Crane: true}},
		{"assaut", objectives.DeclareMode(16, nil), GardesDesPorteurs{Bombe: true}},
		{"vip", objectives.DeclareMode(23, nil), GardesDesPorteurs{VIP: true}},
		{"mise a mort", objectives.DeclareMode(6, nil), GardesDesPorteurs{}},
		{"rien de declare", objectives.DeclareMode(0, nil), GardesDesPorteurs{}},
	}
	for _, c := range cas {
		if got := GardesDuMode(c.mode); got != c.want {
			t.Errorf("%s : %+v, attendu %+v", c.nom, got, c.want)
		}
	}
	// Le mode declare ne change aucun verdict : un film non reconnu par ses scripts reste non reconnu.
	in := FlagInput{Scanned: true, Records: recsDeDrapeau(), Scripts: scriptsDEscarmouche}
	if !GardesDuMode(objectives.DeclareMode(15, nil)).Drapeau || flagFilmSignalsOf(in, &objectives.ReplisALaConsultation{}).IsFlagFilm() {
		t.Error("le verdict suit les scripts, jamais le mode declare")
	}
}
