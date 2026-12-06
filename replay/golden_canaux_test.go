package replay

// golden_canaux_test.go — LES SIX CANAUX DU COMPLEMENT DES ENTREES, FIGES A COTE DES HUIT BUILDS.
//
// Les repliques et annonces, les gestes, les vitalites, les projectiles colles, l apparence et les commandes tenues (avec le pas
// des entrees de controle) voyagent dans le COMPLEMENT de la section 1 du fichier de faits, pas dans le blob des entrees : les
// `inputs_<short8>.bin.gz` sont relus sans eux, et les goldens d assemblage ne publiaient donc aucun de ces calques. Meme forme que les horloges
// (golden_horloges_test.go) : un fichier par build et par canal, `<canal>_<short8>.bin.gz`, encode par le codec de
// production (celui du fichier de faits), pose sur les entrees relues par [chargerCanauxFigesDuBuild].
//
// Le modele est celui des autres canaux ; ce fichier porte ce qu ils ont en commun (table des canaux, chargement,
// ecriture, garde d identite), et chaque `golden_<canal>_test.go` porte ce qui est propre a son canal : ce que le film
// y a lu, ce que le document en publie, et le test qui rougit quand la lecture est coupee.
//
// REGENERATION (jamais d edition a la main), depuis le film, UN FILM PAR PROCESSUS. Les films portent de VRAIS xuids
// (l apparence en porte un par humain) : la table `original<TAB>fictif` du harnais (REPLAY_IDENTITES_TABLE, hors
// depot) les remplace avant l ecriture, et le garde-rail [TestGoldenCanauxPorteDesXuidsFictifs] refuse un xuid hors du
// registre des fictifs `testdata/IDENTITES.tsv` :
//
//	REPLAY_IDENTITES_TABLE=<table> REPLAY_FILM_CACHE=<repo>/data/cache/film_chunks \
//	  go test ./replay/ -run 'TestGoldenCanauxRegenerate/<short8>' -update
//
// Elle echoue TOUJOURS en nommant ce qu elle a ecrit ; on relance sans les drapeaux pour verifier.

import (
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/JGtm/halo-infinite-film-decoder/internal/decodelock"
)

// canalFige est un canal du complement des entrees que le jeu fige porte, avec de quoi l ecrire et le relire.
type canalFige struct {
	// nom est le nom du canal dans les messages ; prefixe celui de ses fichiers (`<prefixe>_<short8>.bin.gz`).
	nom, prefixe string
	// ecrire et lire sont le codec de production du canal, lisant ou posant ses champs de [FilmFacts].
	ecrire func(w *gwriter, g *FilmFacts)
	lire   func(r *greader, g *FilmFacts)
	// joue dit que la marche a joue le canal (un canal non joue n est pas un canal sans lecture) ; lectures les compte.
	joue     func(g *FilmFacts) bool
	lectures func(g *FilmFacts) int
	// xuids rend les xuids que le canal porte (nil : aucun) ; remplacer applique la table `original<TAB>fictif` et
	// rend le nombre de xuids remplaces.
	xuids     func(g *FilmFacts) []uint64
	remplacer func(g *FilmFacts, table map[uint64]uint64) int
}

// canauxFiges est la table des six canaux, dans l ordre du format.
func canauxFiges() []canalFige {
	return []canalFige{canalFigeRepliques, canalFigeGestes, canalFigeVitalites, canalFigeCollages, canalFigeApparence,
		canalFigeCommandesTenues}
}

// chemin est le fichier d un canal pour un build.
func (c canalFige) chemin(short8 string) string {
	return filepath.Join(goldenDir, c.prefixe+"_"+short8+".bin.gz")
}

// lireLesOctets rend les octets decompresses du fichier d un canal.
func (c canalFige) lireLesOctets(t *testing.T, short8 string) []byte {
	t.Helper()
	raw, err := os.ReadFile(c.chemin(short8)) //nolint:gosec // chemin construit depuis la table des builds
	if err != nil {
		t.Fatalf("%s du build %s absent (%v) — regenerer avec %s=<cache> -run TestGoldenCanauxRegenerate -update",
			c.nom, short8, err, miniFilmCacheEnv)
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("%s %s : gzip illisible : %v", c.nom, short8, err)
	}
	defer func() { _ = zr.Close() }()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(zr); err != nil {
		t.Fatalf("%s %s : decompression : %v", c.nom, short8, err)
	}
	return buf.Bytes()
}

// charger pose sur `g` le canal fige d un build. ABSENT = ECHEC : un build qui perdrait un canal publierait un
// document sans son calque, et son golden d assemblage ne le dirait qu en le refigeant.
func (c canalFige) charger(t *testing.T, short8 string, g *FilmFacts) {
	t.Helper()
	r := &greader{b: c.lireLesOctets(t, short8)}
	c.lire(r, g)
	if r.err != nil || r.off != len(r.b) || !c.joue(g) {
		t.Fatalf("%s %s : relecture invalide (err %v, %d/%d octets lus, canal joue %v)", c.nom, short8, r.err,
			r.off, len(r.b), c.joue(g))
	}
}

// ecrireLeFichier ecrit le fichier d un canal par le codec de production et rend sa taille compressee.
func (c canalFige) ecrireLeFichier(t *testing.T, short8 string, g *FilmFacts) int {
	t.Helper()
	w := &gwriter{}
	c.ecrire(w, g)
	var out bytes.Buffer
	zw, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		t.Fatalf("gzip : %v", err)
	}
	if _, err := zw.Write(w.b); err != nil {
		t.Fatalf("gzip : %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip : %v", err)
	}
	if err := os.WriteFile(c.chemin(short8), out.Bytes(), 0o600); err != nil {
		t.Fatalf("ecriture %s : %v", c.chemin(short8), err)
	}
	return out.Len()
}

// chargerCanauxFigesDuBuild pose sur `g` les six canaux figes d un build.
func chargerCanauxFigesDuBuild(t *testing.T, short8 string, g *FilmFacts) {
	t.Helper()
	for _, c := range canauxFiges() {
		c.charger(t, short8, g)
	}
}

// suivreLesCanauxFiges fait suivre a `dst` les six canaux de `src` : ils voyagent hors du blob des entrees, donc des entrees
// relues d un aller-retour du blob ne les portent pas.
func suivreLesCanauxFiges(dst, src *FilmFacts) {
	dst.Repliques = src.Repliques
	dst.Gestures, dst.GestureStats = src.Gestures, src.GestureStats
	dst.Vitals, dst.VitalStats = src.Vitals, src.VitalStats
	dst.ProjectileAttaches, dst.ProjectileAttachStats = src.ProjectileAttaches, src.ProjectileAttachStats
	dst.Appearances, dst.AppearanceStats = src.Appearances, src.AppearanceStats
	dst.ControlHolds, dst.ControlHoldStats = src.ControlHolds, src.ControlHoldStats
}

// TestGoldenCanauxRegenerate : LA SEULE PORTE D ECRITURE des six canaux figes (cf. l en-tete).
func TestGoldenCanauxRegenerate(t *testing.T) {
	cache := os.Getenv(miniFilmCacheEnv)
	switch {
	case !*updateGolden:
		t.Skip("regeneration des canaux figes : passer -update (et " + miniFilmCacheEnv + ")")
	case cache == "":
		t.Skip("regeneration des canaux figes : " + miniFilmCacheEnv + " non defini")
	}
	tableChemin := os.Getenv(tableIdentitesEnv)
	if tableChemin == "" {
		t.Fatal("les films portent de vrais xuids : " + tableIdentitesEnv + " doit nommer la table original<TAB>fictif")
	}
	table := lireTableIdentites(t, tableChemin)
	for _, b := range goldenBuilds() {
		t.Run(b.Short8, func(t *testing.T) {
			entry, err := b.mapQuant(t)
			if err != nil {
				t.Fatalf("carte %q : %v", b.Map, err)
			}
			decodelock.PrendreEnAttendant(context.Background(), t, cacheDuDepot(t), "canaux-regenerate", b.Short8, 6*time.Hour)
			g, err := decodeFilmInputsForEntry(b.Short8, filepath.Join(cache, b.Short8), entry)
			if err != nil {
				t.Fatalf("decodage de %s : %v", b.Short8, err)
			}
			bilan := ""
			for _, c := range canauxFiges() {
				if c.remplacer != nil {
					if n, tous := c.remplacer(g, table), len(c.xuids(g)); n != tous {
						t.Fatalf("%s : %d xuid(s) sur %d que la table des identites ne connait pas", c.nom, tous-n, tous)
					}
				}
				bilan += "; " + c.nom + " " + strconv.Itoa(c.lectures(g)) + " lecture(s), " +
					strconv.Itoa(c.ecrireLeFichier(t, b.Short8, g)) + " octets"
			}
			t.Fatalf("REECRIT les canaux de %s%s — relancer sans -update pour verifier", b.Short8, bilan)
		})
	}
}

// TestGoldenCanauxPorteDesXuidsFictifs : aucun canal fige ne porte un xuid hors du registre des identifiants fictifs
// `testdata/IDENTITES.tsv` (le depot est public : jamais un vrai xuid), et aucun fichier decompresse ne porte une suite de
// seize chiffres ASCII.
func TestGoldenCanauxPorteDesXuidsFictifs(t *testing.T) {
	registre := registreIdentitesFictives(t)
	for _, b := range goldenBuilds() {
		for _, c := range canauxFiges() {
			t.Run(c.prefixe+"/"+b.Build+"/"+b.Short8, func(t *testing.T) {
				g := &FilmFacts{}
				c.charger(t, b.Short8, g)
				if c.xuids != nil {
					for _, x := range c.xuids(g) {
						if !registre[x] {
							t.Errorf("xuid %d hors du registre des identifiants fictifs", x)
						}
					}
				}
				if run := suiteDeChiffres(c.lireLesOctets(t, b.Short8)); run >= 16 {
					t.Errorf("le fichier porte une suite de %d chiffres ASCII : un identifiant de joueur ?", run)
				}
			})
		}
	}
}

// attenduCanal est ce que le jeu fige d un canal rend pour un build : les lectures du canal, et ce que le document en
// publie (un ou deux calques : les repliques et les annonces sont deux).
type attenduCanal struct {
	lectures int
	publie   [2]int
}

// verifierUnCanal est le test d un canal : pour chaque build, le canal relu porte les lectures figees, l assemblage en
// publie les calques figes, et COUPER la lecture (le canal vide, ses compteurs gardes) change ce que le document publie.
// C est la mutation du canal : un decodeur qui cesserait de lire ses messages rougit ici, build par build.
func verifierUnCanal(t *testing.T, c canalFige, attendus map[string]attenduCanal, publie func(ReplayDocument) [2]int,
	couper func(*FilmFacts)) {
	t.Helper()
	if len(attendus) != len(goldenBuilds()) {
		t.Fatalf("%s : %d build(s) figes, %d attendus", c.nom, len(attendus), len(goldenBuilds()))
	}
	lisantes, sautes := 0, 0
	for _, b := range goldenBuilds() {
		t.Run(b.Build+"/"+b.Short8, func(t *testing.T) {
			defer func() {
				if t.Skipped() {
					sautes++
				}
			}()
			g, entry := chargerGoldenBuild(t, b)
			want := attendus[b.Short8]
			if got := c.lectures(g); got != want.lectures {
				t.Errorf("%s lues : %d, figees %d", c.nom, got, want.lectures)
			}
			if got := publie(assemblerGoldenBuild(t, b, g, entry)); got != want.publie {
				t.Errorf("%s publie(es) par le document : %v, figees %v", c.nom, got, want.publie)
			}
			if want.lectures == 0 {
				return
			}
			lisantes++
			couper(g)
			if got := c.lectures(g); got != 0 {
				t.Fatalf("la coupe du canal %s laisse %d lecture(s)", c.nom, got)
			}
			if got := publie(assemblerGoldenBuild(t, b, g, entry)); got == want.publie {
				t.Errorf("le canal %s coupe publie encore %v : le document ne depend plus de sa lecture", c.nom, got)
			}
		})
	}
	if sautes == len(goldenBuilds()) {
		t.Skipf("%s : les donnees de l hote manquent, les %d build(s) se sautent : la garde des lectures ne se joue pas", c.nom, sautes)
	}
	if lisantes < 4 {
		t.Errorf("%s : %d build(s) seulement portent des lectures, le canal ne prouve plus rien", c.nom, lisantes)
	}
}
