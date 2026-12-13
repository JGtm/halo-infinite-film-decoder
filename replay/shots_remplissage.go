package replay

// TOUT ENREGISTREMENT DE TIR D'UN CORPS EST UN TIR.
//
// UN TIR A UNE UNITE, ET CETTE UNITE EST UN CORPS. Un enregistrement qui ne nomme aucune unité n'est pas un
// tir ([buildShots], `position.noUnit`). Un enregistrement dont l'unité n'a aucune piste (objet de classe
// véhicule ou tourelle sans corps publié, ou unité hors table) et que la porte du véhicule n'a pas posé
// n'est pas un tir de joueur : le remplissage ne le publie pas et le compte (`position.notABody`). Une
// unité qui a une piste, même hors de sa vie, reste un tir et suit la suite ci-dessous.
//
// Le calque des tirs sert à une diffusion de tournoi. Exigence de la copie du contributeur : aucune
// condition pour qu'un tir existe, ni vitesse de marche, ni position, ni orientation. Un
// enregistrement de tir nomme son tireur (index, unité), son arme et son instant ; il ne porte pas de
// position, et le film n'écrit celle d'un bipède que lorsqu'elle change. Jusqu'ici, un enregistrement
// n'était publié que si un échantillon de position du tireur tombait à moins de 120 ms (ou, au-delà,
// si les échantillons de part et d'autre étaient égaux), ou si la porte du véhicule le plaçait ; les
// autres étaient écartés (`noSlot`, `ambiguous`, `outOfWindow`, `unpublished`, et `noRide`,
// `ambiguous`, `unplaced` de la porte du véhicule).
//
// LES DEUX PORTES GARDENT LEUR ORDRE, parce que cet ordre est ce que la fenêtre de 120 ms protégeait.
// Un passager cesse de répliquer la position de son bipède : un tir sans échantillon proche peut venir
// d'un véhicule, et le poser sur la trajectoire du bipède (interpolée entre l'endroit où il est monté
// et celui où il est descendu) serait faux quand la porte du véhicule sait le placer. La porte à pied
// ne place donc que ce qui a un échantillon à l'instant, la porte du véhicule place les trajets, et
// CE REMPLISSAGE place tout le reste avec la meilleure source qui subsiste, et dit laquelle :
//
//	interp    entre les deux échantillons du tireur qui encadrent le tir, DANS LA MÊME VIE (une vie
//	          est bornée par ce que le film écrit : une mort, une création de corps, une fin de
//	          manche ; lives.go). Jamais à travers une mort ni une téléportation de réapparition.
//	held      pareil, quand les deux échantillons sont égaux.
//	nearest   le tir est hors de toute vie du slot : le dernier échantillon de la vie d'avant si elle
//	          ne s'est pas finie par une mort, sinon le premier de la vie d'après (le tireur est
//	          apparu et a tiré avant de bouger).
//	last      aucun slot du tireur ne peut le porter : sa dernière position connue, de n'importe
//	          quelle vie, au plus tard au tir (à défaut sa première après).
//	none      rien ne le place : X et Y valent 0, le tir garde son instant, son arme, son slot quand
//	          l'enregistrement en nomme un, et sa visée. LE CLIENT NE DESSINE RIEN À (0, 0) : un tir
//	          sans position reste compté, il ne se dessine pas (le dessin est côté appelant).
//
// L'AMBIGUÏTÉ EST UN DRAPEAU, PAS UN REJET. Deux slots du tireur capables de porter le tir (défaut de
// pont) donnaient `ambiguous` et aucun tir ; le slot le plus proche dans le temps le porte maintenant,
// et `position.ambiguous` le compte. Un tir dont le slot n'a aucune piste publiée est gardé et compté
// sous `position.noTrack`.

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sort"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Les sources de position d'un tir ([Shot.Pos], [ShotPositionCoverage]).
const (
	// SourceEchantillon : un échantillon du tireur à moins de [shotPosToleranceUS]. Publiée absente.
	SourceEchantillon = "sample"
	// SourceTenue : les échantillons de part et d'autre du tir sont égaux ([slotTrack.posee]).
	SourceTenue = "held"
	// SourceInterpolee : interpolée entre les échantillons qui encadrent le tir, dans la même vie.
	SourceInterpolee = "interp"
	// SourceVoisine : l'échantillon le plus proche de la même vie, le tir étant hors de ses échantillons.
	SourceVoisine = "nearest"
	// SourceDerniere : la dernière position connue du tireur, dans une autre vie.
	SourceDerniere = "last"
	// SourceAucune : aucune position.
	SourceAucune = "none"
)

// sourcePubliee rend la forme publiée d'une source : absente pour l'échantillon, cas nominal (la
// forme du document ne change pas pour un tir posé comme avant).
func sourcePubliee(source string) string {
	if source == SourceEchantillon {
		return ""
	}
	return source
}

// ShotPositionCoverage dit d'où vient la position de chaque tir publié. Les sources somment à
// `available` : tout enregistrement de tir est un tir. Ambiguous et NoTrack sont des drapeaux en plus.
type ShotPositionCoverage struct {
	Sample       int `json:"sample"`
	Held         int `json:"held"`
	Vehicle      int `json:"vehicle"`
	Interpolated int `json:"interp"`
	Nearest      int `json:"nearest"`
	LastKnown    int `json:"last"`
	None         int `json:"none"`
	// Ambiguous : tirs dont le tireur avait deux slots capables de les porter ; le plus proche dans
	// le temps l'a porté.
	Ambiguous int `json:"ambiguous"`
	// NoTrack : tirs dont le slot n'a aucune piste publiée (trop courte, ou pas de slot du tout).
	NoTrack int `json:"noTrack"`
	// NoUnit : enregistrements de tir qui ne nomment aucune unite ; NotABody : enregistrements dont l'unite
	// n'est pas un corps publie (aucune piste de son slot : objet de classe vehicule ou tourelle, ou unite
	// hors table) et que la porte du vehicule n'a pas pose. Ni l'un ni l'autre n'est un tir : ils ne sont
	// pas dans `shots[]` ni dans la somme des sources, qui vaut `available` moins ces deux comptes.
	NoUnit   int `json:"noUnit,omitempty"`
	NotABody int `json:"notABody,omitempty"`
}

// compter range un tir sous sa source publiée ([Shot.Pos]). Nil ne compte rien.
func (c *ShotPositionCoverage) compter(pos string) {
	if c == nil {
		return
	}
	switch pos {
	case "", SourceEchantillon:
		c.Sample++
	case SourceTenue:
		c.Held++
	case SourceInterpolee:
		c.Interpolated++
	case SourceVoisine:
		c.Nearest++
	case SourceDerniere:
		c.LastKnown++
	default:
		c.None++
	}
}

// Total rend la somme des sources : le nombre de tirs publiés.
func (c ShotPositionCoverage) Total() int {
	return c.Sample + c.Held + c.Vehicle + c.Interpolated + c.Nearest + c.LastKnown + c.None
}

// instant rend la frame et le décalage en millisecondes d'un instant du film sur la grille du
// document. Un tir antérieur à l'origine tombe sur la frame 0 ; une grille bornée borne la frame, et
// le décalage d'un instant qui n'est pas dans sa frame est nul ([decalageDansLaFrame]).
func (b poseurDeTirs) instant(tUS uint64) (t, o int) {
	if tUS < b.origin || b.step == 0 {
		return 0, 0
	}
	t = int((tUS - b.origin) / b.step)
	if b.frames > 0 && t >= b.frames {
		t = b.frames - 1
	}
	return t, decalageDansLaFrame(tUS, b.origin, b.step, t)
}

// remplissage est ce que le remplissage consulte : les positions par slot, le pont slot -> joueur à
// l'instant, les vies (bornées par ce que le film écrit) et le poseur.
type remplissage struct {
	tracks map[uint32]slotTrack
	occ    occupantsDesSlots
	vies   []lifeSpan
	pose   poseurDeTirs
	// parSlot : les vies de chaque slot, triées par début (construit à la première demande).
	parSlot map[uint32][]lifeSpan
	// creations : les créations de corps lues du film ; fenetres : les pistes publiées (début, fin).
	creations        []grammar.BipedCreation
	creationsParSlot map[uint32][]grammar.BipedCreation
	fenetres         []Track
}

// remplirLesTirs publie, dans `doc.Shots`, chaque orphelin que les deux portes ont laissé, et met la
// couverture à jour : chaque orphelin quitte son compteur de rejet pour `attached`.
func remplirLesTirs(ctx context.Context, doc *ReplayDocument, restants []orphanShot, r remplissage) {
	r.fenetres = doc.Tracks
	if r.pose.viseur == nil {
		r.pose.viseur = nouveauViseur(nil, nil, nil)
	}
	var cov *LayerCoverage
	if doc.Coverage != nil {
		cov = &doc.Coverage.Shots
	}
	pasUnCorps := 0
	for _, o := range restants {
		if !r.uniteEstUnCorps(o.ev) && !r.designeUneViePubliee(o.ev) {
			// Compte, jamais avale : l'enregistrement reste sous sa cause de rejet (`noSlot`, `outOfWindow`).
			pasUnCorps++
			compterUnTirSansCorps(cov, o)
			continue
		}
		s, ambigu := r.placer(o.ev)
		doc.Shots = append(doc.Shots, s)
		if cov == nil {
			continue
		}
		vehicleShotMove(cov, o.reason, true)
		cov.Position.compter(s.Pos)
		if ambigu && !o.ambigu && cov.Position != nil {
			cov.Position.Ambiguous++
		}
	}
	trierTirsParInstant(doc.Shots)
	declarerLesReplisDesTirs(r.pose.viseur.fb, doc)
	conclureLaCouvertureDesTirs(ctx, doc, cov, len(restants), pasUnCorps)
}

// compterUnTirSansCorps retire l'orphelin `o` de la position publiée : il compte comme « pas un corps » et,
// n'étant pas publié, ne compte plus comme ambigu. Sans effet quand la couverture (ou sa position) manque.
func compterUnTirSansCorps(cov *LayerCoverage, o orphanShot) {
	if cov == nil || cov.Position == nil {
		return
	}
	cov.Position.NotABody++
	if o.ambigu {
		cov.Position.Ambiguous--
	}
}

// conclureLaCouvertureDesTirs recompte les tirs sans piste de `doc.Shots`, pose le verdict de la couche et
// journalise le remplissage de `restants` orphelins dont `pasUnCorps` n'ont pas été publiés. Sans effet quand
// `cov` est nil (document sans couverture).
func conclureLaCouvertureDesTirs(ctx context.Context, doc *ReplayDocument, cov *LayerCoverage, restants, pasUnCorps int) {
	if cov == nil {
		return
	}
	if cov.Position != nil {
		published := publishedSlots(doc.Tracks)
		cov.Position.NoTrack = 0
		for _, s := range doc.Shots {
			if !published[s.Slot] {
				cov.Position.NoTrack++
			}
		}
	}
	if doc.Coverage.Verdict != nil {
		doc.Coverage.Verdict["shots"] = verdictOf(*cov)
	}
	if restants > 0 {
		attrs := []any{"remplis", restants - pasUnCorps, "pasUnCorps", pasUnCorps, "disponibles", cov.Available}
		if p := cov.Position; p != nil {
			attrs = append(attrs, "interp", p.Interpolated, "nearest", p.Nearest, "last", p.LastKnown,
				"none", p.None, "ambiguous", p.Ambiguous, "noTrack", p.NoTrack)
		}
		slog.InfoContext(ctx, "replay: tirs places par le remplissage", attrs...)
	}
}

// trierTirsParInstant range les tirs par frame puis par décalage dans la frame, les ex aequo restants
// dans l'ordre où les portes les ont publiés (tri stable).
func trierTirsParInstant(tirs []Shot) {
	slices.SortStableFunc(tirs, func(a, b Shot) int {
		return cmp.Or(cmp.Compare(a.T, b.T), cmp.Compare(a.O, b.O))
	})
}

// candidatDeTir est un slot du tireur capable de porter un tir, avec la position qu'il lui donne.
type candidatDeTir struct {
	slot   uint32
	p      grammar.BipedPosition
	source string
	ecart  uint64
}

// placer pose UN orphelin : le slot de son unité, puis les slots de son tireur à l'instant, puis sa
// dernière position connue, puis rien. Le second retour dit que plusieurs slots du tireur pouvaient
// le porter.
func (r *remplissage) placer(e grammar.FireEvent) (Shot, bool) {
	t := e.TimestampUS
	if e.Unit.Present {
		if p, source, ok := r.corpsDeLaCreation(e); ok {
			return r.tir(e, e.Unit.Slot, p, source), false
		}
		if p, source, ok := r.dansUneVie(e.Unit.Slot, t); ok {
			return r.tir(e, e.Unit.Slot, p, source), false
		}
	}
	if c, plusieurs, ok := r.parLaVieDuJoueur(e); ok {
		return r.tir(e, c.slot, c.p, c.source), plusieurs
	}
	// L'index du tireur tel que la porte à pied le lit ([slotFor]) : -1 quand l'enregistrement n'en a
	// pas, ou quand l'index n'est pas la place dans ce film (sansIndexDeTireur).
	pi := max(e.FilmIndex, -1)
	var slots []uint32
	if pi >= 0 {
		slots = r.occ.slotsDe(pi, int64(t)) //nolint:gosec // horloge du film, bien sous 2^63
	}
	if s, plusieurs, ok := r.parLesSlotsDuTireur(e, slots); ok {
		return s, plusieurs
	}
	if pi >= 0 {
		if slot, p, ok := r.derniereConnue(pi, t); ok {
			return r.tir(e, slot, p, SourceDerniere), false
		}
	}
	return r.tirSansPosition(e, slots), false
}

// parLesSlotsDuTireur pose le tir `e` sur celui des `slots` du tireur (hors le slot de l'unité du tir) qui a une
// position dans une vie à l'instant : une position ENTRE deux échantillons bat une position voisine, puis la
// plus proche dans le temps, puis le plus petit slot (slotsDe les rend triés). Le second retour dit que
// plusieurs slots pouvaient le porter ; le dernier, qu'aucun n'a de position.
func (r *remplissage) parLesSlotsDuTireur(e grammar.FireEvent, slots []uint32) (Shot, bool, bool) {
	t := e.TimestampUS
	var cands []candidatDeTir
	for _, slot := range slots {
		if e.Unit.Present && slot == e.Unit.Slot {
			continue
		}
		if p, source, ok := r.dansUneVie(slot, t); ok {
			cands = append(cands, candidatDeTir{slot: slot, p: p, source: source, ecart: absDiffU64(p.TimestampUS, t)})
		}
	}
	if len(cands) == 0 {
		return Shot{}, false, false
	}
	rang := func(s string) int {
		if s == SourceVoisine {
			return 1
		}
		return 0
	}
	best := slices.MinFunc(cands, func(a, b candidatDeTir) int {
		return cmp.Or(cmp.Compare(rang(a.source), rang(b.source)), cmp.Compare(a.ecart, b.ecart),
			cmp.Compare(a.slot, b.slot))
	})
	return r.tir(e, best.slot, best.p, best.source), len(cands) > 1, true
}

// tirSansPosition pose le tir `e` sans position (`SourceAucune`), sur le slot de son unité, à défaut sur le
// premier de `slots`, à défaut sur le slot 0.
func (r *remplissage) tirSansPosition(e grammar.FireEvent, slots []uint32) Shot {
	slot := uint32(0)
	switch {
	case e.Unit.Present:
		slot = e.Unit.Slot
	case len(slots) > 0:
		slot = slots[0]
	}
	s := r.pose.tir(e, slot, grammar.BipedPosition{})
	s.X, s.Y, s.Pos = 0, 0, SourceAucune
	return s
}

// tir construit le tir publié sur `slot` à la position `p`, avec sa source.
func (r *remplissage) tir(e grammar.FireEvent, slot uint32, p grammar.BipedPosition, source string) Shot {
	s := r.pose.tir(e, slot, p)
	s.Pos = sourcePubliee(source)
	return s
}

// viesDe rend les vies du slot, triées par début. Sans vie connue (aucune vie au registre pour ce
// slot), la piste entière est une seule vie, qu'aucune mort ne ferme.
func (r *remplissage) viesDe(slot uint32) []lifeSpan {
	if r.parSlot == nil {
		r.parSlot = map[uint32][]lifeSpan{}
		for _, l := range r.vies {
			r.parSlot[l.slot] = append(r.parSlot[l.slot], l)
		}
		for s, ls := range r.parSlot {
			slices.SortStableFunc(ls, func(a, b lifeSpan) int { return cmp.Compare(a.from, b.from) })
			r.parSlot[s] = ls
		}
	}
	if ls := r.parSlot[slot]; len(ls) > 0 {
		return ls
	}
	tr := r.tracks[slot]
	if tr.n() == 0 {
		return nil
	}
	return []lifeSpan{{slot: slot, from: int64(tr.ts(0)), //nolint:gosec // horloge du film
		to: int64(tr.ts(tr.n() - 1))}} //nolint:gosec // horloge du film
}

// dansUneVie pose l'instant `tUS` sur les échantillons du slot, sans jamais franchir une mort ni une
// réapparition : entre les deux échantillons de la vie qui couvre l'instant, sinon sur l'échantillon
// voisin de la vie que l'instant prolonge.
func (r *remplissage) dansUneVie(slot uint32, tUS uint64) (grammar.BipedPosition, string, bool) {
	tr := r.tracks[slot]
	if tr.n() == 0 {
		return grammar.BipedPosition{}, "", false
	}
	t := int64(tUS) //nolint:gosec // horloge du film
	vies := r.viesDe(slot)
	var avant, apres *lifeSpan
	for i := range vies {
		l := &vies[i]
		switch {
		case l.from <= t && t <= l.to:
			return entreLesEchantillons(tr, *l, tUS)
		case l.to < t:
			avant = l
		case l.from > t && apres == nil:
			apres = l
		}
	}
	// L'instant est hors de toute vie du slot. La vie d'avant le porte si elle ne finit pas sur une
	// mort (le corps est encore là, immobile) ; la vie d'après le porte si celle d'avant est morte ou
	// absente (le joueur est réapparu et a tiré avant de bouger). Entre deux vies vivantes (un slot
	// recyclé), la plus proche dans le temps.
	switch {
	case avant != nil && avant.cause != CauseVieMort && (apres == nil || t-avant.to <= apres.from-t):
		return echantillonA(tr, uint64(avant.to)) //nolint:gosec // horloge du film
	case apres != nil:
		return echantillonA(tr, uint64(apres.from)) //nolint:gosec // horloge du film
	}
	return grammar.BipedPosition{}, "", false
}

// entreLesEchantillons interpole, dans la vie `l`, entre les deux échantillons du slot qui encadrent
// `tUS` : tenue quand ils sont égaux, interpolée sinon. Un échantillon sans coordonnées monde ne
// compte pas.
func entreLesEchantillons(tr slotTrack, l lifeSpan, tUS uint64) (grammar.BipedPosition, string, bool) {
	i := sort.Search(tr.n(), func(i int) bool { return tr.ts(i) >= tUS })
	var a, b *grammar.BipedPosition
	for j := i - 1; j >= 0 && int64(tr.ts(j)) >= l.from; j-- { //nolint:gosec // horloge du film
		if p := tr.pt(j); p.HasWorld {
			a = &p
			break
		}
	}
	for j := i; j < tr.n() && int64(tr.ts(j)) <= l.to; j++ { //nolint:gosec // horloge du film
		if p := tr.pt(j); p.HasWorld {
			b = &p
			break
		}
	}
	switch {
	case a == nil && b == nil:
		return grammar.BipedPosition{}, "", false
	case a == nil:
		return *b, SourceVoisine, true
	case b == nil:
		return *a, SourceVoisine, true
	case a.Q == b.Q || a.TimestampUS == b.TimestampUS:
		return *a, SourceTenue, true
	}
	f := float32(float64(tUS-a.TimestampUS) / float64(b.TimestampUS-a.TimestampUS))
	p := *a
	p.TimestampUS = tUS
	p.X, p.Y, p.Z = a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f, a.Z+(b.Z-a.Z)*f
	return p, SourceInterpolee, true
}

// echantillonA rend l'échantillon du slot à l'instant `tUS` (la borne d'une vie), le plus proche qui
// porte des coordonnées monde.
func echantillonA(tr slotTrack, tUS uint64) (grammar.BipedPosition, string, bool) {
	p, _ := tr.at(tUS)
	if !p.HasWorld {
		return grammar.BipedPosition{}, "", false
	}
	return p, SourceVoisine, true
}

// derniereConnue rend la dernière position connue du joueur `pi` au plus tard à `tUS`, sur n'importe
// laquelle de ses vies ; à défaut sa première après. Le joueur d'une vie est celui qui tient son slot
// à son début.
func (r *remplissage) derniereConnue(pi int, tUS uint64) (uint32, grammar.BipedPosition, bool) {
	avant, apres := r.viesVoisinesDuJoueur(pi, int64(tUS)) //nolint:gosec // horloge du film
	for _, l := range []*lifeSpan{avant, apres} {
		if l == nil {
			continue
		}
		borne := l.to
		if l == apres {
			borne = l.from
		}
		if p, _, ok := echantillonA(r.tracks[l.slot], uint64(borne)); ok { //nolint:gosec // horloge du film
			return l.slot, p, true
		}
	}
	return 0, grammar.BipedPosition{}, false
}

// viesVoisinesDuJoueur rend, parmi les vies que le joueur `pi` tient, celle qui finit le plus tard au plus
// tard à `t` (avant) et celle qui commence le plus tôt après `t` (apres) ; nil quand il n'y en a pas. Les slots
// se parcourent dans l'ordre pour que l'égalité se tranche toujours pareil.
func (r *remplissage) viesVoisinesDuJoueur(pi int, t int64) (avant, apres *lifeSpan) {
	slots := make([]uint32, 0, len(r.tracks))
	for s := range r.tracks {
		slots = append(slots, s)
	}
	slices.Sort(slots) // l'ordre des maps ne décide rien
	for _, s := range slots {
		vies := r.viesDe(s)
		for i := range vies {
			l := &vies[i]
			if idx, ok := r.occ.indexA(s, l.from); !ok || idx != pi {
				continue
			}
			if l.to <= t && (avant == nil || l.to > avant.to) {
				avant = l
			}
			if l.from > t && (apres == nil || l.from < apres.from) {
				apres = l
			}
		}
	}
	return avant, apres
}
