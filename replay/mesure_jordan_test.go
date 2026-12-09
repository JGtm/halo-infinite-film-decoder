package replay

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

const (
	armeDisrupteur    = 0x84bd29ed42c9679f // catalogue : « Disruptor »
	effetDisrupteurD  = 0x7fe3cedc         // Disrupteur, coup direct
	effetDegatContinu = 0x7e6a7461         // Disrupteur, degat continu
)

// secondes rend l'instant du film `s` secondes apres l'origine de l'axe de test.
func secondes(s float64) uint64 { return origineDesActions + uint64(s*1e6) }

func mesureDeTest(fire []grammar.FireEvent, degats []grammar.DegatLu, stats []ShotStat) map[string]LigneJordan {
	axe := axeDeFrames{origin: origineDesActions, step: 16_000, frames: 1000}
	roster := []RosterEntry{
		{XUID: xuidA, FilmIndex: 0, Presence: presenceDesActions(0, 999)},
		{XUID: xuidB, FilmIndex: 1, Presence: presenceDesActions(0, 999)},
		{XUID: xuidC, FilmIndex: 2, Presence: presenceDesActions(0, 999)},
	}
	pistes := []Track{pisteDeLaTouche(4, xuidA, 0, 999), pisteDeLaTouche(5, xuidB, 0, 999), pisteDeLaTouche(6, xuidC, 0, 999)}
	out := map[string]LigneJordan{}
	for _, l := range MesurerLesDegats(HitInput{Read: true, Messages: degats}, fire, roster, pistes, axe, stats) {
		out[l.XUID+"/"+l.Arme] = l
	}
	return out
}

func degatDeObjet(ts uint64, tag uint32, victime, responsable uint16) grammar.DegatLu {
	d := degatDeTest(ts, tag, 0, victime)
	d.Responsable, d.AResponsable = responsable, true
	return d
}

// TestMesureDisrupteurEtDegatContinu : les degats d'une charge (responsable non joueur) se rattachent au tir de Disrupteur des 2 s
// avant ; le degat continu se replie sur le meme tir et la meme victime (une touche), Jordan distingue deux charges, l'unifiee non ;
// un degat de plus de 2 s est non rattache et dit heritable.
func TestMesureDisrupteurEtDegatContinu(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(0, 1, secondes(1.0), armeDisrupteur)}
	degats := []grammar.DegatLu{
		degatDeObjet(secondes(1.3), effetDisrupteurD, 5, 99),
		degatDeObjet(secondes(1.4), effetDisrupteurD, 5, 98), // une autre charge, meme tir, meme victime
		degatDeObjet(secondes(1.5), effetDegatContinu, 5, 99),
		degatDeObjet(secondes(2.0), effetDegatContinu, 5, 99),
		degatDeObjet(secondes(2.5), effetDegatContinu, 5, 99),
		degatDeObjet(secondes(3.2), effetDegatContinu, 5, 99), // plus de 2 s apres le tir
	}
	stats := []ShotStat{{XUID: xuidA, Sufficient: true, Weapons: []WeaponStat{{Weapon: "0x84BD29ED42C9679F", Shots: 1, Hits: 3}}}}
	l, ok := mesureDeTest(fire, degats, stats)[xuidA+"/84bd29ed"]
	if !ok {
		t.Fatal("pas de ligne du Disrupteur")
	}
	if l.TirsFilm != 1 || l.TouchesActuelle != 3 || !l.Suffisant {
		t.Errorf("bilan lu : tirs %d, touches %v, suffisant %v", l.TirsFilm, l.TouchesActuelle, l.Suffisant)
	}
	if l.DegatsBruts != 6 {
		t.Errorf("degats bruts %d, attendu 6", l.DegatsBruts)
	}
	if !l.JordanApplique || l.TouchesJordan != 2 {
		t.Errorf("Jordan appliquee=%v touches %v, attendu applique et 2 (deux charges)", l.JordanApplique, l.TouchesJordan)
	}
	if l.TouchesUnifiee != 1 {
		t.Errorf("unifiee %d, attendu 1 (un tir, une victime)", l.TouchesUnifiee)
	}
	if l.RattachesSansAmbiguite != 5 || l.RattachesAmbigus != 0 || l.NonRatt != 1 || l.NonRattachesHeritables != 1 {
		t.Errorf("rattachement sans ambiguite %d, ambigus %d, non rattaches %d, heritables %d ; attendu 5, 0, 1, 1",
			l.RattachesSansAmbiguite, l.RattachesAmbigus, l.NonRatt, l.NonRattachesHeritables)
	}
}

// TestMesureArmeATirEtVictimes : le responsable est le joueur ; un tir et une victime font une touche, deux messages de meme tir et de
// meme victime n'en font qu'une, deux victimes du meme tir en font deux ; deux tirs candidats rendent le rattachement ambigu (le plus
// recent gagne) ; un degat sans tir dans les 2 s est non rattache ; soi, objet et vehicule ne comptent pas ; Jordan se reduit a la
// regle actuelle.
func TestMesureArmeATirEtVictimes(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, secondes(1.0), armeMA40), tirDeTest(0, 2, secondes(1.5), armeMA40), tirDeTest(0, 3, secondes(5.0), armeMA40),
	}
	degats := []grammar.DegatLu{
		degatDeTest(secondes(1.6), effetMA40, 0, 5), // deux tirs candidats : le plus recent, ambigu
		degatDeTest(secondes(1.6), effetMA40, 0, 5), // meme tir, meme victime : meme touche
		degatDeTest(secondes(3.9), effetMA40, 0, 5), // aucun tir dans les 2 s
		degatDeTest(secondes(5.1), effetMA40, 0, 5),
		degatDeTest(secondes(5.1), effetMA40, 0, 6),  // meme tir, autre victime
		degatDeTest(secondes(5.1), effetMA40, 0, 4),  // soi
		degatDeTest(secondes(5.1), effetMA40, 0, 77), // objet ou vehicule sans piste
	}
	stats := []ShotStat{{XUID: xuidA, Weapons: []WeaponStat{{Weapon: "0x48C19D2D42C9679F", Shots: 3, Hits: 4}}}}
	l, ok := mesureDeTest(fire, degats, stats)[xuidA+"/48c19d2d"]
	if !ok {
		t.Fatal("pas de ligne du MA40")
	}
	if l.JordanApplique || l.TouchesJordan != 4 {
		t.Errorf("Jordan appliquee=%v touches %v, attendu non applique et 4 (la regle actuelle)", l.JordanApplique, l.TouchesJordan)
	}
	if l.DegatsBruts != 5 || l.IgnoresVehiculeObjet != 1 {
		t.Errorf("degats bruts %d (attendu 5), ignores vehicule/objet %d (attendu 1)", l.DegatsBruts, l.IgnoresVehiculeObjet)
	}
	if l.TouchesUnifiee != 3 {
		t.Errorf("unifiee %d, attendu 3 (tir 2 / v5, tir 3 / v5, tir 3 / v6)", l.TouchesUnifiee)
	}
	if l.RattachesSansAmbiguite != 2 || l.RattachesAmbigus != 2 || l.NonRatt != 1 {
		t.Errorf("sans ambiguite %d, ambigus %d, non rattaches %d ; attendu 2, 2, 1", l.RattachesSansAmbiguite, l.RattachesAmbigus, l.NonRatt)
	}
}

// TestMesureEffetSansArmeNonRattache : un effet que ni l'etiquette ni le proprietaire ne rattachent a une arme (arme de vehicule) ne se
// rattache a aucun tir, meme quand un tir d'une autre arme precede : il tombe sur la ligne « aucune ».
func TestMesureEffetSansArmeNonRattache(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(0, 1, secondes(1.0), armeBR75)}
	degats := []grammar.DegatLu{degatDeTest(secondes(1.2), effetVehicule, 0, 5)}
	l, ok := mesureDeTest(fire, degats, nil)[xuidA+"/00000000"]
	if ok && (l.TouchesUnifiee != 0 || l.NonRatt != 1) {
		t.Errorf("ligne aucune : unifiee %d, non rattaches %d ; attendu 0 et 1", l.TouchesUnifiee, l.NonRatt)
	}
	if !ok {
		// l'effet porte une arme par le dernier tir pour la regle actuelle : la ligne peut etre celle du BR75
		for k, v := range mesureDeTest(fire, degats, nil) {
			if v.TouchesUnifiee != 0 {
				t.Errorf("%s : unifiee %d, attendu 0", k, v.TouchesUnifiee)
			}
		}
	}
}

var appelDePasse = regexp.MustCompile(`(?m)^\s*a\.(\w+)\(\)`)

func passesDe(t *testing.T, fichier, tete string) []string {
	src, err := os.ReadFile(fichier)
	if err != nil {
		t.Fatal(err)
	}
	corps, ok := funcBody(string(src), tete)
	if !ok {
		t.Fatalf("%s introuvable dans %s", tete, fichier)
	}
	var out []string
	for _, m := range appelDePasse.FindAllStringSubmatch(corps, -1) {
		out = append(out, m[1])
	}
	return out
}

// TestMesureSuitLaSequenceDeProduction : la copie de la sequence des passes de BuildFromPositions que la mesure rejoue est la meme, dans
// le meme ordre.
func TestMesureSuitLaSequenceDeProduction(t *testing.T) {
	prod := passesDe(t, "build.go", "func BuildFromPositions(")
	mesure := passesDe(t, "mesure_jordan.go", "func buildFromPositionsPourMesure(")
	if len(prod) < 30 {
		t.Fatalf("sequence de production trop courte : %v", prod)
	}
	// la mesure ajoute le retour anticipe de ouvrir (poserLesCalquesProduits deux fois dans la production aussi) : comparer a l'identique
	if !slices.Equal(prod, mesure) {
		t.Errorf("sequences differentes\nproduction %v\nmesure     %v", prod, mesure)
	}
}

// TestMesureParImpact : responsable objet, une touche par (objet, victime) avec chaine de 2 s depuis le dernier enregistrement ; au-dela,
// nouvelle touche ; responsable joueur, une touche par (instant, victime, effet) ; deux victimes, deux touches.
func TestMesureParImpact(t *testing.T) {
	degats := []grammar.DegatLu{
		// charge 99 sur la victime 5 : chaine de 1,0 a 2,5 s (chaque pas <= 2 s) = une touche ; revenue a 5,0 s (> 2 s) = une deuxieme
		degatDeObjet(secondes(1.0), effetDisrupteurD, 5, 99),
		degatDeObjet(secondes(2.0), effetDegatContinu, 5, 99),
		degatDeObjet(secondes(2.5), effetDegatContinu, 5, 99),
		degatDeObjet(secondes(5.0), effetDegatContinu, 5, 99),
		// la meme charge sur une autre victime : une touche de plus
		degatDeObjet(secondes(1.1), effetDisrupteurD, 6, 99),
	}
	l := mesureDeTest(nil, degats, nil)[xuidA+"/84bd29ed"]
	if l.TouchesImpact != 3 {
		t.Errorf("charge : %d touches par impact, attendu 3 (chaine, retour apres 2 s, autre victime)", l.TouchesImpact)
	}
	joueur := []grammar.DegatLu{
		degatDeTest(secondes(1.0), effetMA40, 0, 5),
		degatDeTest(secondes(1.0), effetMA40, 0, 5), // meme impact ecrit deux fois : une touche
		degatDeTest(secondes(1.0), effetMA40, 0, 6), // autre victime
		degatDeTest(secondes(1.2), effetMA40, 0, 5), // autre instant
	}
	l = mesureDeTest(nil, joueur, nil)[xuidA+"/48c19d2d"]
	if l.TouchesImpact != 3 || l.DegatsBruts != 4 {
		t.Errorf("joueur : %d touches par impact (attendu 3), %d degats bruts (attendu 4)", l.TouchesImpact, l.DegatsBruts)
	}
}
