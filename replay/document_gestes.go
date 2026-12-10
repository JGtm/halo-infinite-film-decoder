package replay

// document_gestes.go — LES GESTES DU JOUEUR, lus dans les messages de la vue A : le coup de mêlée et le lancer
// amorcé.
//
// CE QUE C EST. Le film écrit, dans la liste d événements de la trame, un message quand un joueur ENGAGE un
// geste : `biped_melee_initiate` (genre 40, le coup part) et `biped_throw_initiate` (genre 39, le lancer est
// amorcé). Chaque ligne dit quand (la frame et la milliseconde), qui (`place`, l index de joueur du film tel que
// le message l écrit, le même espace que `reloads[].place` et `roster[].filmIndex`) et quel geste (`kind`).
//
// CE QUE CA NE DIT PAS. Ni le résultat ni la durée : un coup part qu il touche ou non (`damage[]` dit ce qui
// touche), et une amorce n est pas une grenade (`grenades[]` dit le projectile, qui naît plus tard). Les deux
// sont des faits distincts : l amorce et la sortie. Ni la vie : la place se relie à la vie par le roster et sa
// présence, comme celle des rechargements.
//
// PAS DE PORTE DE CADENCE. Le message est écrit à chaque geste, quelle que soit la cadence à laquelle le film
// enregistre les commandes (contrairement à un bouton tenu, `stances[]`, dont un appui d un tick se perd à 30 Hz).
// Mesure : la part des éliminations au corps à corps du film précédées d un geste de mêlée du même joueur est la même sous
// et sur la cadence, pour les joueurs présents dès le début ; un lancer de grenade est précédé d un geste de lancer dans
// 99,4 % des cas à 30 Hz comme à 99,8 % à 60 Hz. Les gestes se publient donc sur tout film.
//
// Le canal de la grammaire rend un geste par (trame, genre, joueur, références) : les copies du même message dans
// la même trame sont retirées et comptées (`coverage.gestures.copies`). Une trame dont la liste d événements
// s arrête sur un message non lu perd ceux qui la suivent (`coverage.gestures.stoppedFrames`) : le compte d un tel
// film est un plancher.

import (
	"cmp"
	"log/slog"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les genres de geste, tels que `gestures[].kind` les écrit.
const (
	// GestureKindMelee : le coup de mêlée part.
	GestureKindMelee = "melee"
	// GestureKindThrowStart : le lancer est amorcé ; le projectile part plus tard (`grenades[]`).
	GestureKindThrowStart = "throwStart"
)

// microsecondesParMilliseconde convertit l horloge du film (microsecondes) en millisecondes.
const microsecondesParMilliseconde = 1000

// Gesture est UN geste, sur l axe de frames du document.
type Gesture struct {
	// T est l index de frame de la trame qui écrit le message, sur le même axe que Point.T.
	T int `json:"t"`
	// Ms est l instant de la trame à la milliseconde, depuis l origine de l axe de frames (la frame 0).
	Ms int `json:"ms"`
	// Place est l index de roster (`roster[].filmIndex`) de l auteur du geste. C est l occupant de la piste que désigne l unité
	// de l en-tête du message à l instant du geste (comme la victime d une touche) ; sans piste humaine, c est l index de joueur
	// que le message écrit, qui n est PAS toujours le `filmIndex` : sur plusieurs films, la numérotation des messages diffère de
	// celle du roster, et un arrivant reprend la place d un partant. `coverage.gestures.reassigned` compte les gestes dont
	// l unité a corrigé l index du message.
	Place int `json:"place"`
	// Kind est le geste : [GestureKindMelee] ou [GestureKindThrowStart].
	Kind string `json:"kind"`
}

// GestureCoverage dit ce que le calque a lu et ce qu il a ecarte.
//
// L IDENTITE : read = copies + gated + withoutPlayer + beforeOrigin + afterEnd + published.
type GestureCoverage struct {
	// Frames, ClosedFrames, StoppedFrames : les trames delta du film et ce que la lecture de leur liste
	// d événements en a fait, lue jusqu au terminateur ou arrêtée par un message non lu (ceux qui suivent
	// l arrêt sont perdus).
	Frames        int `json:"frames"`
	ClosedFrames  int `json:"closedFrames"`
	StoppedFrames int `json:"stoppedFrames"`
	// Read : les messages de geste lus. Copies : ceux qui copient un message de la même trame (même genre,
	// même auteur, mêmes références) et ne sont pas des gestes de plus.
	Read   int `json:"read"`
	Copies int `json:"copies"`
	// Gated : DÉPRÉCIÉ, toujours zéro. Les gestes retenus par la porte de cadence, retirée : le champ reste au document
	// pour les lecteurs de la v1.6.x.
	Gated int `json:"gated"`
	// WithoutPlayer : gestes dont le message ne porte pas d index de joueur — écartés.
	WithoutPlayer int `json:"withoutPlayer"`
	// BeforeOrigin et AfterEnd : gestes hors de l axe de frames du match — écartés.
	BeforeOrigin int `json:"beforeOrigin"`
	AfterEnd     int `json:"afterEnd"`
	// Published : les gestes publiés.
	Published int `json:"published"`
	// Reassigned : parmi `published`, les gestes dont l auteur est l occupant de la piste que désigne l unité de l en-tête, et dont
	// l index de roster diffère de l index que le message écrit. Absent à zéro.
	Reassigned int `json:"reassigned,omitempty"`
}

// GestureInput est ce que la marche des trames donne au calque : les gestes lus et ce que leur canal a vu.
type GestureInput struct {
	Reads []types.GestureRead
	Stats types.GestureStats
}

// millisecondes rend l instant `ts` (microsecondes du film) en millisecondes depuis l origine de l axe ;
// `ts` n est pas avant l origine (la frame de l action l a vérifié).
func (axe axeDeFrames) millisecondes(ts uint64) int {
	return int((ts - axe.origin) / microsecondesParMilliseconde) //nolint:gosec // horloge du film
}

// nomDuGeste rend l identifiant publié d un geste, ou faux pour une valeur que le canal ne rend pas.
func nomDuGeste(k types.GestureKind) (string, bool) {
	switch k {
	case types.GestureMelee:
		return GestureKindMelee, true
	case types.GestureThrowStart:
		return GestureKindThrowStart, true
	}
	return "", false
}

// buildGestures pose les gestes lus sur l axe de frames.
func buildGestures(in GestureInput, axe axeDeFrames, auteur auteurParUnite) ([]Gesture, GestureCoverage) {
	st := in.Stats
	cov := GestureCoverage{Frames: st.Frames, ClosedFrames: st.Closed, StoppedFrames: st.Stopped,
		Read:   st.Melee.Messages + st.Melee.Copies + st.Throw.Messages + st.Throw.Copies,
		Copies: st.Melee.Copies + st.Throw.Copies}
	var out []Gesture
	for _, g := range in.Reads {
		nom, connu := nomDuGeste(g.Kind)
		switch {
		case !connu:
			continue
		case g.Player == types.GestureNoPlayer:
			cov.WithoutPlayer++
			continue
		}
		t, refus := frameDeLAction(g.TimestampUS, axe)
		switch refus {
		case refusAucun:
			place, change := placeParUnite(int(g.Player), g.Unit, g.HasUnit, t, auteur)
			if change {
				cov.Reassigned++
			}
			out = append(out, Gesture{T: t, Ms: axe.millisecondes(g.TimestampUS), Place: place, Kind: nom})
		case refusAvantOrigine, refusSansOrigine:
			cov.BeforeOrigin++
		case refusApresFin:
			cov.AfterEnd++
		}
	}
	cov.Published = len(out)
	slices.SortStableFunc(out, func(a, b Gesture) int {
		return cmp.Or(cmp.Compare(a.T, b.T), cmp.Compare(a.Ms, b.Ms), cmp.Compare(a.Place, b.Place), cmp.Compare(a.Kind, b.Kind))
	})
	return out, cov
}

// poserLesGestes publie le calque : seulement quand la marche des trames a lu au moins une trame.
func (a *assemblage) poserLesGestes() {
	if a.opt.Gestures.Stats.Frames == 0 {
		return
	}
	gestes, cov := buildGestures(a.opt.Gestures, axeDeFrames{a.origin, a.step, a.doc.FrameCount}, auteurDeLUnite(a.doc.Tracks, a.doc.Roster))
	a.doc.Gestures = gestes
	a.doc.Coverage.Gestures = &cov
	slog.InfoContext(a.ctx, "replay: gestures", "lus", cov.Read, "copies", cov.Copies, "sansJoueur", cov.WithoutPlayer,
		"avantOrigine", cov.BeforeOrigin, "apresFin", cov.AfterEnd, "publies", cov.Published, "reaffectes", cov.Reassigned,
		"tramesArretees", cov.StoppedFrames, "trames", cov.Frames)
}

// auteurParUnite rend l index de roster de l humain qui fait un geste depuis l unité `unite` à la frame `t`, et vrai quand
// une piste humaine tient cette unité à cette frame et que le roster la nomme.
type auteurParUnite func(unite uint16, t int) (int, bool)

// placeParUnite rend la place de l auteur d un message de la vue A à la frame `t` : l index de roster de l occupant de la piste que
// désigne l unité de l en-tête, quand le message en porte une et qu une piste humaine la tient, sinon l index que le message écrit
// (`place`). Le second résultat dit que l unité a corrigé l index du message. Même règle pour les gestes et les rechargements.
func placeParUnite(place int, unite uint16, aUnite bool, t int, auteur auteurParUnite) (int, bool) {
	if !aUnite {
		return place, false
	}
	p, ok := auteur(unite, t)
	if !ok {
		return place, false
	}
	return p, p != place
}

// auteurDeLUnite résout l auteur d un geste comme la victime d une touche : la piste dont le slot est l unité plus
// [decalageDesSlotsDUnite] et qui couvre la frame (une image de grâce après sa fin) donne le xuid, et le roster donne son
// index. Une piste de bot, une unité sans piste ou un xuid hors roster ne donnent rien : l index du message reste, on
// n attribue pas un geste de bot.
func auteurDeLUnite(tracks []Track, roster []RosterEntry) auteurParUnite {
	index := map[string]int{}
	for _, e := range roster {
		if e.XUID != "" && !e.Bot {
			if _, deja := index[e.XUID]; !deja {
				index[e.XUID] = e.FilmIndex
			}
		}
	}
	return func(unite uint16, t int) (int, bool) {
		for i := range tracks {
			tr := &tracks[i]
			if tr.Slot != uint32(unite)+decalageDesSlotsDUnite || t < tr.StartFrame || (tr.EndFrame != 0 && t > tr.EndFrame+1) {
				continue
			}
			if p, ok := index[tr.XUID]; ok && tr.XUID != "" {
				return p, true
			}
		}
		return 0, false
	}
}
