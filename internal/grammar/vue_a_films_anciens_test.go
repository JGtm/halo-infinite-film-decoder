package grammar

// vue_a_films_anciens_test.go — LA VUE A DES FILMS QUI NE DECLARENT PAS LA TABLE DU JEU LU : le message de tir sans
// numero, sans genre de coup ou sans position, un genre a une version plus ancienne, une numerotation decalee.

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// formeDeTir dit quels champs l ecrivain d un message de tir ecrit.
type formeDeTir struct{ numero, genreDeCoup, position bool }

// ecrireTirAUneComposante ecrit un message de tir entier (en-tete de message compris) a une composante presente et
// sans cible, genre de coup nul, puis la queue la plus courte.
func (w *bitWriter) ecrireTirAUneComposante(f formeDeTir) {
	w.ecrireEnTeteDeMessage(TypeTirArme)
	w.bits(0, 2) // court, bloc
	if f.numero {
		w.bits(0x15, 7+1)
	}
	w.bit(0)           // tireur : porte a 0
	w.bits(3, 5)       //
	w.bit(1)           // FUN_1406d00ec : porte a 1, rien ne suit
	w.bit(0)           // moitie haute de l arme absente
	w.bits(0x5a5a, 32) // moitie basse
	w.bits(0, 2)       // [0x1d], [2]
	w.bit(0)           // des comptes suivent
	w.bit(1)           // une composante
	w.bit(1)           // aucune cible
	w.bits(5, 4)       // en-tete de la composante
	w.bit(1)           // composante presente
	if f.genreDeCoup {
		w.bits(0, 3)
	}
	w.bits(1, 1)       // index de cible
	w.bits(0xbeef, 16) // poids
	w.bits(0x5a5, 12)  // les trois champs de FUN_140c1e9d4
	w.bits(0xa5a, 12)
	w.bits(0x5a5, 12)
	w.bit(0)     // pas d horodatage : porte fermee
	w.bits(0, 6) //
	w.bits(0, 2) // FUN_14080cb98
	w.bit(0)     // FUN_14080cb50
	w.bit(0)     // porte du R(4)
	w.bits(0, 6)
	w.bit(0) // porte du R(7)
	if f.position {
		w.bit(0) // aucune position
	}
}

// TestLeTirSeLitSousLaFormeDeSonEcrivain : un tir a une composante, ecrit sous chacune des quatre formes connues, puis
// un genre deja lu et le terminateur. La grammaire de la forme mene la lecture au bit de fin et rend le tireur et
// l arme ecrits ; aucune des trois autres n y mene. MUTATIONS — la porte du numero ignoree, celle du genre de coup, celle
// de la position : ROUGES.
func TestLeTirSeLitSousLaFormeDeSonEcrivain(t *testing.T) {
	formes := []formeDeTir{{true, true, true}, {true, false, true}, {true, false, false}, {false, false, false}}
	for _, ecrite := range formes {
		var w bitWriter
		w.bit(1) // configuration
		w.ecrireTirAUneComposante(ecrite)
		fin := w.ecrireUnSuivant()
		for _, lue := range formes {
			g := grammaireRecente()
			g.tirSansNumero, g.tirSansGenreDeCoup, g.tirSansPosition = !lue.numero, !lue.genreDeCoup, !lue.position
			a := lireSous(w.buf, g)
			juste := a.Porte && a.Fin == fin && slices.Equal(a.Genres, []int{TypeTirArme, 22}) &&
				a.Tirs[0].Tireur == 3 && a.Tirs[0].Arme == 0x5a5a
			if juste != (ecrite == lue) {
				t.Errorf("tir ecrit %+v, lu %+v : %+v (fin attendue %d)", ecrite, lue, a, fin)
			}
		}
	}
}

// tableHI180 est la table des genres que les films HI_1_8_0 declarent : 121 genres, les versions natives sauf celles
// des genres 35 et 36.
func tableHI180() []uint32 {
	t := tableNative()[:121]
	t[35], t[TypeTirArme] = 3, 2
	return t
}

// TestUneVersionPlusAncienneNArreteQueSonGenre : un film qui declare un genre a une version plus ancienne se lit, sous la
// preuve de fermeture (classe PREFIXE), et la vue A s arrete sur le message de ce genre ; le tir a sa version 2
// se lit sans position. Une version plus haute que la native reste ILLISIBLE : elle dit un ecrivain plus recent, ou
// une numerotation decalee. MUTATIONS — la version plus haute admise ; le genre a version ancienne lu : ROUGES.
func TestUneVersionPlusAncienneNArreteQueSonGenre(t *testing.T) {
	g := grammaireDeLaVueASousFilm(profilDeTable(tableHI180(), 0x25, true))
	if g.classe != vueAPrefixe || g.genres != 121 || !g.tirSansPosition {
		t.Fatalf("table HI_1_8_0 : classe %d, cardinal %d, tir sans position %v", g.classe, g.genres, g.tirSansPosition)
	}
	for genre := range GenresVueA {
		if g.genresNonLus.contient(genre) != (genre == 35) {
			t.Errorf("genre %d non lu : %v", genre, g.genresNonLus.contient(genre))
		}
	}
	ancienne := tableNative()
	ancienne[40]--
	g = grammaireDeLaVueASousFilm(profilDeTable(ancienne, majeureJouee, true))
	if g.classe != vueAPrefixe || g.genres != GenresVueA || g.tirSansPosition {
		t.Errorf("table entiere, genre 40 plus ancien : classe %d, cardinal %d", g.classe, g.genres)
	}
	var w bitWriter
	w.bit(1)
	w.ecrireEnTeteDeMessage(3)
	w.ecrireEnTeteDeMessage(40)
	w.bits(0, 64)
	if a := lireSous(w.buf, g); a.Porte || !slices.Equal(a.Genres, []int{3, 40}) || a.Fin != 1+11+1+LargeurGenreVueA {
		t.Errorf("genre 40 a version ancienne : %+v, attendu arretee apres lui", a)
	}
	for genre := range GenresVueA {
		haute := tableNative()
		haute[genre]++
		if classe, n := tableDesGenresDuFilm(profilDeTable(haute, majeureJouee, true)); classe != vueAIllisible || n != 0 {
			t.Errorf("genre %d a une version plus haute : classe %d, cardinal %d", genre, classe, n)
		}
	}
}

// TestUneNumerotationDecaleeSansProfilResteIllisible : retirer un genre de la table native, ou en inserer un, avant le
// dernier genre a version distinctive porte une version haute sur un genre qui ne l a pas : la table est refusee sans
// que le film dise son build. C est ce qui garde la numerotation des films lus.
func TestUneNumerotationDecaleeSansProfilResteIllisible(t *testing.T) {
	for g := range dernierGenreAVersionDistinctive {
		if versionNative(g) != 1 {
			continue // retirer un genre a version distinctive enleve aussi son repere
		}
		retire := slices.Delete(tableNative(), g, g+1)
		insere := slices.Insert(tableNative(), g, 1)[:GenresVueA]
		for nom, table := range map[string][]uint32{"retire": retire, "insere": insere} {
			if classe, _ := tableDesGenresDuFilm(profilDeTable(table, majeureJouee, true)); classe != vueAIllisible {
				t.Errorf("genre %d %s : classe %d, attendu illisible", g, nom, classe)
			}
		}
	}
}

// TestLaNumerotationDUnFilmAncienVientDeSonBuild : sur les bobines HI_1_4_1 et HI_1_8_0, le numero de genre du film
// designe le genre du jeu que le profil de son build donne ; un numero non etabli ou au-dela du cardinal
// arrete la lecture, le numero du film range. MUTATION — l ecart ignore : ROUGE.
func TestLaNumerotationDUnFilmAncienVientDeSonBuild(t *testing.T) {
	g := NewFilmContext(bobineFilm(t, "a521164d")).grammaireDeLaVueA()
	if g.classe != vueAPrefixe || g.genres != 116 || !g.tirSansNumero || !g.tirSansGenreDeCoup || !g.tirSansPosition {
		t.Fatalf("HI_1_4_1 : %+v", g)
	}
	for _, c := range []struct {
		film, jeu int
		lu        bool
	}{
		{0, 0, true}, {TypeTirArme, TypeTirArme, true}, {48, 48, true}, {49, 49, false}, {57, 57, false},
		{59, 61, true}, {80, 82, true}, {83, 85, true}, {91, 93, false}, {115, 117, true}, {116, 116, false}, {127, 127, false},
	} {
		if jeu, lu := g.genreDuJeu(c.film); jeu != c.jeu || lu != c.lu {
			t.Errorf("HI_1_4_1, numero %d : genre %d (lu %v), attendu %d (%v)", c.film, jeu, lu, c.jeu, c.lu)
		}
	}
	var w bitWriter
	w.bit(1)
	w.ecrireEnTeteDeMessage(101) // le genre 103 du jeu, vide
	w.ecrireEnTeteDeMessage(3)
	w.bit(0)
	fin := w.n
	w.bits(0, 16)
	if a := lireSous(w.buf, g); !a.Porte || a.Fin != fin || !slices.Equal(a.Genres, []int{103, 3}) {
		t.Errorf("HI_1_4_1, numero 101 : %+v, attendu les genres du jeu 103 et 3 jusqu au bit %d", a, fin)
	}
	g = NewFilmContext(bobineFilm(t, "60ae07c4")).grammaireDeLaVueA()
	if jeu, lu := g.genreDuJeu(85); jeu != 85 || !lu || g.tirSansNumero || !g.tirSansGenreDeCoup || !g.tirSansPosition {
		t.Errorf("HI_1_8_0 : genre %d (%v), grammaire %+v", jeu, lu, g)
	}
}

// TestLeProfilDuBuildPoseLaFormeDuTir : le numero de tir et le genre de coup manquent aux builds dont le profil
// l etablit, et a eux seuls.
// MUTATION — une ligne de [profile.EcritureDuBuildPour] retiree ou ajoutee : ROUGE.
func TestLeProfilDuBuildPoseLaFormeDuTir(t *testing.T) {
	jeu, sansGenre, sansNumero := formeDeTir{numero: true, genreDeCoup: true}, formeDeTir{numero: true}, formeDeTir{}
	for build, attendu := range map[string]formeDeTir{
		"HI_1_13_0": jeu, "HI_1_12_0": jeu, "HI_1_11_0": jeu, "HI_1_10_0": sansGenre, "HI_1_9_0": sansGenre,
		"HI_1_8_0": sansGenre, "HI_1_5_1": sansNumero, "HI_1_4_1": sansNumero, "HI_1_14_0": jeu, "": jeu,
	} {
		n := profile.EcritureDuBuildPour(build).Numerotation
		table := make([]uint32, GenresVueA-int(n.Ecart))
		for genre := range table {
			jeu, _ := n.GenreDuJeu(genre)
			table[genre] = versionNative(jeu)
		}
		p := profilDIdentite(profile.FilmIdentity{Build: build, TypeVersions: table}, nil)
		g := grammaireDeLaVueASousFilm(p)
		if got := (formeDeTir{numero: !g.tirSansNumero, genreDeCoup: !g.tirSansGenreDeCoup}); got != attendu {
			t.Errorf("build %q : forme du tir %+v, attendu %+v", build, got, attendu)
		}
	}
}

// TestLeTirDeTeteSansNumeroSeLitCommeDansLaVueA : le tir de tete d un film sans numero de tir donne le tireur et
// l arme ecrits, comme le message que la vue A lit ; sous la forme du jeu il donne un autre tireur. MUTATION — la porte
// du numero ignoree par la lecture de la tete : ROUGE.
func TestLeTirDeTeteSansNumeroSeLitCommeDansLaVueA(t *testing.T) {
	var w bitWriter
	w.bit(1) // configuration
	w.ecrireTirAUneComposante(formeDeTir{})
	w.ecrireUnSuivant()
	lire := func(sansNumero bool) FireEvent {
		g := grammaireRecente()
		g.tirSansNumero, g.tirSansGenreDeCoup, g.tirSansPosition = sansNumero, true, true
		var p lecture.Paquet
		p.Payload = w.buf
		rangerLaTete(&p, ProfilDeBalayageParDefaut(), g)
		c := &canalDesTirs{sansNumero: sansNumero}
		c.Tete(&p)
		if len(c.out) == 0 {
			t.Fatalf("sans numero %v : aucun tir", sansNumero)
		}
		return c.out[0]
	}
	if e := lire(true); !e.HasShooter || e.FilmIndex != 3 || e.WeaponID != 0x5a5a || e.FireNumber != 0 {
		t.Errorf("tir de tete sans numero : %+v, attendu le tireur 3 et l arme 0x5a5a", e)
	}
	if e := lire(false); e.FilmIndex == 3 && e.WeaponID == 0x5a5a {
		t.Errorf("tir de tete lu sous la forme du jeu : %+v, attendu un autre tireur ou une autre arme", e)
	}
}

// varianteDeBase est la moitie basse de l identifiant des armes sans variante.
const varianteDeBase = 0x42C9679F

// TestLesVraisPaquetsAnciensSeLisentJusquAuTerminateur : un paquet reel HI_1_4_1 et un paquet reel HI_1_8_0, sous ce que
// leur `chunk_00` declare, derive par le code de production : chaque message de la vue A se lit, le tir de tete compris,
// jusqu au bit de fin (`testdata/vue_a_films_anciens.PROVENANCE.txt`). MUTATIONS — l une des trois portes du tir refermee,
// ou l ecart de numerotation ignore : ROUGES.
func TestLesVraisPaquetsAnciensSeLisentJusquAuTerminateur(t *testing.T) {
	for _, c := range []struct {
		film, paquet string
		fin          int
		genres       []int
	}{
		{"a521164d", "a521164d_5_400", 449, []int{36, 0, 82}},
		{"60ae07c4", "60ae07c4_14_2142", 538, []int{36, 0, 9, 82}},
	} {
		pay, err := os.ReadFile("testdata/vue_a_" + c.paquet + ".bin")
		if err != nil {
			t.Fatal(err)
		}
		fc := NewFilmContext(bobineFilm(t, c.film))
		a := lireLaVueA(pay, 1, fc.ProfilDeBalayage(), fc.grammaireDeLaVueA())
		if !a.Porte || a.Fin != c.fin || !slices.Equal(a.Genres, c.genres) || len(a.Tirs) != 1 {
			t.Fatalf("%s : %+v, attendu les genres %v jusqu au bit %d", c.paquet, a, c.genres, c.fin)
		}
		h, ok := lireEnteteTir36Sous(pay, teteDuPayload(pay), fc.Profile().Ecriture().TirSansNumero)
		if tir := a.Tirs[0]; !ok || h.tireur != int(tir.Tireur) || uint64(h.armeHaute)<<32|uint64(h.armeBasse) != tir.Arme ||
			uint32(tir.Arme) != varianteDeBase { //nolint:gosec // moitie basse
			t.Errorf("%s : tete %+v, tir de la vue A %+v, attendu le meme tireur et la meme arme, a la variante de base", c.paquet, h, tir)
		}
	}
}

// TestScanFilmWeaponShotsSuitLaFormeDuBuild : sur un film HI_1_4_1, dont les tirs n ont pas de numero, la collecte des
// tirs rend le tireur et l arme que la cuisson lit. MUTATION — la forme du jeu lue pour tout film : ROUGE.
func TestScanFilmWeaponShotsSuitLaFormeDuBuild(t *testing.T) {
	registre, err := os.ReadFile(filepath.Join("..", "..", "replay", "testdata", "minifilm_a521164d", "chunk_00.bin"))
	if err != nil {
		t.Fatal(err)
	}
	pay, err := os.ReadFile("testdata/vue_a_a521164d_5_400.bin")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for nom, octets := range map[string][]byte{"chunk_00.bin": registre, "chunk_01.bin": chunkDUneTrame(pay)} {
		if err := os.WriteFile(filepath.Join(dir, nom), octets, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cuits, err := ScanFilmFireEvents(dir)
	if err != nil || len(cuits) != 1 {
		t.Fatalf("la cuisson lit %d tir(s) (%v), 1 attendu", len(cuits), err)
	}
	tirs, err := ScanFilmWeaponShots(dir, 1)
	if err != nil || len(tirs) != 1 {
		t.Fatalf("la collecte lit %d tir(s) (%v), 1 attendu", len(tirs), err)
	}
	if s, e := tirs[0], cuits[0]; !s.HasPair || s.FilmIndex != e.FilmIndex || s.WeaponID != e.WeaponID ||
		uint32(s.WeaponID) != varianteDeBase { //nolint:gosec // moitie basse
		t.Errorf("collecte %+v, cuisson %+v : le meme tireur et la meme arme attendus", s, e)
	}
}
