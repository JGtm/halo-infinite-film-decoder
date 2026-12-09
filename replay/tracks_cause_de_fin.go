package replay

// tracks_cause_de_fin.go — POURQUOI CHAQUE VIE FINIT, DECIDE SUR DES LECTURES DU FILM.
//
// Chaque piste publie une cause de fin ([Track.EndCause]). Les causes se decident dans un ordre fixe ; la premiere
// lecture qui s applique l emporte :
//
//	killed    le compteur de morts du joueur monte au tableau des scores a la fin lue de la vie, et une ligne de
//	          `eliminations[]` nomme ce joueur victime a [eliminationDeathWindowMS] de cette montee
//	died      le compteur monte, aucune elimination ne le nomme : suicide, trahison, mort sans tueur, ou elimination
//	          dont la victime n est pas lue
//	filmEnd   la vie finit sur la derniere image de l axe, ou c est la derniere vie du joueur et son corps est encore
//	          commande quand le film cesse d ecrire ([LifeEndCoverage.Open] sans piste suivante du slot,
//	          [LifeEndCoverage.FilmEnd]) ; un corps ouvert dont le joueur a une vie suivante ne dit rien
//	left     le corps est supprime encore commande ([EndReasonDeleted]), c est la derniere vie du joueur et toutes
//	          ses plages de listage sont fermees
//	roundEnd  le corps est lache ou supprime ([EndReasonReleased], [EndReasonDeleted]) pendant que l horloge de manche
//	          est arretee a la fin lue : la fin d une manche, la derniere comprise
//	unknown   aucune de ces lectures
//
// UNE MORT EST UNE FIN DE VIE QUE LE TABLEAU DES SCORES COMPTE, comme dans libfilmshell (Dend, OpenSpartan, licence
// MIT, `src/lives.rs`). Un lacher de commande seul n en est pas une : la fin du match fait lacher leur corps aux
// survivants sans compter de mort. La FIN LUE d une vie est son lacher quand le film l ecrit ([Track.ReleaseFrame]),
// sinon la fin de la piste. Une montee du compteur se rattache a la vie du meme joueur dont la fin lue est la plus
// proche, a [deathCounterWindowMS] au plus, et a une seule vie ; une elimination ne nomme qu une mort. Une
// vie dont le joueur n a pas de ligne au tableau (bot, vie sans nom, joueur que le tableau ne nomme pas) ne peut pas
// finir par une mort, et une `unknown` de ce cas se compte a part ([EndCauseCoverage.UnknownNoCounter]).

import (
	"slices"
	"sort"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les causes de fin d une vie ([Track.EndCause]).
const (
	EndCauseKilled   = "killed"
	EndCauseDied     = "died"
	EndCauseLeft     = "left"
	EndCauseRoundEnd = "roundEnd"
	EndCauseFilmEnd  = "filmEnd"
	EndCauseUnknown  = "unknown"
)

const (
	// deathCounterWindowMS borne l ecart, en millisecondes, entre la montee du compteur de morts et la fin lue de la vie :
	// le tableau ecrit la mort a un pas du lacher, et jusqu a cinq pas apres la derniere position d un corps supprime. 165 ms
	// sont cinq images a 33 ms ; la fenetre se convertit avec le pas du document ([framesOfMS]).
	deathCounterWindowMS = 165
	// eliminationDeathWindowMS borne l ecart, en millisecondes, entre l elimination et la montee du compteur de sa victime :
	// les deux compteurs sont ecrits par le meme tableau, a la meme image ou a la suivante. 33 ms sont une image a 33 ms.
	eliminationDeathWindowMS = 33
)

// EndCauseCoverage compte les causes de fin des pistes publiees ; les six comptes de causes somment le nombre de pistes.
type EndCauseCoverage struct {
	// DeathsRead : le tableau des scores publie au moins un joueur (`scoreTimeline.players`) ; faux, aucune vie ne
	// peut finir par une mort.
	DeathsRead bool `json:"deathsRead"`
	Killed     int  `json:"killed"`
	Died       int  `json:"died"`
	Left       int  `json:"left"`
	RoundEnd   int  `json:"roundEnd"`
	FilmEnd    int  `json:"filmEnd"`
	Unknown    int  `json:"unknown"`
	// UnknownNoCounter : parmi `unknown`, les vies dont le joueur n a pas de ligne au tableau des scores.
	UnknownNoCounter int `json:"unknownNoCounter"`
	// DeathsWithoutLife : les montees du compteur de morts qu aucune vie publiee du joueur ne prend.
	DeathsWithoutLife int `json:"deathsWithoutLife"`
}

// causeDeFinInput porte les lectures publiees dont la cause de fin se decide.
type causeDeFinInput struct {
	Tracks       []Track
	Players      []PlayerScore
	Eliminations []Elimination
	// Listings / ListingsScanned : les plages de listage du film et le temoin de leur lecture.
	Listings        []types.RosterListing
	ListingsScanned bool
	// Clock : l horloge de manche publiee, dans l ordre des images.
	Clock []ClockSample
	// OpenAtFilmEnd dit, par piste, que son corps est encore commande quand le film cesse d ecrire ; nil sans lecture.
	OpenAtFilmEnd []bool
	// Frames est le nombre d images de l axe.
	Frames int
	// FrameIntervalMS est le pas de l axe, en millisecondes : les fenetres de la decision s y convertissent.
	FrameIntervalMS int
}

// causesDeFin rend la cause de fin de chaque piste, dans l ordre des pistes, et leurs comptes.
func causesDeFin(in causeDeFinInput) ([]string, EndCauseCoverage) {
	cov := EndCauseCoverage{DeathsRead: len(in.Players) > 0}
	montees := rattacherLesMorts(in.Tracks, in.Players, framesOfMS(deathCounterWindowMS, in.FrameIntervalMS), &cov)
	victimes := victimesParJoueur(in.Eliminations)
	fenetreElimination := framesOfMS(eliminationDeathWindowMS, in.FrameIntervalMS)
	derniere := dernieresVies(in.Tracks)
	partis := joueursPartis(in)
	avecLigne := joueursAvecLigne(in.Players)
	out := make([]string, len(in.Tracks))
	for i, t := range in.Tracks {
		ouverte := in.ouverteALaFin(i) && derniere[i]
		switch {
		case montees[i] >= 0 && prendreUneVictime(victimes[t.XUID], montees[i], fenetreElimination):
			out[i] = EndCauseKilled
		case montees[i] >= 0:
			out[i] = EndCauseDied
		case t.EndFrame >= in.Frames-1 || ouverte:
			out[i] = EndCauseFilmEnd
		case t.EndReason == EndReasonDeleted && derniere[i] && partis[t.XUID]:
			out[i] = EndCauseLeft
		case t.EndReason != "" && horlogeArreteeA(in.Clock, finLueDeLaVie(t)):
			out[i] = EndCauseRoundEnd
		default:
			out[i] = EndCauseUnknown
			if !avecLigne[t.XUID] {
				cov.UnknownNoCounter++
			}
		}
		cov.compter(out[i])
	}
	return out, cov
}

// joueursAvecLigne rend les joueurs qui ont une ligne au tableau des scores.
func joueursAvecLigne(players []PlayerScore) map[string]bool {
	avecLigne := make(map[string]bool, len(players))
	for _, p := range players {
		avecLigne[p.XUID] = true
	}
	return avecLigne
}

// ouverteALaFin dit que le corps de la piste `i` est encore commande quand le film cesse d ecrire.
func (in causeDeFinInput) ouverteALaFin(i int) bool {
	return in.OpenAtFilmEnd != nil && in.OpenAtFilmEnd[i]
}

// compter ajoute une cause a son compte.
func (c *EndCauseCoverage) compter(cause string) {
	switch cause {
	case EndCauseKilled:
		c.Killed++
	case EndCauseDied:
		c.Died++
	case EndCauseFilmEnd:
		c.FilmEnd++
	case EndCauseLeft:
		c.Left++
	case EndCauseRoundEnd:
		c.RoundEnd++
	default:
		c.Unknown++
	}
}

// finLueDeLaVie rend l image de la fin lue d une piste : son lacher quand le film l ecrit, sinon sa fin.
func finLueDeLaVie(t Track) int {
	if t.ReleaseFrame != nil {
		return *t.ReleaseFrame
	}
	return t.EndFrame
}

// rattacherLesMorts rend, par piste, l image de la montee du compteur de morts qu elle prend, -1 sans montee. Chaque
// montee va a la piste du joueur dont la fin lue est la plus proche dans la fenetre et qui n en a pas deja une ; une
// montee qu aucune piste ne prend se compte. `fenetre` est la fenetre de rattachement, en images.
func rattacherLesMorts(tracks []Track, players []PlayerScore, fenetre int, cov *EndCauseCoverage) []int {
	out := make([]int, len(tracks))
	parJoueur := map[string][]int{}
	for i, t := range tracks {
		out[i] = -1
		if t.XUID != "" {
			parJoueur[t.XUID] = append(parJoueur[t.XUID], i)
		}
	}
	for _, p := range players {
		for _, f := range monteesDuCompteur(p.Deaths.Total) {
			best := -1
			for _, i := range parJoueur[p.XUID] {
				d := abs(finLueDeLaVie(tracks[i]) - f)
				if out[i] < 0 && d <= fenetre && (best < 0 || d < abs(finLueDeLaVie(tracks[best])-f)) {
					best = i
				}
			}
			if best < 0 {
				cov.DeathsWithoutLife++
				continue
			}
			out[best] = f
		}
	}
	return out
}

// monteesDuCompteur rend les images ou une courbe cumulee monte, dans l ordre.
func monteesDuCompteur(total []ScoreTick) []int {
	var out []int
	prev := 0
	for _, k := range total {
		if k.V > prev {
			out = append(out, k.T)
		}
		prev = max(prev, k.V)
	}
	return out
}

// eliminationsSubies porte les images des eliminations qui nomment un joueur victime, et celles deja prises.
type eliminationsSubies struct {
	frames []int
	prises []bool
}

// victimesParJoueur rend, par victime nommee, ses eliminations.
func victimesParJoueur(elims []Elimination) map[string]*eliminationsSubies {
	out := map[string]*eliminationsSubies{}
	for _, e := range elims {
		if e.Victim == "" {
			continue
		}
		s := out[e.Victim]
		if s == nil {
			s = &eliminationsSubies{}
			out[e.Victim] = s
		}
		s.frames = append(s.frames, e.T)
		s.prises = append(s.prises, false)
	}
	return out
}

// prendreUneVictime prend la premiere elimination non prise a `fenetre` images au plus de `f` ([eliminationDeathWindowMS]
// converti) et dit si elle existe.
func prendreUneVictime(s *eliminationsSubies, f, fenetre int) bool {
	if s == nil {
		return false
	}
	for k, t := range s.frames {
		if !s.prises[k] && abs(t-f) <= fenetre {
			s.prises[k] = true
			return true
		}
	}
	return false
}

// dernieresVies dit, par piste, qu aucune autre piste du meme joueur ne commence apres elle. Une piste sans xuid n est
// la derniere vie de personne.
func dernieresVies(tracks []Track) []bool {
	dernierDebut := map[string]int{}
	for _, t := range tracks {
		if d, ok := dernierDebut[t.XUID]; !ok || t.StartFrame > d {
			dernierDebut[t.XUID] = t.StartFrame
		}
	}
	out := make([]bool, len(tracks))
	for i, t := range tracks {
		out[i] = t.XUID != "" && t.StartFrame == dernierDebut[t.XUID]
	}
	return out
}

// joueursPartis rend les joueurs dont toutes les plages de listage sont fermees ; aucun sans lecture des plages.
func joueursPartis(in causeDeFinInput) map[string]bool {
	out := map[string]bool{}
	if !in.ListingsScanned {
		return out
	}
	for x, ls := range listagesParXUID(in.Listings) {
		out[x] = !slices.ContainsFunc(ls, func(l types.RosterListing) bool { return l.ToUS == 0 })
	}
	return out
}

// horlogeArreteeA dit que la derniere lecture de l horloge de manche a l image `f` ou avant est arretee.
func horlogeArreteeA(clock []ClockSample, f int) bool {
	k := sort.Search(len(clock), func(i int) bool { return clock[i].T > f })
	return k > 0 && clock[k-1].State == etatHorlogeArretee
}

// poserLesCausesDeFin pose sur chaque piste sa cause de fin et la couverture. Apres les eliminations, dont la victime
// separe `killed` de `died`.
func (a *assemblage) poserLesCausesDeFin() {
	if len(a.doc.Tracks) == 0 {
		return
	}
	in := causeDeFinInput{Tracks: a.doc.Tracks, Eliminations: a.doc.Eliminations, Listings: a.opt.Presences.Listings,
		ListingsScanned: a.opt.Presences.ListingStats.Scanned, Clock: a.doc.RoundClock, Frames: a.doc.FrameCount,
		FrameIntervalMS: a.interval}
	if a.doc.ScoreTimeline != nil {
		in.Players = a.doc.ScoreTimeline.Players
	}
	if a.finsLues != nil {
		in.OpenAtFilmEnd = make([]bool, len(a.finsLues))
		for i, f := range a.finsLues {
			in.OpenAtFilmEnd[i] = f.ouverteALaFin
		}
	}
	causes, cov := causesDeFin(in)
	for i, c := range causes {
		a.doc.Tracks[i].EndCause = c
	}
	a.trackCov.EndCauses = &cov
}
