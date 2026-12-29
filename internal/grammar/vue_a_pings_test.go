package grammar

// vue_a_pings_test.go — LES PINGS : le message `PlayerCalloutRequest` (genre 120) de la vue A et les deux
// événements de jeu (genre 82) qui écrivent un ping en pratique, et leur canal (pings.go).

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// grammaireDePings est la grammaire de test avec un lecteur de pings inscrit.
func grammaireDePings() grammaireDeLaVueA {
	g := grammaireRecente()
	g.pings = true
	return g
}

// Sans lecteur inscrit, le même flux se lit de même mais rien n'est rangé : la lecture des autres canaux ne change pas.
func TestSansLecteurDePingsRienNEstRange(t *testing.T) {
	var w bitWriter
	w.bit(1)
	w.ecrireEnTeteDeMessage(GenreAppelDeJoueur)
	w.bits(9, 5)
	w.ecrirePositionDeNiveau(true, 0, profile.LargeursAxeParDefautDuBuild(niveauPosition))
	w.bits(0, 8)
	w.bit(0)
	w.bits(0, 16)
	avec, sans := lireSous(w.buf, grammaireDePings()), lireSous(w.buf, grammaireRecente())
	if len(sans.Pings) != 0 || sans.Fin != avec.Fin || !sans.Porte {
		t.Errorf("sans lecteur : %d ping(s), fin %d contre %d", len(sans.Pings), sans.Fin, avec.Fin)
	}
}

// Un message de genre 120 se lit jusqu'à son terminateur et la vue A le range avec son R(5), sa position
// déquantifiée aux bornes du build et ses deux listes : les bits que la charge consommait déjà puis
// jetait. MUTATIONS : une liste lue dans la mauvaise catégorie, le R(5) à 4 bits, la position à un autre
// niveau : ROUGE.
func TestLaVueARangeLesPings(t *testing.T) {
	larg := profile.LargeursAxeParDefautDuBuild(niveauPosition)
	var w bitWriter
	w.bit(1) // bit de configuration
	w.ecrireEnTeteDeMessage(GenreAppelDeJoueur)
	w.bits(9, 5)                            // R(5)
	w.ecrirePositionDeNiveau(true, 0, larg) // table DEFAUT du build
	w.bits(1, 4)                            // liste 1 : une entrée (catégorie 1, sonde)
	w.bit(0)
	w.bits(5, int(varWidthBits(varWidthProbeCategory)))
	w.bits(2, 2)
	w.bits(1, 4) // liste 2 : une entrée (catégorie 0)
	w.bits(77, int(varWidthBits(0)))
	w.bits(3, 2)
	w.bit(0) // terminateur
	w.bits(0, 16)
	a := lireSous(w.buf, grammaireDePings())
	if !a.Porte || len(a.Pings) != 1 {
		t.Fatalf("vue A : portée %v, %d ping(s), portée et 1 attendus", a.Porte, len(a.Pings))
	}
	m := a.Pings[0]
	if m.R5 != 9 || m.Drapeaux&lecture.CalloutPositionLue == 0 || m.Debut != 1 {
		t.Fatalf("ping lu %+v : r5 9, position lue, début 1 attendus", m)
	}
	want := DequantBipedAxis(0, 0, profile.I0Layout{AxisW: larg}, profile.QuantRangeParDefautDuBuild())
	if math.Abs(float64(m.X-want)) > 1e-6 || math.Abs(float64(m.Z-want)) > 1e-6 {
		t.Errorf("position %+v, %.4f attendu (quantum 0)", m, want)
	}
	if len(m.List1) != 1 || m.List1[0] != (lecture.CalloutRef{Index: 5, Gen: 2}) ||
		len(m.List2) != 1 || m.List2[0] != (lecture.CalloutRef{Index: 77, Gen: 3}) {
		t.Errorf("listes %+v %+v : {5,2} puis {77,3} attendus", m.List1, m.List2)
	}
}

// Un événement de jeu qui porte les propriétés du marqueur de ping est rangé avec sa position déquantifiée ;
// un autre événement de jeu n'est pas rangé (le canal ne garde que ce que les pings lisent).
func TestLaVueARangeLeMarqueurDePing(t *testing.T) {
	larg := profile.LargeursAxeParDefautDuBuild(niveauPosition)
	var w bitWriter
	w.bit(1)
	w.ecrireEnTeteDeMessage(GenreEvenementJoueurCourt)
	w.bits(0x12345678, 32) // R(32) de tête
	w.bits(7, 8)           // R(8)
	w.bits(2, 3)           // deux propriétés
	w.bits(uint64(pingProprieteProprietaire), 32)
	w.bits(6, 3) // étiquette 6 : une valeur de 32 bits
	w.bits(1, 32)
	w.bits(uint64(pingProprietePosition), 32)
	w.bits(7, 3) // une position
	w.ecrirePositionDeNiveau(true, 0, larg)
	w.bit(0) // sous-sac absent
	w.bits(0b101, 32)
	w.ecrireEvenementJoueurCourt() // un autre événement, sans propriété ni texte de ping
	w.bit(0)
	w.bits(0, 16)
	a := lireSous(w.buf, grammaireDePings())
	if !a.Porte || len(a.Evenements) != 1 {
		t.Fatalf("vue A : portée %v, %d événement(s) rangé(s), portée et 1 attendus (%+v)", a.Porte, len(a.Evenements), a.Evenements)
	}
	e := a.Evenements[0]
	x, y, z, ok := positionDeMarqueur(e)
	if !ok || e.Destinataires != 0b101 || x != y || y != z {
		t.Errorf("marqueur %+v : position lue, destinataires 0b101 attendus (%v %v %v %v)", e, x, y, z, ok)
	}
}

// bitDuParticipant est le masque de destinataires qui ne désigne que `i` : le premier bit lu est le bit de poids fort.
func bitDuParticipant(i int) uint32 { return 1 << (ParticipantsDuFil - 1 - i) }

// Le canal des pings publie chaque message de genre 120 sans seuil, et lit les pings des événements de jeu :
// la ligne de fil envoyée à son propre pingeur, avec le marqueur du même destinataire dans le paquet.
func TestLeCanalDesPingsLitLesDeuxFormes(t *testing.T) {
	c := &canalDesPings{}
	p := &lecture.Paquet{TS: 3000}
	p.VueA.Pings = []lecture.MessagePlayerCallout{
		{R5: 4, Drapeaux: lecture.CalloutPositionLue | lecture.CalloutRef1, X: 1, Y: 2, Z: 3, Ref: [3]uint16{0, 21, 0}, RefGen: [3]uint8{0, 1, 0}},
		{},
	}
	ligne := lecture.EvenementCourt{
		Texte: types.PingTextEnemies, TextePresent: true, Destinataires: bitDuParticipant(2),
		Entrees: []lecture.EntreeDEvenement{
			{SousType: pingSlotJoueur, Valeur: 2, AValeur: true},
			{SousType: pingSlotLieu, Valeur: 0xabcd, AValeur: true},
			{SousType: pingSlotGenre, Valeur: 3, AValeur: true},
		},
	}
	copieAUnCoequipier := ligne
	copieAUnCoequipier.Destinataires = bitDuParticipant(5) // le pingeur (2) n'en est pas destinataire : pas une ligne de pingeur
	marqueur := lecture.EvenementCourt{
		Destinataires: bitDuParticipant(2),
		Proprietes: []lecture.ProprieteDEvenement{
			{Nom: pingProprieteProprietaire, Tag: 6, Valeur: 1},
			{Nom: pingProprietePosition, Tag: 7, Position: true, X: 5, Y: 6, Z: 7},
		},
	}
	p.VueA.Evenements = []lecture.EvenementCourt{copieAUnCoequipier, ligne, marqueur}
	c.Tete(p)
	c.Clore(BilanDeMarche{})
	if c.st.Read != 2 || c.st.WithPosition != 2 || c.st.WithRef1 != 1 || c.st.Events != 1 || len(c.out) != 3 {
		t.Fatalf("stats %+v, %d pings : 2 lus, 2 positions, 1 réf 1, 1 événement, 3 publiés attendus", c.st, len(c.out))
	}
	var ev *types.PlayerCallout
	for i := range c.out {
		if c.out[i].FromEvent {
			ev = &c.out[i]
		}
	}
	if ev == nil || ev.Pinger != 2 || !ev.Enemy || !ev.HasKind || ev.Kind != 3 || !ev.HasLocation || ev.Location != 0xabcd ||
		!ev.HasPosition || ev.X != 5 || ev.Y != 6 || ev.Z != 7 || ev.TimestampUS != 3000 {
		t.Errorf("ping d'événement %+v", ev)
	}
}

// Les trois lignes de fil d'un ping se distinguent par leur texte, nommé par la table des chaînes du jeu : un
// ennemi, plusieurs ennemis, un lieu. Les deux variantes sans lieu n'ont pas été vues dans un film : refusées.
// MUTATIONS : la ligne de lieu ignorée, `Enemy` porté par un seul des deux textes d'ennemi : ROUGE.
func TestLesTroisLignesDePing(t *testing.T) {
	for _, tc := range []struct {
		texte       uint32
		lue, ennemi bool
	}{
		{0xfa73402f, true, true}, {0x34078605, true, true}, {0x5752b16e, true, false},
		{0x8c756e20, false, false}, {0x52c8978a, false, false}, {0x12345678, false, false},
	} {
		e := lecture.EvenementCourt{
			Texte: tc.texte, TextePresent: true, Destinataires: bitDuParticipant(2),
			Entrees: []lecture.EntreeDEvenement{
				{SousType: pingSlotJoueur, Valeur: 2, AValeur: true}, {SousType: pingSlotLieu, Valeur: 9, AValeur: true},
			},
		}
		ping, ok := ligneDePing(e)
		if ok != tc.lue || ping.Enemy != tc.ennemi || evenementDePing(e) != tc.lue {
			t.Errorf("texte %08x : lue %v, ennemi %v ; %v et %v attendus", tc.texte, ok, ping.Enemy, tc.lue, tc.ennemi)
		}
		if ok && (ping.Text != tc.texte || ping.Location != 9) {
			t.Errorf("texte %08x : %+v", tc.texte, ping)
		}
	}
}
