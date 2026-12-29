package replay

// Rattachement des ÉVÉNEMENTS DE TIR (record film type 105) aux trajectoires du rejeu.
//
// L'ÉVÉNEMENT PORTE DÉJÀ SON AUTEUR. Le champ FilmIndex est écrit dans le film ; il n'est ni
// deviné ni voté. Ce fichier ne cherche donc pas QUI a tiré — il cherche OÙ ce joueur se
// trouvait, pour poser le tir sur la carte.
//
// POURQUOI CE N'EST PAS IMMÉDIAT : les positions sont indexées par SLOT de biped, et un slot
// change à chaque réapparition. Rien dans l'événement de tir ne donne le slot. Le pont
// slot -> joueur est construit ailleurs (owners.go, à partir du fil des morts) ; ici on ne fait
// que l'appliquer, en comptant tout ce qu'on écarte.
//
// LE VOTE PAR ÉGALITÉ DES CAPS DE VISÉE A ÉTÉ SUPPRIMÉ le 2026-07-28. Il désignait le tireur en
// comparant la direction du tir aux directions de visée des bipeds — une inférence, lisible dans
// ~44 % des records seulement, et qui contredisait la lecture sur 4 slots. Mesure du retrait :
// 496 -> 475 tirs publiés, et 4 -> 0 désaccords.

import (
	"cmp"
	"math"
	"slices"
	"sort"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// shotPosToleranceUS : écart temporel maximal entre l'événement et l'échantillon de position
// utilisé (les records de position arrivent à ~60 Hz).
const shotPosToleranceUS = 120_000

// slotTrack est l'index temporel des positions d'un slot, pour la recherche par instant.
type slotTrack struct {
	// all est le nuage des positions dont la piste est extraite : PARTAGE, JAMAIS COPIE ni modifie.
	all []grammar.BipedPosition
	// idx range les rangs de `all` qui sont a ce slot, TRIES par TimestampUS (les ex aequo gardent
	// l ordre du film). Un rang tient sur 4 octets : une position, 176.
	idx []int32
}

// n est le nombre de positions de la piste.
func (s slotTrack) n() int { return len(s.idx) }

// pt rend la i-eme position de la piste, dans l ordre des instants.
func (s slotTrack) pt(i int) grammar.BipedPosition { return s.all[s.idx[i]] }

// ts rend l instant de la i-eme position de la piste.
func (s slotTrack) ts(i int) uint64 { return s.all[s.idx[i]].TimestampUS }

// at renvoie l'échantillon le plus proche de tUS et son écart.
func (s slotTrack) at(tUS uint64) (grammar.BipedPosition, uint64) {
	i := sort.Search(s.n(), func(i int) bool { return s.ts(i) >= tUS })
	best, bestD := grammar.BipedPosition{}, uint64(math.MaxUint64)
	for _, j := range []int{i - 1, i} {
		if j < 0 || j >= s.n() {
			continue
		}
		d := absDiffU64(s.ts(j), tUS)
		if d < bestD {
			bestD, best = d, s.pt(j)
		}
	}
	return best, bestD
}

// posee rend la position sur laquelle un tir de l'instant tUS se pose, et dit si elle existe.
func (s slotTrack) posee(tUS uint64) (grammar.BipedPosition, bool) {
	p, _, ok := s.poseeAvecSource(tUS)
	return p, ok
}

// poseeAvecSource est [slotTrack.posee] avec la source de la position : un échantillon à moins de
// [shotPosToleranceUS] ([SourceEchantillon]) ou la position tenue ([SourceTenue]).
//
// UN BIPÈDE N'ÉCRIT SA POSITION QUE LORSQU'ELLE CHANGE : un joueur immobile n'écrit aucun
// enregistrement de position, aussi longtemps qu'il reste là. Un tir tiré à plus de
// [shotPosToleranceUS] de l'échantillon le plus proche n'est donc pas forcément hors fenêtre : si les
// deux échantillons qui encadrent l'instant portent les mêmes quanta, le joueur n'a pas bougé entre
// eux, et le film le dit. On garde la tolérance pour un bipède en mouvement et, au-delà, on pose le
// tir sur la position tenue.
//
// LA FENÊTRE DE 120 MS N'EST PLUS UN REJET. Elle vient du squelette du décodeur, et ses raisons sont
// écrites où elle sert : deux quanta de réplication bornent le bruit d'horloge SANS permettre une
// extrapolation (killpos.go), et le tir d'un joueur en véhicule n'a aucun échantillon de bipède près
// de lui, il doit donc atteindre la porte du véhicule (vehicle_shots.go) au lieu d'être posé sur le
// bipède. Elle décide encore, en premier, quels tirs se posent ici ; ce qu'elle laisse passe à la
// porte du véhicule, puis au remplissage ([remplirLesTirs]), jamais hors du document.
func (s slotTrack) poseeAvecSource(tUS uint64) (grammar.BipedPosition, string, bool) {
	p, d := s.at(tUS)
	if d <= shotPosToleranceUS {
		return p, SourceEchantillon, p.HasWorld
	}
	i := sort.Search(s.n(), func(i int) bool { return s.ts(i) >= tUS })
	if i == 0 || i >= s.n() {
		return grammar.BipedPosition{}, "", false
	}
	avant, apres := s.pt(i-1), s.pt(i)
	if !avant.HasWorld || !apres.HasWorld || avant.Q != apres.Q {
		return grammar.BipedPosition{}, "", false
	}
	return avant, SourceTenue, true
}

// orphanShot est un événement de tir que la porte du BIPÈDE a écarté, avec la cause du rejet.
//
// IL EXISTE PARCE QUE LE REJET N'EST PAS LA FIN DE L'HISTOIRE. Un joueur EMBARQUÉ cesse de
// répliquer la position de son bipède (primitive V1a.4) : ses tirs sortent d'ici sous
// `reasonNoSlot`, non parce que le film ignorerait qui a tiré — l'événement porte son tireur —
// mais parce qu'il n'y a AUCUNE position de bipède à poser sur la carte. La seconde porte, celle
// du VÉHICULE (`vehicle_shots.go`), reprend exactement cette liste et lui donne la position du
// véhicule occupé. LA CAUSE VOYAGE AVEC L'ÉVÉNEMENT : sans elle, la couverture ne saurait pas
// quel compteur décrémenter quand la seconde porte rattache.
type orphanShot struct {
	ev     grammar.FireEvent
	reason rejectReason
	// ambigu : le tir a deja ete compte `position.ambiguous` par la porte du bipede ; le remplissage ne le recompte pas.
	ambigu bool
}

// orphelinsDesTirs est ce que la porte du vehicule recoit de celle du bipede : les orphelins, et le
// viseur des tirs, dont elle partage les lectures i21 et la couverture.
type orphelinsDesTirs struct {
	tirs   []orphanShot
	viseur *viseurDesTirs
}

// buildShots rattache les events de tir aux slots et produit les tirs publiables, AVEC la
// couverture : combien rattachés sur combien disponibles, et pourquoi le reste est écarté.
//
// AUCUN CHEMIN DE REJET N'EST MUET ICI. C'est l'invariant que le test vérifie :
// rattachés + rejetés = disponibles, exactement.
//
// TOUT ENREGISTREMENT DE TIR DEVIENT UN TIR (shots_remplissage.go). Un enregistrement que cette porte
// ne sait pas placer à pied est un ORPHELIN, compté sous sa cause (`noSlot`, `outOfWindow`) jusqu'à ce
// que la porte du véhicule ou le remplissage ([remplirLesTirs]) le place et le passe à `attached`.
// Aucun enregistrement n'est compté perdu sans que quelqu'un le place.
//
// LE SECOND RETOUR est la liste des ORPHELINS, que la porte du véhicule reprend en premier : ceux
// dont la signature est celle d'un tireur embarqué (« sans slot » et « hors fenêtre »). Les AMBIGUS
// n'y sont PAS : l'ambiguïté naît de DEUX slots du même joueur qui répliquent tous deux une position
// à cet instant, donc d'un joueur qui n'est PAS embarqué. Un tir ambigu est posé sur le slot dont
// l'échantillon est le plus proche dans le temps, et marqué (`position.ambiguous`).
//
// LA VISEE de chaque tir pose vient de viseur (cf. shots_visee.go), qui en tient la couverture :
// la porte du vehicule la partage, et cov.Aim pointe la meme.
func buildShots(tracks map[uint32]slotTrack, events []grammar.FireEvent, clock replayClock,
	occ occupantsDesSlots, viseur *viseurDesTirs) ([]Shot, []orphanShot, LayerCoverage) {
	cov := LayerCoverage{Available: len(events), Aim: viseur.cov, Position: &ShotPositionCoverage{}}
	if len(events) == 0 {
		return nil, nil, cov
	}
	pose := poseurDeTirs{origin: clock.origin, step: clock.step, frames: clock.frames, viseur: viseur}
	var out []Shot
	var orphans []orphanShot
	for _, e := range events {
		ambigu := false
		// SANS UNITE, PAS DE TIR (meme regle que le bilan des tirs, `bilan_tirs.go`) : un enregistrement
		// qui ne nomme aucune unite n'est pas publie ; il reste compte, sous `noSlot` et `position.noUnit`.
		if !e.Unit.Present {
			cov.count(reasonNoSlot)
			cov.Position.NoUnit++
			continue
		}
		// LA REFERENCE 0 D ABORD (lot M4b.4) : le record NOMME l unite qui a tire. Quand c est un
		// bipede qui replique une position a l instant, le tir est le sien — sans passer par
		// l index de tireur, qui n est pas le tireur sur toutes les builds (HI_1_4_1 : un champ
		// `d` constant d un tireur a l autre, mesure sur a521164d).
		if s, ok := tirParLUnite(tracks, e, pose); ok {
			cov.count(reasonAttached)
			cov.Position.compter(s.Pos)
			cov.ByUnit++
			if pi, connu := occ.indexA(s.Slot, int64(e.TimestampUS)); connu && e.HasShooter && pi != e.FilmIndex {
				cov.UnitOtherIndex++
			}
			out = append(out, s)
			continue
		}
		slot, reason := slotFor(tracks, occ, e.FilmIndex, e.TimestampUS)
		if reason == reasonAmbiguous {
			// Deux slots du tireur répliquent près de l'instant (défaut de pont, jamais un trajet :
			// vehicle_shots.go). Le tir était écarté ; il prend le slot dont l'échantillon est le plus
			// proche dans le temps, et il est marqué.
			slot = slotLePlusProche(tracks, occ, e.FilmIndex, e.TimestampUS)
			cov.Position.Ambiguous++
			ambigu = true
			reason = reasonAttached
		}
		if reason != reasonAttached {
			cov.count(reason)
			orphans = append(orphans, orphanShot{ev: e, reason: reason, ambigu: ambigu})
			continue
		}
		p, source, ok := tracks[slot].poseeAvecSource(e.TimestampUS)
		if !ok {
			cov.count(reasonOutOfWindow)
			orphans = append(orphans, orphanShot{ev: e, reason: reasonOutOfWindow, ambigu: ambigu})
			continue
		}
		cov.count(reasonAttached)
		s := pose.tir(e, slot, p)
		s.Pos = sourcePubliee(source)
		cov.Position.compter(s.Pos)
		out = append(out, s)
	}
	trierTirs(out)
	return out, orphans, cov
}

// slotLePlusProche rend, parmi les slots que [slotFor] trouve au joueur `pi` à `tUS`, celui dont
// l'échantillon est le plus proche de l'instant ; à égalité, le plus petit.
func slotLePlusProche(tracks map[uint32]slotTrack, occ occupantsDesSlots, pi int, tUS uint64) uint32 {
	best, bestD, trouve := uint32(0), uint64(math.MaxUint64), false
	for slot, tr := range tracks {
		if idx, ok := occ.indexA(slot, int64(tUS)); !ok || idx != pi {
			continue
		}
		_, d := tr.at(tUS)
		if _, tenue := tr.posee(tUS); d > shotPosToleranceUS && !tenue {
			continue
		}
		if !trouve || d < bestD || (d == bestD && slot < best) {
			best, bestD, trouve = slot, d, true
		}
	}
	return best
}

// tirParLUnite pose un tir sur le bipede que sa reference 0 designe, quand ce bipede replique une
// position assez pres de l instant du tir.
func tirParLUnite(tracks map[uint32]slotTrack, e grammar.FireEvent, pose poseurDeTirs) (Shot, bool) {
	if !e.Unit.Present {
		return Shot{}, false
	}
	tr, ok := tracks[e.Unit.Slot]
	if !ok {
		return Shot{}, false
	}
	p, source, posee := tr.poseeAvecSource(e.TimestampUS)
	if !posee {
		return Shot{}, false
	}
	s := pose.tir(e, e.Unit.Slot, p)
	s.Pos = sourcePubliee(source)
	return s, true
}

// poseurDeTirs construit les tirs publies a pied : la grille du document et le viseur.
type poseurDeTirs struct {
	origin, step uint64
	// frames borne la frame d'un tir à la grille du document (zéro : non bornée).
	frames int
	viseur *viseurDesTirs
}

// tir construit le tir publie d un evenement, pose sur le slot et la position donnes, avec la
// visee du tireur a l instant du tir (cf. shots_visee.go).
func (b poseurDeTirs) tir(e grammar.FireEvent, slot uint32, p grammar.BipedPosition) Shot {
	frame, decalage := b.instant(e.TimestampUS)
	s := Shot{
		T:    frame,
		O:    decalage,
		Slot: slot,
		X:    round2(p.X),
		Y:    round2(p.Y),
		tUS:  e.TimestampUS,

		SecondBarrel: e.SecondBarrel,
	}
	b.viseur.viser(&s, e, slot)
	if e.WeaponID != 0 {
		s.Weapon = formatWeaponID(e.WeaponID)
	}
	return s
}

// decalageDansLaFrame rend, en millisecondes entières, l'écart entre l'instant `tUS` et le début de la frame `frame` de la grille (origine
// `origin`, pas `step`) : le reste de la division de l'instant par le pas. Zéro quand la grille n'a pas de pas, quand l'instant précède
// l'origine, ou quand `frame` n'est pas la frame de cet instant (frame bornée à l'axe) : le décalage d'un instant qui n'est pas dans sa
// frame n'aurait pas de sens.
func decalageDansLaFrame(tUS, origin, step uint64, frame int) int {
	if step == 0 || tUS < origin {
		return 0
	}
	delta := tUS - origin
	if uint64(frame) != delta/step { //nolint:gosec // frame positive : bornée à [0, frames[
		return 0
	}
	return int(delta % step / 1000) //nolint:gosec // reste d'une division par le pas : inférieur au pas
}

// indexBySlot regroupe les positions par slot, triées par instant. L index ne COPIE aucune position :
// chaque piste garde les rangs de ses positions dans `pos`, qui doit rester inchangee tant que
// l index sert.
func indexBySlot(pos []grammar.BipedPosition) map[uint32]slotTrack {
	nb := map[uint32]int{}
	for i := range pos {
		nb[pos[i].Slot]++
	}
	// UNE SEULE ALLOCATION de rangs, decoupee par slot : aucune position n est copiee.
	rangs := make([]int32, len(pos))
	out := make(map[uint32]slotTrack, len(nb))
	debut := 0
	for s, n := range nb {
		out[s] = slotTrack{all: pos, idx: rangs[debut : debut : debut+n]}
		debut += n
	}
	for i := range pos {
		t := out[pos[i].Slot]
		t.idx = append(t.idx, int32(i)) //nolint:gosec // un nuage de plus de 2^31 positions ne tient pas en memoire
		out[pos[i].Slot] = t
	}
	parInstant := func(a, b int32) int { return cmp.Compare(pos[a].TimestampUS, pos[b].TimestampUS) }
	for _, t := range out {
		// Les ex aequo (deux positions d un slot au meme horodatage) gardent l ORDRE DU FILM (lot J10.1,
		// 2026-09-27, DT-9) : `at` rend la plus proche, donc l une d elles, et c est elle qu un tir recoit.
		if !slices.IsSortedFunc(t.idx, parInstant) {
			slices.SortStableFunc(t.idx, parInstant)
		}
	}
	return out
}

// La porte de rattachement vit désormais dans coverage.go sous le nom `slotFor`, et elle
// REND SA CAUSE au lieu d'un booléen. L'ancienne `uniqueSlotFor` est supprimée : elle ne
// distinguait pas « slot introuvable » de « slot ambigu », qui désignent pourtant deux
// chantiers opposés, et ses appelants faisaient `continue` sans rien compter.

func absDiffU64(a, b uint64) uint64 {
	if a > b {
		return a - b
	}
	return b - a
}

// formatWeaponID rend l'identifiant 64 bits en hexadécimal : un entier 64 bits ne survit
// pas au `number` de JavaScript (53 bits de mantisse).
func formatWeaponID(id uint64) string {
	const hexDigits = "0123456789ABCDEF"
	buf := make([]byte, 16)
	for i := 15; i >= 0; i-- {
		buf[i] = hexDigits[id&0xF]
		id >>= 4
	}
	return "0x" + string(buf)
}
