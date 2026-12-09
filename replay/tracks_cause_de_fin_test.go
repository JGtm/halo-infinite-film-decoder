package replay

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// tracks_cause_de_fin_test.go — LA CAUSE DE FIN DE CHAQUE VIE. Tout est synthétique, les identifiants sont des étiquettes.

// vieDesCauses : une vie du joueur `x` du slot `slot`, de `debut` à `fin`, finie comme `raison` (lâcher à `fin` pour `released`).
func vieDesCauses(slot uint32, x string, debut, fin int, raison string) Track {
	t := Track{Slot: slot, XUID: x, StartFrame: debut, EndFrame: fin, EndReason: raison}
	if raison == EndReasonReleased {
		f := fin
		t.ReleaseFrame = &f
	}
	return t
}

// mortsDesCauses : un joueur dont le compteur de morts monte d'une unité à chaque image donnée.
func mortsDesCauses(x string, frames ...int) PlayerScore {
	var pts [][2]int
	for i, f := range frames {
		pts = append(pts, [2]int{f, i + 1})
	}
	return PlayerScore{XUID: x, Deaths: totalOf(pts...)}
}

const xuidDeTestA, xuidDeTestB = "11", "22"

// horlogeDesCauses : l horloge de manche descend jusqu a l image 150, s arrete de 150 a 199, puis descend de nouveau.
var horlogeDesCauses = []ClockSample{{T: 0, Left: 600, Limit: 600, State: etatHorlogeDescend},
	{T: 150, Left: 0, Limit: 600, State: etatHorlogeArretee}, {T: 200, Left: 600, Limit: 600, State: etatHorlogeDescend}}

func entreeDesCauses(tracks []Track, players []PlayerScore, elims []Elimination, ls []types.RosterListing) causeDeFinInput {
	return causeDeFinInput{Tracks: tracks, Players: players, Eliminations: elims, Listings: ls, ListingsScanned: true,
		Clock: horlogeDesCauses, Frames: 1000, FrameIntervalMS: DefaultFrameIntervalMS}
}

// Les six causes, chacune lue dans le film.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : tenir un lâcher pour une mort sans compteur ; rattacher l'élimination à une autre
// image que la montée du compteur ; prendre une fin sur la dernière image pour une mort ; tenir un départ sans plages
// fermées ; tenir une suppression sans vie suivante pour une fin de manche.
func TestCausesDeFin_Cas(t *testing.T) {
	cas := []struct {
		nom    string
		in     causeDeFinInput
		causes []string
	}{
		{"mort tuee : compteur et elimination a la meme image",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased)},
				[]PlayerScore{mortsDesCauses(xuidDeTestA, 101)}, []Elimination{{T: 101, XUID: xuidDeTestB, Victim: xuidDeTestA}}, nil),
			[]string{EndCauseKilled}},
		{"mort sans elimination : compteur seul",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased)},
				[]PlayerScore{mortsDesCauses(xuidDeTestA, 99)}, nil, nil),
			[]string{EndCauseDied}},
		{"elimination a deux images de la montee : mort sans elimination",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased)},
				[]PlayerScore{mortsDesCauses(xuidDeTestA, 100)}, []Elimination{{T: 102, XUID: xuidDeTestB, Victim: xuidDeTestA}}, nil),
			[]string{EndCauseDied}},
		{"lacher sans compteur qui monte : ni mort ni autre lecture, inconnue",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased), vieDesCauses(1, xuidDeTestA, 300, 400, EndReasonReleased)},
				[]PlayerScore{mortsDesCauses(xuidDeTestA, 400)}, nil, nil),
			[]string{EndCauseUnknown, EndCauseDied}},
		{"fin sur la derniere image sans mort : fin du film",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 999, EndReasonReleased)}, []PlayerScore{mortsDesCauses(xuidDeTestA)}, nil, nil),
			[]string{EndCauseFilmEnd}},
		{"suppression horloge arretee : fin de manche",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 160, EndReasonDeleted), vieDesCauses(2, xuidDeTestA, 200, 999, "")},
				[]PlayerScore{mortsDesCauses(xuidDeTestA)}, nil, nil),
			[]string{EndCauseRoundEnd, EndCauseFilmEnd}},
		{"suppression horloge en marche, vie suivante : inconnue",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonDeleted), vieDesCauses(2, xuidDeTestA, 200, 999, "")},
				[]PlayerScore{mortsDesCauses(xuidDeTestA)}, nil, nil),
			[]string{EndCauseUnknown, EndCauseFilmEnd}},
		{"derniere vie, horloge arretee, plages fermees : depart avant fin de manche",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 160, EndReasonDeleted)}, []PlayerScore{mortsDesCauses(xuidDeTestA)}, nil,
				[]types.RosterListing{{XUID: 11, Slot: 0, FromUS: 1, ToUS: 5_000_000}}),
			[]string{EndCauseLeft}},
		{"derniere vie, plages fermees : depart",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonDeleted)}, []PlayerScore{mortsDesCauses(xuidDeTestA)}, nil,
				[]types.RosterListing{{XUID: 11, Slot: 0, FromUS: 1, ToUS: 5_000_000}}),
			[]string{EndCauseLeft}},
		{"derniere vie, plage encore ouverte, suppression sans vie suivante : inconnue",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonDeleted)}, []PlayerScore{mortsDesCauses(xuidDeTestA)}, nil,
				[]types.RosterListing{{XUID: 11, Slot: 0, FromUS: 1, ToUS: 5_000_000}, {XUID: 11, Slot: 0, FromUS: 6_000_000}}),
			[]string{EndCauseUnknown}},
		{"une mort suivie d un depart reste une mort",
			entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased)}, []PlayerScore{mortsDesCauses(xuidDeTestA, 100)}, nil,
				[]types.RosterListing{{XUID: 11, Slot: 0, FromUS: 1, ToUS: 5_000_000}}),
			[]string{EndCauseDied}},
	}
	for _, c := range cas {
		got, _ := causesDeFin(c.in)
		if !reflect.DeepEqual(got, c.causes) {
			t.Errorf("%s : causes %v, attendu %v", c.nom, got, c.causes)
		}
	}
}

// Un lâcher sans mort comptée pendant que l'horloge est arrêtée est une fin de manche ; l'horloge se lit au lâcher, pas à
// la fin de la piste. Une vie sans fin lue ne finit pas par une fin de manche, même horloge arrêtée.
func TestCausesDeFin_LacherHorlogeArretee(t *testing.T) {
	lacheEnManche := vieDesCauses(1, xuidDeTestA, 10, 160, EndReasonReleased)
	r := 140
	lacheEnManche.ReleaseFrame = &r
	in := entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 160, EndReasonReleased), lacheEnManche,
		vieDesCauses(2, xuidDeTestB, 10, 160, "")}, []PlayerScore{mortsDesCauses(xuidDeTestA), mortsDesCauses(xuidDeTestB)}, nil, nil)
	got, cov := causesDeFin(in)
	if want := []string{EndCauseRoundEnd, EndCauseUnknown, EndCauseUnknown}; !reflect.DeepEqual(got, want) {
		t.Errorf("causes %v, attendu %v", got, want)
	}
	if cov.RoundEnd != 1 || cov.Unknown != 2 || cov.UnknownNoCounter != 0 {
		t.Errorf("couverture %+v", cov)
	}
}

// La dernière vie d'un joueur dont le corps est encore commandé quand le film cesse d'écrire finit avec le film, même si
// sa dernière position précède la dernière image. Le même corps ouvert, quand le joueur a une vie suivante, ne dit rien.
func TestCausesDeFin_CorpsOuvertALaFinDuFilm(t *testing.T) {
	in := entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 990, ""), vieDesCauses(2, xuidDeTestB, 10, 300, ""),
		vieDesCauses(3, xuidDeTestB, 400, 999, "")}, []PlayerScore{mortsDesCauses(xuidDeTestA), mortsDesCauses(xuidDeTestB)}, nil, nil)
	if got, _ := causesDeFin(in); !reflect.DeepEqual(got, []string{EndCauseUnknown, EndCauseUnknown, EndCauseFilmEnd}) {
		t.Fatalf("sans lecture du corps : %v", got)
	}
	in.OpenAtFilmEnd = []bool{true, true, false}
	if got, _ := causesDeFin(in); !reflect.DeepEqual(got, []string{EndCauseFilmEnd, EndCauseUnknown, EndCauseFilmEnd}) {
		t.Errorf("corps ouverts a la fin : %v", got)
	}
}

// Une montée du compteur se rattache à une seule vie : deux vies dont les fins lues encadrent la même montée n'en prennent
// qu'une, la plus proche. Une élimination ne nomme qu'une mort.
func TestCausesDeFin_UneMonteeUneVie(t *testing.T) {
	in := entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased), vieDesCauses(2, xuidDeTestA, 101, 103, EndReasonReleased)},
		[]PlayerScore{mortsDesCauses(xuidDeTestA, 102)}, []Elimination{{T: 102, XUID: xuidDeTestB, Victim: xuidDeTestA}}, nil)
	got, cov := causesDeFin(in)
	if want := []string{EndCauseUnknown, EndCauseKilled}; !reflect.DeepEqual(got, want) {
		t.Errorf("causes %v, attendu %v", got, want)
	}
	if cov.Killed != 1 || cov.Unknown != 1 || cov.DeathsWithoutLife != 0 {
		t.Errorf("couverture %+v", cov)
	}
}

// Sans tableau des scores, une mort ne se lit pas : la fin d'une vie lâchée en cours de film est inconnue, et la couverture
// dit que le compteur n'est pas lu. Les causes se comptent et leur somme vaut le nombre de pistes.
func TestCausesDeFin_CouvertureEtTableauAbsent(t *testing.T) {
	in := causeDeFinInput{Tracks: []Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased), vieDesCauses(2, "", 10, 999, "")},
		Frames: 1000, FrameIntervalMS: DefaultFrameIntervalMS}
	got, cov := causesDeFin(in)
	if want := []string{EndCauseUnknown, EndCauseFilmEnd}; !reflect.DeepEqual(got, want) {
		t.Fatalf("causes %v, attendu %v", got, want)
	}
	if cov.DeathsRead || cov.Unknown != 1 || cov.UnknownNoCounter != 1 || cov.FilmEnd != 1 ||
		cov.Killed+cov.Died+cov.Left+cov.RoundEnd != 0 {
		t.Errorf("couverture %+v", cov)
	}
	in.Players = []PlayerScore{mortsDesCauses(xuidDeTestA, 100, 500)}
	_, cov = causesDeFin(in)
	if !cov.DeathsRead || cov.Died != 1 || cov.DeathsWithoutLife != 1 {
		t.Errorf("couverture %+v : une mort rattachee, une montee sans vie attendues", cov)
	}
}

// Les deux fenêtres sont des durées : à 33 ms par image (la cadence du document) elles valent 5 et 1 images, à 100 ms 1 et 0.
// La même durée de 165 ms sépare la montée du compteur de la fin lue de la vie dans les deux cas ; une durée plus longue ne
// la rattache pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter la fenêtre en images (5 à toute cadence) ; ignorer le pas du document.
func TestCausesDeFin_FenetresEnMillisecondes(t *testing.T) {
	cas := []struct {
		nom             string
		pas, montee     int
		elimination     int
		rattachee, tuee bool
	}{
		{"33 ms : 5 images, 165 ms", 33, 105, 106, true, true},
		{"33 ms : 6 images, 198 ms", 33, 106, 106, false, false},
		{"33 ms : elimination a une image", 33, 100, 101, true, true},
		{"33 ms : elimination a deux images", 33, 100, 102, true, false},
		{"100 ms : une image, 100 ms", 100, 101, 101, true, true},
		{"100 ms : deux images, 200 ms", 100, 102, 102, false, false},
		{"100 ms : elimination a la meme image", 100, 100, 100, true, true},
		{"100 ms : elimination a une image, 100 ms", 100, 100, 101, true, false},
	}
	for _, c := range cas {
		in := entreeDesCauses([]Track{vieDesCauses(1, xuidDeTestA, 10, 100, EndReasonReleased)},
			[]PlayerScore{mortsDesCauses(xuidDeTestA, c.montee)}, []Elimination{{T: c.elimination, XUID: xuidDeTestB, Victim: xuidDeTestA}}, nil)
		in.FrameIntervalMS = c.pas
		got, cov := causesDeFin(in)
		if rattachee := cov.DeathsWithoutLife == 0; rattachee != c.rattachee {
			t.Errorf("%s : montee rattachee %v, attendu %v", c.nom, rattachee, c.rattachee)
		}
		if tuee := got[0] == EndCauseKilled; tuee != c.tuee {
			t.Errorf("%s : cause %s, tuee attendu %v", c.nom, got[0], c.tuee)
		}
	}
}
