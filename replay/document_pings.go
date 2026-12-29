package replay

// document_pings.go — LES PINGS, PUBLIÉS BRUTS : le message `PlayerCalloutRequest` (genre 120 de la vue A) et
// les ping lus dans les événements de jeu (genre 82), projetés sur l'axe de frames comme document_knockbacks.go
// projette les poussées : rien avant l'origine, tout le reste publié.
//
// CE QUE ÇA NE DÉCIDE PAS (voir types.PlayerCallout et lecture.MessagePlayerCallout) : lequel des trois
// handles du message est le pingeur, lequel est la cible marquée, ce qu'encode R5, ce que nomment les deux
// listes. Ce fichier ne relabelise JAMAIS Ref0/Ref1/Ref2 en « pinger » ou « target » et ne résout AUCUNE
// référence vers une Track publiée : le domaine des trois handles (8, 8, 7) n'est pas prouvé être celui des
// slots de bipède que Track.Slot nomme. L'auteur d'un ping n'est donc pas tranché ; un ping lu dans ses
// événements de jeu porte l'index de participant de son pingeur (`pinger`, la même clé que `roster[].filmIndex`).

import (
	"context"
	"log/slog"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Ping est UN ping, sur l'axe de frames du document.
type Ping struct {
	// T est l'index de frame du paquet qui écrit le message, sur le même axe que Point.T.
	T int `json:"t"`
	// R5 est le champ `R(5)` brut lu en tête de charge, 0-31. Signification NON ÉTABLIE : publié tel que lu.
	R5 uint8 `json:"r5"`
	// X, Y, Z est la position du ping déquantifiée, repère monde ; absente si le film ne l'a pas écrite
	// (`coverage.pings` le compte).
	X *float32 `json:"x,omitempty"`
	Y *float32 `json:"y,omitempty"`
	Z *float32 `json:"z,omitempty"`
	// Ref0, Ref1, Ref2 sont les trois références de message, DANS L'ORDRE LU par le film (domaines 8, 8, 7) ;
	// absentes quand le message ne les transmet pas. AUCUNE N'EST NOMMÉE « pinger » ou « target ».
	Ref0 *PingRef `json:"ref0,omitempty"`
	Ref1 *PingRef `json:"ref1,omitempty"`
	Ref2 *PingRef `json:"ref2,omitempty"`
	// List1 est la première liste comptée (catégorie 1, sonde) ; List2 la seconde (catégorie 0). Ce qu'elles
	// nomment n'est pas établi.
	List1 []PingRef `json:"list1,omitempty"`
	List2 []PingRef `json:"list2,omitempty"`

	// Un ping lu dans ses événements de jeu (grammar/pings.go) porte `event`, `pinger` (l'index de participant
	// du pingeur, `roster[].filmIndex`), `location` (l'identifiant de chaîne du lieu), `text` (l'identifiant
	// brut du texte), `enemy` pour les deux lignes d'ennemi et `kind` (le sous-type 4 brut : le nombre
	// d'ennemis de la ligne qui en compte plusieurs, voir [Ping.EnemyCount]). X, Y, Z sont le point visé de son
	// marqueur.
	Event    bool    `json:"event,omitempty"`
	Pinger   *int    `json:"pinger,omitempty"`
	Enemy    bool    `json:"enemy,omitempty"`
	Kind     *uint64 `json:"kind,omitempty"`
	Location *uint32 `json:"location,omitempty"`
	Text     uint32  `json:"text,omitempty"`
}

// participantsDUnFil borne le nombre d'ennemis qu'une ligne peut annoncer : les participants du fil des événements.
const participantsDUnFil = 32

// EnemyCount rend le nombre d'ennemis que la ligne d'un ping annonce, d'après son texte : 1 pour un ennemi, le
// sous-type 4 pour plusieurs (2 quand il n'est pas lu ou pas plausible), 0 pour un lieu ou un message brut.
func (p Ping) EnemyCount() int {
	switch p.Text {
	case types.PingTextEnemy:
		return 1
	case types.PingTextEnemies:
		if p.Kind != nil && *p.Kind >= 2 && *p.Kind <= participantsDUnFil {
			return int(*p.Kind) //nolint:gosec // borné ci-dessus
		}
		return 2
	}
	return 0
}

// PingRef est une référence d'entité brute portée par un ping : son index à largeur variable et sa
// génération (2 bits), NON déquantifiés, sans base, exactement ce que le flux porte. Son domaine (donc ce
// qu'elle désigne) n'est pas établi ; ce n'est PAS nécessairement un slot de Track.
type PingRef struct {
	Index uint64 `json:"index"`
	Gen   uint64 `json:"gen"`
}

// PingCoverage dit ce que le calque a lu et combien de pings portent chaque champ optionnel.
//
// L'IDENTITÉ : read = published + beforeOrigin.
type PingCoverage struct {
	// Read : les pings lus dans les vues A du film (genre 120 et événements de jeu).
	Read int `json:"read"`
	// Published : les pings publiés dans le document.
	Published int `json:"published"`
	// BeforeOrigin : pings antérieurs à la première frame, écartés.
	BeforeOrigin int `json:"beforeOrigin"`
	// WithPosition, WithRef0, WithRef1, WithRef2 : parmi les publiés, combien portent chaque champ optionnel.
	WithPosition int `json:"withPosition"`
	WithRef0     int `json:"withRef0"`
	WithRef1     int `json:"withRef1"`
	WithRef2     int `json:"withRef2"`
	// FromEvents : parmi les publiés, les pings lus dans leurs événements de jeu.
	FromEvents int `json:"fromEvents"`
}

// buildPings projette les pings lus sur l'axe de frames : rien avant l'origine, tout le reste publié SANS
// SEUIL (aucune des trois références ni des deux listes n'est requise) ; c'est à l'appelant de décider ce
// qu'il fait d'un ping incomplet, jamais à ce calque de le filtrer en silence.
func buildPings(pings []types.PlayerCallout, origin, step uint64) ([]Ping, PingCoverage) {
	cov := PingCoverage{Read: len(pings)}
	if len(pings) == 0 || step == 0 {
		return nil, cov
	}
	out := make([]Ping, 0, len(pings))
	for _, p := range pings {
		if p.TimestampUS < origin {
			cov.BeforeOrigin++
			continue
		}
		pg := Ping{T: int((p.TimestampUS - origin) / step), R5: p.R5}
		if p.HasPosition {
			pg.X, pg.Y, pg.Z = coordPtr(p.X), coordPtr(p.Y), coordPtr(p.Z)
			cov.WithPosition++
		}
		pg.Ref0, pg.Ref1, pg.Ref2 = pingRef(p.HasRef0, p.Ref0, &cov.WithRef0), pingRef(p.HasRef1, p.Ref1, &cov.WithRef1),
			pingRef(p.HasRef2, p.Ref2, &cov.WithRef2)
		pg.List1, pg.List2 = pingRefsPubliques(p.List1), pingRefsPubliques(p.List2)
		if p.FromEvent {
			pinger := p.Pinger
			pg.Event, pg.Pinger, pg.Enemy, pg.Text = true, &pinger, p.Enemy, p.Text
			if p.HasKind {
				kind := p.Kind
				pg.Kind = &kind
			}
			if p.HasLocation {
				loc := p.Location
				pg.Location = &loc
			}
			cov.FromEvents++
		}
		out = append(out, pg)
		cov.Published++
	}
	if len(out) == 0 {
		return nil, cov
	}
	return out, cov
}

// pingRef rend la référence publiée d'un ping, et compte celles qui sont portées ; nil quand le message ne la transmet pas.
func pingRef(has bool, k types.LifeKey, n *int) *PingRef {
	if !has {
		return nil
	}
	*n++
	return &PingRef{Index: uint64(k.Slot), Gen: uint64(k.Gen)}
}

// pingRefsPubliques traduit les entrées de liste du décodeur (types.CalloutRef) en leur forme de contrat
// (PingRef) ; nil reste nil.
func pingRefsPubliques(in []types.CalloutRef) []PingRef {
	if len(in) == 0 {
		return nil
	}
	out := make([]PingRef, len(in))
	for i, r := range in {
		out[i] = PingRef{Index: r.Index, Gen: r.Gen}
	}
	return out
}

// logPingCoverage sort la couverture du calque.
func logPingCoverage(ctx context.Context, cov PingCoverage) {
	slog.InfoContext(ctx, "replay: pings",
		"lus", cov.Read, "publies", cov.Published, "avantOrigine", cov.BeforeOrigin,
		"position", cov.WithPosition, "ref0", cov.WithRef0, "ref1", cov.WithRef1, "ref2", cov.WithRef2,
		"evenements", cov.FromEvents)
}
