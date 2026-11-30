package replay

// zone_lettres_lecture.go — LA LECTURE DES MARQUEURS D ECRAN DES ZONES, ET LE BRANCHEMENT DU CONTROLE DE LA LETTRE.
//
// # D OU VIENT CHAQUE FAIT
//
// La marche des trames lit les groupes d etats visuels des marqueurs ([grammar.MarqueursLus], canal
// `canal_des_etats_de_marqueur.go`) ; ce fichier les replie en etats (le calque [ZoneMarker]) et confronte la
// lettre de chaque marqueur au rang de lettre publie ([zone_lettres_controle.go]).
//
// La lecture des groupes suit libfilmshell (OpenSpartan, MIT : `src/navpoint.rs` et `src/zones.rs`) : le PREMIER
// groupe du marqueur porte l equipe qui tient l objet (sa premiere clause d equipe) ; le groupe `has_progress` celle
// qui capture, et pour etat `contested` tant que la zone est disputee ; le groupe `control_point` a pour etat la
// lettre, l identifiant de chaine (murmur3) de `a`, `b`, `c`... Les noms sont ceux du jeu ; leurs identifiants se
// calculent ([chattername.Hash]) et un test les confronte aux constantes de libfilmshell.
//
// # LES GROUPES SE LISENT PAR LEUR NOM
//
// `i21` et `i22` s echangent d un marqueur a l autre : un groupe se reconnait a son nom, jamais a sa place. Seul le
// premier groupe se lit par sa place, comme dans le jeu.

import (
	"cmp"
	"context"
	"log/slog"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/chattername"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Les identifiants de chaine que la lecture reconnait (murmur3 du nom, graine zero).
var (
	zoneMarkerNameControlPoint = chattername.Hash("control_point")
	zoneMarkerNameHasProgress  = chattername.Hash("has_progress")
	zoneMarkerStateContested   = chattername.Hash("contested")
)

// zoneMarkerLetterCount est le nombre de lettres que l etat d un groupe `control_point` peut designer : `a` a `z`.
const zoneMarkerLetterCount = 26

// zoneMarkerLetterOf rend le rang de la lettre (0 = A) dont l etat est l identifiant de chaine, -1 si l etat n est
// la lettre d aucune de `a` a `z`.
func zoneMarkerLetterOf(state uint32) int {
	for i := range zoneMarkerLetterCount {
		if chattername.Hash(string(rune('a'+i))) == state {
			return i
		}
	}
	return -1
}

// decodeFilmZoneMarkers rend les groupes d etats des marqueurs lus par la marche des trames, sur les seuls films
// dont l appelant a fourni un catalogue de zones (meme garde que `ZoneReads`). Une marche qui a echoue ne rend rien :
// les zones sortent sans marqueurs, jamais avec des marqueurs devines.
func decodeFilmZoneMarkers(ctx context.Context, matchID string, m grammar.MarqueursLus, err error,
	garde bool) grammar.MarqueursLus {
	if !garde {
		return grammar.MarqueursLus{}
	}
	if err != nil {
		slog.InfoContext(ctx, "rejeu : marche des trames illisible — zones sans marqueurs d ecran",
			"err", err, "match_id", matchID)
		return grammar.MarqueursLus{}
	}
	slog.InfoContext(ctx, "rejeu : marqueurs d ecran lus par la marche",
		"match_id", matchID, "trames", m.Stats.Trames, "tramesNonLues", m.Stats.TramesNonLues,
		"records", m.Stats.Records, "lectures", len(m.Lectures))
	return m
}

// zoneMarkerTrack est ce que le film dit d UN marqueur : ses lectures, dans l ordre du flux. Un slot recycle est un
// autre marqueur : la cle est le couple (slot, generation).
type zoneMarkerTrack struct {
	slot  uint32
	gen   uint8
	reads []grammar.EtatDeMarqueurLu
}

// letter rend le rang de la lettre du marqueur : celle de son premier groupe `control_point` lisible, -1 sans.
func (t *zoneMarkerTrack) letter() int {
	for _, r := range t.reads {
		if r.Name == zoneMarkerNameControlPoint {
			if l := zoneMarkerLetterOf(r.State); l >= 0 {
				return l
			}
		}
	}
	return -1
}

// capturable dit que le marqueur porte un groupe de capture ou une lettre : c est un marqueur de zone.
func (t *zoneMarkerTrack) capturable() bool {
	for _, r := range t.reads {
		if r.Name == zoneMarkerNameControlPoint || r.Name == zoneMarkerNameHasProgress {
			return true
		}
	}
	return false
}

// zoneMarkerTracks range les lectures par marqueur, dans l ordre de leur premiere lecture puis du slot : la sortie ne
// depend pas de l ordre d iteration d une table.
func zoneMarkerTracks(reads []grammar.EtatDeMarqueurLu) []*zoneMarkerTrack {
	type cle struct {
		slot uint32
		gen  uint8
	}
	idx := map[cle]*zoneMarkerTrack{}
	var out []*zoneMarkerTrack
	for _, r := range reads {
		k := cle{r.Slot, r.Gen}
		t, ok := idx[k]
		if !ok {
			t = &zoneMarkerTrack{slot: r.Slot, gen: r.Gen}
			idx[k] = t
			out = append(out, t)
		}
		t.reads = append(t.reads, r)
	}
	for _, t := range out {
		slices.SortStableFunc(t.reads, func(a, b grammar.EtatDeMarqueurLu) int {
			return cmp.Compare(a.TimestampUS, b.TimestampUS)
		})
	}
	slices.SortStableFunc(out, func(a, b *zoneMarkerTrack) int {
		return cmp.Or(cmp.Compare(a.reads[0].TimestampUS, b.reads[0].TimestampUS), cmp.Compare(a.slot, b.slot),
			cmp.Compare(a.gen, b.gen))
	})
	return out
}

// teamPtr rend l equipe d un groupe, nil quand le jeu de filtres n en designe aucune.
func teamPtr(t grammar.EquipeDeFiltre) *int {
	if t == grammar.AucuneEquipeDeFiltre {
		return nil
	}
	v := int(t)
	return &v
}

// zoneMarkerStates replie les lectures d un marqueur en etats : un par instant ou ce que le marqueur montre change.
// Les lectures d un meme paquet s appliquent ensemble. Un instant avant l axe publie se ramene a la frame 0, un
// instant apres sa fin est ecarte.
func zoneMarkerStates(reads []grammar.EtatDeMarqueurLu, c zoneCtx) []ZoneMarkerState {
	var out []ZoneMarkerState
	var cur ZoneMarkerState
	for i := 0; i < len(reads); {
		j := i
		for ; j < len(reads) && reads[j].TimestampUS == reads[i].TimestampUS; j++ {
			r := reads[j]
			switch {
			case r.Group == 0:
				cur.Owner = teamPtr(r.Team)
			case r.Name == zoneMarkerNameHasProgress:
				cur.Capturing, cur.Contested = teamPtr(r.Team), r.State == zoneMarkerStateContested
			}
		}
		f, ok := zoneFrameOf(max(reads[i].TimestampUS, c.origin), c)
		i = j
		if !ok {
			continue
		}
		cur.T = f
		if n := len(out); n > 0 && out[n-1].T == f {
			out = out[:n-1]
		}
		if n := len(out); n > 0 && sameMarkerState(out[n-1], cur) {
			continue
		}
		out = append(out, cur)
	}
	return out
}

func sameMarkerState(a, b ZoneMarkerState) bool {
	return a.Contested == b.Contested && equalTeamPtr(a.Owner, b.Owner) && equalTeamPtr(a.Capturing, b.Capturing)
}

func equalTeamPtr(a, b *int) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

// zoneMarkersOf rend les marqueurs de zone publies, les lettres en tete (A, B, C), puis les autres dans l ordre de
// leur premiere lecture. Un marqueur sans etat dans l axe publie n est pas publie.
func zoneMarkersOf(tracks []*zoneMarkerTrack, c zoneCtx) []ZoneMarker {
	var out []ZoneMarker
	for _, t := range tracks {
		if !t.capturable() {
			continue
		}
		st := zoneMarkerStates(t.reads, c)
		if len(st) == 0 {
			continue
		}
		m := ZoneMarker{States: st}
		if l := t.letter(); l >= 0 {
			m.Letter = &l
		}
		out = append(out, m)
	}
	slices.SortStableFunc(out, func(a, b ZoneMarker) int { return cmp.Compare(letterRankOrMax(a), letterRankOrMax(b)) })
	return out
}

func letterRankOrMax(m ZoneMarker) int {
	if m.Letter == nil {
		return zoneMarkerLetterCount
	}
	return *m.Letter
}

// zoneLetterMarkersOf rend, pour le controle de la lettre, les marqueurs a lettre et leurs changements de
// proprietaire en millisecondes depuis l origine de l axe : chaque lecture du premier groupe qui designe un camp
// different du precedent.
func zoneLetterMarkersOf(tracks []*zoneMarkerTrack, c zoneCtx) []ZoneLetterMarker {
	var out []ZoneLetterMarker
	for _, t := range tracks {
		m := ZoneLetterMarker{Letter: t.letter()}
		if m.Letter < 0 {
			continue
		}
		prev := grammar.AucuneEquipeDeFiltre
		for _, r := range t.reads {
			if r.Group != 0 || r.Team == grammar.AucuneEquipeDeFiltre || r.Team == prev {
				continue
			}
			prev = r.Team
			ms := int((int64(r.TimestampUS) - int64(c.origin)) / 1000) //nolint:gosec // horloges du film, loin de 2^63
			m.Changes = append(m.Changes, ZoneLetterChange{TimeMS: ms, Team: int(r.Team)})
		}
		out = append(out, m)
	}
	return out
}

// attachZoneMarkers pose les marqueurs de zone sur le document et verse le controle de la lettre dans la couverture.
// Le controle ne modifie jamais `LetterRank` : il compte.
func attachZoneMarkers(ctx context.Context, doc *ReplayDocument, in ZoneInput, c zoneCtx) {
	if !in.Scanned || doc.Coverage == nil || doc.Coverage.Zones == nil {
		return
	}
	cov := doc.Coverage.Zones
	tracks := zoneMarkerTracks(in.Markers)
	doc.ZoneMarkers = zoneMarkersOf(tracks, c)
	cov.Markers = len(doc.ZoneMarkers)
	ctl := zoneLettersControlOf(zoneLetterMarkersOf(tracks, c), doc.ZoneStates, c.intervalMS)
	cov.LettersRead, cov.LettersAgreed, cov.LettersUnmatched = ctl.Read, ctl.Agreed, ctl.Unmatched
	slog.InfoContext(ctx, "rejeu : marqueurs d ecran des zones", "match_id", doc.MatchID, "lectures", len(in.Markers),
		"marqueurs", len(tracks), "publies", cov.Markers, "lettresLues", cov.LettersRead,
		"lettresAccordees", cov.LettersAgreed, "lettresSansRattachement", cov.LettersUnmatched)
}
