package grammar

// canal_des_kills_test.go — LES MESSAGES DE KILL QUE LA MARCHE REND A KILLSOURCE : ceux de la vue A,
// relus par la chaine du rattrapage, et le rattrapage borne aux trames ou la lecture de la vue A n est
// pas etablie.

import (
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// TestLesKillsDeLaVueASeRelisentParLaChaine : sur la bobine de la marche ([bobineMarcheDir]), chaque
// message de kill que la vue A range est a sa position — une continuation a 1, le genre 85 — et la
// grammaire de la chaine du rattrapage relit les memes champs a la fin de sa boucle de presence : les
// deux lecteurs du message s accordent sur le flux reel. MUTATIONS — la victime et le tueur
// intervertis dans [chargeJoueurTue] ; la position du message decalee d un bit : ROUGES.
func TestLesKillsDeLaVueASeRelisentParLaChaine(t *testing.T) {
	film := bobineDeLaMarche(t)
	l, err := LireLaMarcheDeKillsource(NewFilmContext(film))
	if err != nil {
		t.Fatal(err)
	}
	trames := map[[2]int]types.Packet{}
	for _, p := range film.AllPackets() {
		trames[[2]int{p.Chunk, p.Index}] = p
	}
	lus := 0
	for _, k := range l.Kills {
		if k.Rattrape {
			continue
		}
		lus++
		p, ok := trames[[2]int{k.PositionDuChunk, k.Index}]
		if !ok || p.TS != k.TS {
			t.Fatalf("kill %+v : trame absente ou differente", k)
		}
		x := int(k.Kill.Debut) + 1
		if !estAncreDeKill(p.Payload, x, teteDeKill(profile.NumerotationDesGenres{})) {
			t.Fatalf("kill %+v : pas de continuation suivie du genre 85 a %d", k, x)
		}
		r := nouveauCurseurEv(p.Payload, x+LargeurGenreVueA)
		if !evPresence(r, GenreJoueurTue) {
			t.Fatalf("kill %+v : boucle de presence illisible", k)
		}
		relu, fin := lireLeKillDeLaChaine(p.Payload, r.pos())
		relu.Debut = k.Kill.Debut
		if fin < 0 || relu != k.Kill {
			t.Errorf("kill %+v : la chaine relit %+v", k.Kill, relu)
		}
	}
	if lus == 0 {
		t.Fatalf("aucun kill lu par la vue A sur %d : la bobine ne prouve rien", len(l.Kills))
	}
}

// ecrireUnKill ecrit un message de kill complet : continuation, genre 85, trois gardes fermees, puis
// victime 3, tueur 7, deux parts et un assistant absent.
func (w *bitWriter) ecrireUnKill() { w.ecrireUnKillSousLeNumero(GenreJoueurTue) }

// ecrireUnKillSousLeNumero ecrit le meme message sous le numero de genre `numero`.
func (w *bitWriter) ecrireUnKillSousLeNumero(numero int) {
	w.bit(1)
	w.bits(uint64(numero), LargeurGenreVueA) //nolint:gosec // numero de genre
	w.bits(0, 3)
	w.bit(0)
	w.bits(3, 5)
	w.bit(0)
	w.bits(7, 5)
	w.bits(60, 32)
	w.bit(0)
	w.bit(1)
	w.bits(40, 32)
}

// ecrireTroisVides ecrit trois messages de genre 3 (corps vide, trois gardes fermees) puis le
// terminateur de la vue A : la chaine qui valide un message de kill qui les precede.
func (w *bitWriter) ecrireTroisVides() {
	for range 3 {
		w.bit(1)
		w.bits(3, LargeurGenreVueA)
		w.bits(0, 3)
	}
	w.bit(0)
}

// TestLeRattrapageCherchePartoutOuLaLectureNEstPasEtablie : le rattrapage ne cherche que dans une
// trame dont la vue B ne commence pas a la fin de sa vue A lue — lecture arretee, ou terminateur que
// la marche ne retient pas —, du premier genre de la vue A au debut de la vue B (la fin du payload
// quand la liste n est pas localisee), et ne rend pas un message que la vue A a lu. MUTATIONS — le
// rattrapage d une trame dont la vue B commence a la fin de la vue A ; la recherche au-dela du debut
// de la vue B ; un message de la vue A rendu une seconde fois : ROUGES.
func TestLeRattrapageCherchePartoutOuLaLectureNEstPasEtablie(t *testing.T) {
	// Apres le terminateur de la vue A (bit `e`), une vue B qui porte par hasard la forme d un kill
	// enchaine, suivie de rembourrage.
	var w bitWriter
	w.bit(1) // bit de configuration
	w.ecrireUnKill()
	w.ecrireTroisVides()
	e := w.n
	w.ecrireUnKill()
	w.ecrireTroisVides()
	w.bits(0, 16)
	premier := lecture.MessageDeKill{Debut: 1, Victime: 3, Tueur: 7, PartDuTueur: 60,
		Assistant: lecture.RefAbsente, PartDeLAssistant: 40}
	second := premier
	second.Debut = uint32(e) //nolint:gosec // position dans un payload de test
	for _, c := range []struct {
		nom     string
		g       grammaireDeLaVueA
		debut   lecture.DebutDeVueB
		vueB    int
		attendu []lecture.MessageDeKill
	}{
		{"film sans table, liste non localisee : jusqu a la fin du payload", grammaireDeLaVueA{},
			lecture.DebutNonLocalise, 0, []lecture.MessageDeKill{premier, second}},
		{"film sans table, vue B localisee apres le terminateur : avant elle seulement",
			grammaireDeLaVueA{}, lecture.DebutParSignature, e, []lecture.MessageDeKill{premier}},
		{"vue A lue, la vue B commence a sa fin : rien", grammaireRecente(), lecture.DebutParVueA, e, nil},
		{"vue A lue, terminateur non retenu, vue B a sa fin : le kill de la vue A n est pas rendu",
			grammaireRecente(), lecture.DebutParChaine, e, nil},
		{"vue A lue, terminateur non retenu, vue B plus loin : le second", grammaireRecente(),
			lecture.DebutParFermeture, w.n - 16, []lecture.MessageDeKill{second}},
	} {
		var p lecture.Paquet
		p.Payload = w.buf
		rangerLaTete(&p, ProfilDeBalayageParDefaut(), c.g)
		p.Debut, p.VueB.Debut = c.debut, uint32(c.vueB) //nolint:gosec // position dans un payload de test
		r := rattrapageDesKills{tranche: true}
		var lus []lecture.MessageDeKill
		for _, k := range r.rattraper(&p) {
			if k.Chaine != 3 {
				t.Errorf("%s : chaine de %d pour %+v, attendu 3", c.nom, k.Chaine, k.Kill)
			}
			lus = append(lus, k.Kill)
		}
		if !slices.Equal(lus, c.attendu) {
			t.Errorf("%s : rattrapes %+v, attendu %+v (vue A : %+v)", c.nom, lus, c.attendu, p.VueA.Kills)
		}
	}
}

// TestLeRattrapageLitLaNumerotationDuFilm : les builds HI_1_4_1 et HI_1_5_1 ecrivent le kill sous les numeros 83 et 84, et
// les messages qui le suivent sous leurs numeros. La chaine les traduit ; un numero que la correspondance n etablit pas
// l arrete, et le numero 85 d un tel film n est pas un kill.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : la tete cherchee sous le numero 85 ; le code du jeu pris egal au numero du film.
func TestLeRattrapageLitLaNumerotationDuFilm(t *testing.T) {
	ecrire := func(kill int, suite ...int) []byte {
		var w bitWriter
		w.bits(0, 3)
		w.ecrireUnKillSousLeNumero(kill)
		for _, n := range suite {
			w.bit(1)
			w.bits(uint64(n), LargeurGenreVueA)
			w.bits(0, 3) // trois gardes fermees, corps vide
		}
		w.bits(0, 16)
		return w.buf
	}
	for _, c := range []struct {
		build   string
		kill    int
		suite   []int
		attendu int
	}{
		// 92 et 103 du jeu, a corps vide : 90 et 101 chez HI_1_4_1, 91 et 102 chez HI_1_5_1.
		{"HI_1_4_1", 83, []int{90, 101, 3}, 1},
		{"HI_1_5_1", 84, []int{91, 102, 3}, 1},
		{"HI_1_13_0", 85, []int{92, 103, 3}, 1},
		{"HI_1_4_1", 85, []int{90, 101, 3}, 0},
		{"HI_1_13_0", 83, []int{92, 103, 3}, 0},
		{"HI_1_4_1", 83, []int{90, 49, 3}, 0}, // 49 : numero non etabli
	} {
		pl := ecrire(c.kill, c.suite...)
		g := grammaireDeLaChaine{numeros: profile.EcritureDuBuildPour(c.build).Numerotation}
		lus, _ := killsAvecArrets(pl, fenetreDeRecherche{depuis: 1, jusqua: len(pl) * 8}, g)
		if len(lus) != c.attendu {
			t.Errorf("%s, kill sous %d puis %v : %d kill(s), attendu %d", c.build, c.kill, c.suite, len(lus), c.attendu)
		}
		if len(lus) == 1 && (lus[0].Kill.Victime != 3 || lus[0].Kill.Tueur != 7 || lus[0].Chaine != 3) {
			t.Errorf("%s : %+v", c.build, lus[0])
		}
	}
}
