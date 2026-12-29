package grammar

// pings.go — LES PINGS D'UN FILM : le message `PlayerCalloutRequest` (genre 120) et les événements de jeu
// (genre 82) qui écrivent un ping en pratique, lus dans la vue A (vue_a_pings.go).
//
// LECTURE SEULE, sans seuil : ce balayage rend ce que la vue A écrit, dans l'ordre du film. Une liste dont la
// lecture s'arrête avant un message de ping ne le rend pas ; une référence, une position ou une entrée de
// liste non lues sortent comptées ([types.PlayerCalloutStats]), jamais devinées. Même patron que
// [ScanProjectileDetonations].
//
// L'AUTEUR D'UN PING N'EST PAS TRANCHÉ : le message de genre 120 le publie tel que lu (trois références,
// rien n'est nommé « pingeur »), et la ligne du fil donne l'index de participant du pingeur. Les pings se
// publient bruts.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// ScanPlayerCallouts lit les pings d'un film DÉJÀ CHARGÉ, dans la passe des têtes, triés par instant.
func ScanPlayerCallouts(fc *FilmContext) ([]types.PlayerCallout, types.PlayerCalloutStats) {
	c := &canalDesPings{}
	distribuerLesTetesSeules(fc, []Canal{c})
	return c.out, c.st
}

// canalDesPings recueille les pings de la vue A de chaque trame.
type canalDesPings struct {
	out []types.PlayerCallout
	st  types.PlayerCalloutStats
}

func (*canalDesPings) Interets() []Interet { return nil }

// LitLesPings inscrit le canal auprès de la lecture de la vue A : sans lui, le genre 120 et les événements de
// ping se traversent sans rien ranger.
func (*canalDesPings) LitLesPings() bool { return true }

func (c *canalDesPings) Tete(p *lecture.Paquet) {
	c.pingsDesEvenements(p)
	for _, m := range p.VueA.Pings {
		c.st.Read++
		ping := types.PlayerCallout{TimestampUS: p.TS, R5: m.R5}
		if m.Drapeaux&lecture.CalloutPositionLue != 0 {
			ping.X, ping.Y, ping.Z, ping.HasPosition = m.X, m.Y, m.Z, true
			c.st.WithPosition++
		}
		if m.Drapeaux&lecture.CalloutRef0 != 0 {
			ping.Ref0, ping.HasRef0 = types.LifeKey{Slot: uint32(m.Ref[0]), Gen: uint32(m.RefGen[0])}, true
			c.st.WithRef0++
		}
		if m.Drapeaux&lecture.CalloutRef1 != 0 {
			ping.Ref1, ping.HasRef1 = types.LifeKey{Slot: uint32(m.Ref[1]), Gen: uint32(m.RefGen[1])}, true
			c.st.WithRef1++
		}
		if m.Drapeaux&lecture.CalloutRef2 != 0 {
			ping.Ref2, ping.HasRef2 = types.LifeKey{Slot: uint32(m.Ref[2]), Gen: uint32(m.RefGen[2])}, true
			c.st.WithRef2++
		}
		ping.List1 = calloutRefsPubliques(m.List1)
		ping.List2 = calloutRefsPubliques(m.List2)
		c.out = append(c.out, ping)
	}
}

// LES PINGS COMME ÉVÉNEMENTS DE JEU. Un ping s'écrit en pratique comme deux `PlayerGameEventSmall` (genre 82)
// dans un même paquet, chacun envoyé au pingeur puis à chaque équipier :
//   - la ligne du fil : le texte [types.PingTextEnemy] (« Ennemi à <lieu> »), [types.PingTextEnemies]
//     (« <n> ennemis à <lieu> ») ou [types.PingTextPlace] (la ligne d'un lieu) ; emplacements : sous-type 1
//     l'index de participant du pingeur, sous-type 4 le nombre d'ennemis de la ligne qui en compte plusieurs,
//     sous-type 3 l'identifiant de chaîne du lieu ;
//   - le marqueur : les propriétés [pingProprieteProprietaire] (étiquette 6) et [pingProprietePosition]
//     (le point visé, une position de niveau 0x10).
//
// MESURÉ sur un film du parc (36 aides de ping) : 110 lignes d'ennemi à leurs pingeurs et 330 à leurs
// équipiers (une par équipier, équipe de quatre), chacune avec un marqueur au même instant pour le même
// destinataire ; aucun genre 120 dans la liste. Les trois textes sont nommés par la table des chaînes du jeu.
// Leurs deux variantes sans lieu (`8c756e20`, `52c8978a`) n'ont été vues dans aucun film lu : refusées.
const (
	pingProprieteProprietaire uint32 = 0x436d4d78
	pingProprietePosition     uint32 = 0x907156d5
)

// Les sous-types d'emplacement de la ligne de fil d'un ping.
const (
	pingSlotJoueur = 1
	pingSlotLieu   = 3
	pingSlotGenre  = 4
)

// texteDePing dit que le texte d'une ligne du fil est l'un des trois d'un ping.
func texteDePing(t uint32) bool {
	return t == types.PingTextEnemy || t == types.PingTextEnemies || t == types.PingTextPlace
}

// evenementDePing dit que l'événement de jeu lu porte un ping : la ligne du fil d'un ping, ou un marqueur
// (une des deux propriétés). La vue A ne range que ceux-là.
func evenementDePing(e lecture.EvenementCourt) bool {
	return (e.TextePresent && texteDePing(e.Texte)) || len(e.Proprietes) > 0
}

// pingsDesEvenements lit les pings des événements de jeu d'un paquet : chaque ligne du fil envoyée à son
// propre pingeur (une par ping), avec le marqueur de ce destinataire dans le même paquet, dans l'ordre.
func (c *canalDesPings) pingsDesEvenements(p *lecture.Paquet) {
	used := 0
	for _, e := range p.VueA.Evenements {
		ping, ok := ligneDePing(e)
		if !ok {
			continue
		}
		c.st.Events++
		for i := used; i < len(p.VueA.Evenements); i++ {
			m := p.VueA.Evenements[i]
			if m.Destinataires != e.Destinataires {
				continue
			}
			if x, y, z, ok := positionDeMarqueur(m); ok {
				ping.X, ping.Y, ping.Z, ping.HasPosition = x, y, z, true
				c.st.WithPosition++
				used = i + 1
				break
			}
		}
		ping.TimestampUS = p.TS
		c.out = append(c.out, ping)
	}
}

// ligneDePing lit un événement de jeu comme la ligne du fil d'un ping envoyée à son propre pingeur ; faux pour
// tout autre événement (un autre texte, une copie envoyée à un équipier, une liste d'emplacements mal formée).
func ligneDePing(e lecture.EvenementCourt) (types.PlayerCallout, bool) {
	if !e.TextePresent || !texteDePing(e.Texte) {
		return types.PlayerCallout{}, false
	}
	ping := types.PlayerCallout{FromEvent: true, Pinger: -1, Enemy: e.Texte != types.PingTextPlace, Text: e.Texte}
	for _, en := range e.Entrees {
		if !en.AValeur {
			continue
		}
		switch en.SousType {
		case pingSlotJoueur:
			ping.Pinger = int(en.Valeur) //nolint:gosec // index de participant R(5)
		case pingSlotLieu:
			ping.Location, ping.HasLocation = uint32(en.Valeur), true //nolint:gosec // identifiant de chaîne R(32)
		case pingSlotGenre:
			ping.Kind, ping.HasKind = en.Valeur, true
		}
	}
	if ping.Pinger < 0 || ping.Pinger >= ParticipantsDuFil {
		return types.PlayerCallout{}, false
	}
	if !DestineA(lecture.EvenementDeFil{Destinataires: e.Destinataires}, ping.Pinger) {
		return types.PlayerCallout{}, false
	}
	return ping, true
}

// positionDeMarqueur lit le point visé d'un événement de marqueur de ping ; faux pour tout autre événement.
func positionDeMarqueur(e lecture.EvenementCourt) (x, y, z float32, ok bool) {
	proprietaire := false
	for _, pr := range e.Proprietes {
		switch {
		case pr.Nom == pingProprieteProprietaire:
			proprietaire = true
		case pr.Nom == pingProprietePosition && pr.Position:
			x, y, z, ok = pr.X, pr.Y, pr.Z, true
		}
	}
	return x, y, z, ok && proprietaire
}

// calloutRefsPubliques traduit les entrées de liste de la grammaire (lecture.CalloutRef) en leur forme de
// contrat (types.CalloutRef) ; nil reste nil.
func calloutRefsPubliques(in []lecture.CalloutRef) []types.CalloutRef {
	if len(in) == 0 {
		return nil
	}
	out := make([]types.CalloutRef, len(in))
	for i, r := range in {
		out[i] = types.CalloutRef{Index: r.Index, Gen: r.Gen}
	}
	return out
}

func (c *canalDesPings) Clore(BilanDeMarche) { trierLesPings(c.out) }

// trierLesPings range les pings dans un ordre TOTAL : instant, puis l'ordre du film pour les ex aequo.
func trierLesPings(out []types.PlayerCallout) {
	slices.SortStableFunc(out, func(a, b types.PlayerCallout) int {
		return cmp.Compare(a.TimestampUS, b.TimestampUS)
	})
}
