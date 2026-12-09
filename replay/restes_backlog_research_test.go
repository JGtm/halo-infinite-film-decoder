//go:build research

package replay

// restes_backlog_research_test.go — QUATRE SONDES DU PARC POUR LES RESTES DU BACKLOG DU DECODEUR.
//
// Un film est decode une fois (le balayage vivant de `BuildFromFilm`, l'assemblage refait avec le fil des kills du film comme
// un hote le passe) et chaque sonde en lit ce qu'elle cherche. Sortie : le journal du test, sans xuid ni gamertag ; un film
// n'y figure que par son identifiant court (8 caracteres) et un joueur par son index de joueur du film (`filmIndex`).
//
//	fin-de-vie  (point 3 et 6 du lot) les montees du compteur de morts qu'aucune vie ne prend (`deathsWithoutLife`) et les
//	            vies de joueurs nommes finies `unknown` : pour chacune, la vie, ses bornes, l'horloge de manche autour de sa fin.
//	victimes    (point 5) les films dont aucune elimination n'a de victime : combien d'eliminations, de kills du fil, de kills
//	            du fil que l'hote aurait pu passer, et ce que le fil ajoute.
//	gestes      (points 7 et 8) les gestes sans index de joueur : genre, unite de l'en-tete, piste que la regle « unite vers
//	            piste » (slot = unite + 512) donne, humaine ou bot ; et, sur les gestes qui portent un joueur, l'accord de la
//	            regle avec cet index, avec pour temoin independant le tueur du kill du fil (killsource) qu'un coup de melee precede d'au plus 1 s.
//	            Les messages se lisent par un canal propre a la sonde, branche sur la distribution publique de la grammaire
//	            (le canal de production ne garde pas l'unite de l'en-tete) : un second parcours des entetes de trame.
//
// Il ne lit le parc que si DECODEUR_FILM_RACINE_DONNEES est posee (racine d'un depot qui porte
// `data/cache/film_facts/halo_infinite/<id>.filmfacts.bin` et `data/titles/halo_infinite/reference/map_quant_bounds.json`).
// L'archive des films n'est pas forcement sous cette racine : RESTES_CHUNKS donne le dossier qui porte `<id>/chunk_*`
// (defaut : `data/cache/film_chunks` sous la racine). Un film sans faits cuits est compte et saute (les faits ne servent qu'a
// trouver la carte du film). Un film a la fois, sous le verrou de decodage et le plafond memoire.
//
// RESTES_FILMS (optionnelle) : identifiants courts ou longs separes par des virgules ou des espaces ; seuls ces films sont lus.
// RESTES_MAX (optionnelle) borne le nombre de films lus. RESTES_SONDES (optionnelle) : sondes a jouer, separees par des
// virgules (defaut : les trois).
//
//	DECODEUR_FILM_RACINE_DONNEES=<racine> RESTES_CHUNKS=<dossier des films> RESTES_SONDES=gestes RESTES_FILMS=<id8>,<id8> CGO_ENABLED=0 \
//	  go test -tags research -count=1 -timeout 7200s -v -run '^TestRestesDuBacklog$' ./replay/

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/decodelock"
	"github.com/JGtm/halo-infinite-film-decoder/internal/depottest"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/killsource"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	lect "github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/memguard"
)

// restesFilm est ce qu'une sonde recoit d'un film : le document, le balayage et l'identite courte.
type restesFilm struct {
	id, build string
	doc       ReplayDocument
	in        FilmInputs
	kills     []killsource.Kill
	fil       []KillRef // le fil des kills en couples de xuid, tel que l'hote le passe (temoin des gestes)
	gestes    []gesteAvecUnite

	// Ce que les sondes de `restes_gestes_places_research_test.go` reprennent du balayage.
	film      *source.Film
	fc        *grammar.FilmContext
	entry     profile.MapQuantEntry
	profil    grammar.ProfilDeBalayage
	cuit      *rejeuCuit                           // le rejeu cuit dont le tableau des scores est refait (nil sans RESTES_REJEUX)
	filEcarte int                                  // kills du fil que l'hote n'aurait pas pu passer (tueur ou victime hors roster)
	assemble  func(string, Options) ReplayDocument // l'assembleur du balayage, pour refaire un document avec d'autres options
	score     *ScoreInput                          // l'entree du tableau des scores refaite (nil sans rejeu cuit)
}

// gesteAvecUnite est un geste lu avec la premiere reference de l'en-tete de son message (l'unite de l'auteur), que le canal de
// production ne garde pas : la sonde lit les messages par son propre canal, sans toucher au decodeur.
type gesteAvecUnite struct {
	ts     uint64
	joueur int8
	melee  bool
	unite  uint16
	aUnite bool
}

// canalDesGestesAvecUnite lit la vue A de chaque trame par la distribution publique de la grammaire ; il retire les copies d'un
// meme message dans une trame comme le canal de production (meme genre, meme auteur, memes references).
type canalDesGestesAvecUnite struct{ out []gesteAvecUnite }

func (c *canalDesGestesAvecUnite) Interets() []grammar.Interet { return nil }
func (c *canalDesGestesAvecUnite) Clore(grammar.BilanDeMarche) {}

func (c *canalDesGestesAvecUnite) Tete(p *lect.Paquet) {
	var vus []lect.MessageDeGeste
	for _, m := range p.VueA.Gestes {
		m.Debut = 0
		if slices.Contains(vus, m) {
			continue
		}
		vus = append(vus, m)
		g := gesteAvecUnite{ts: p.TS, joueur: m.Joueur, melee: m.Genre == grammar.GenreCorpsACorps}
		if m.Drapeaux&lect.GesteRef0 != 0 {
			g.unite, g.aUnite = m.Ref[0], true
		}
		c.out = append(c.out, g)
	}
}

func TestRestesDuBacklog(t *testing.T) {
	if os.Getenv(depottest.EnvRacineDonnees) == "" {
		t.Skipf("%s absente : instrument saute, aucune lecture du parc", depottest.EnvRacineDonnees)
	}
	racine := depottest.Racine(t)
	cache := filepath.Join(racine, "data", "cache")
	films := os.Getenv("RESTES_CHUNKS")
	if films == "" {
		films = filepath.Join(cache, "film_chunks")
	}
	faits := filepath.Join(cache, "film_facts", "halo_infinite")
	cat, err := profile.LoadMapQuantCatalog(filepath.Join(racine, "data", "titles", "halo_infinite", "reference", "map_quant_bounds.json"))
	if err != nil {
		t.Fatalf("catalogue de bornes : %v", err)
	}
	entrees, err := os.ReadDir(films)
	if err != nil {
		t.Fatalf("dossier des films : %v", err)
	}
	filtre := map[string]bool{}
	for _, id := range strings.FieldsFunc(os.Getenv("RESTES_FILMS"), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		filtre[id] = true
	}
	limite := len(entrees)
	if v, err := strconv.Atoi(os.Getenv("RESTES_MAX")); err == nil && v > 0 {
		limite = v
	}
	sondes := map[string]bool{"fin-de-vie": true, "victimes": true, "gestes": true}
	if v := os.Getenv("RESTES_SONDES"); v != "" {
		sondes = map[string]bool{}
		for _, s := range strings.Split(v, ",") {
			sondes[strings.TrimSpace(s)] = true
		}
	}
	decodelock.Prendre(t, cache, "restes-backlog", "parc")
	decodelock.BaisserLaPriorite(t, "restes-backlog")
	garde := memguard.Arm(t.Context(), "restes-backlog", 3,
		func(pic uint64) { panic(fmt.Sprintf("plafond memoire franchi : %d", pic)) })
	defer garde.Disarm()

	cumul := &restesCumul{}
	lus, sansFaits, refuses := 0, 0, 0
	for _, e := range entrees {
		if !e.IsDir() || lus >= limite {
			continue
		}
		id := e.Name()
		court := idCourtDeConcordance(id)
		if len(filtre) > 0 && !filtre[court] && !filtre[id] {
			continue
		}
		entry, ok := carteDuFilmConcordance(cat, faits, id)
		if !ok {
			sansFaits++
			continue
		}
		film, err := source.LoadDir(filepath.Join(films, id), nil)
		if err != nil {
			refuses++
			t.Logf("film %s : illisible", court)
			continue
		}
		rf, err := restesDecoder(t.Context(), id, film, entry, cuitDuFilm(t, court))
		if err != nil {
			refuses++
			t.Logf("film %s : %v", court, err)
			continue
		}
		lus++
		if sondes["fin-de-vie"] {
			t.Log(sondeFinDeVie(rf, cumul))
		}
		if sondes["victimes"] {
			t.Log(sondeVictimes(rf, cumul))
		}
		if sondes["gestes"] {
			t.Log(sondeGestes(rf, cumul))
		}
		for nom, sonde := range sondesDeLaSuite {
			if sondes[nom] {
				t.Log(sonde(rf))
			}
		}
	}
	t.Logf("\nfilms lus %d, sans faits cuits (saut) %d, refuses %d\n%s", lus, sansFaits, refuses, cumul.resume())
}

// restesDecoder balaye un film comme `BuildFromFilmAvecFaits`, garde le balayage vivant, assemble le document sans le fil
// des kills, decode le fil (`killsource`) pour en faire les couples que l'hote passe, puis assemble le document avec eux.
func restesDecoder(ctx context.Context, id string, film *source.Film, entry profile.MapQuantEntry, cuit *rejeuCuit) (restesFilm, error) {
	opt := Options{MapQuant: &entry, Fallbacks: fallback.NouveauCompteur()}
	opt.Score = cuit.scoreRefait(film, id)
	opt.ReplisHorsBalayage.Consultations = opt.enregistreurDesConsultations()
	opt.Flag.Scripts = ScriptsDuFilm(film)
	fc := grammar.NewFilmContextForMap(film, opt.MapQuant, decoupageForce(opt))
	poserLesFils(fc, opt.Vitesse)
	fc.PoserLeSuiviDuCalcul(suiviDuCalculDe(ctx))
	poserProfilPuisCarte(ctx, fc, id, opt)
	opt.FilmIdentity = identiteDuFilm(fc)
	s, err := scanFilmInputs(ctx, id, film, fc, opt)
	if err != nil {
		return restesFilm{}, fmt.Errorf("balayage refuse : %w", err)
	}
	out := restesFilm{id: idCourtDeConcordance(id), build: "(build illisible)", in: s.in,
		film: film, fc: fc, entry: entry, cuit: cuit, assemble: s.assembler, score: opt.Score}
	if reg, ok := grammar.FilmRegistryChunk(film); ok {
		if ident, err := grammar.ReadFilmIdentity(reg); err == nil && ident.Build != "" {
			out.build = ident.Build
		}
	}
	doc := s.assembler("halo_infinite", opt)
	if doc.OriginMs == nil || doc.FrameIntervalMS <= 0 {
		return restesFilm{}, fmt.Errorf("document sans origine")
	}
	ko := killsource.DefaultOptions()
	ko.Carte = &entry
	res, err := killsource.Decode(ctx, id, film, &ko)
	if err != nil {
		return restesFilm{}, fmt.Errorf("fil des kills refuse : %w", err)
	}
	out.kills = res.Kills
	out.profil = res.ProfilCalibre
	noms := nomsAuRoster(doc.Roster)
	mk := MatchKillsInput{Read: true}
	for _, k := range res.Kills {
		tueur, okT := noms[k.Feed.Killer]
		victime, okV := noms[k.Victim]
		a, errA := strconv.ParseUint(tueur, 10, 64)
		b, errB := strconv.ParseUint(victime, 10, 64)
		if !k.Feed.Present || k.Feed.Killer == "" || !okT || !okV || errA != nil || errB != nil {
			mk.Dropped++
			continue
		}
		mk.Kills = append(mk.Kills, KillRef{KillerXUID: a, VictimXUID: b, TimeMS: int64(k.TimeMS)})
	}
	opt.MatchKills = mk
	out.filEcarte = mk.Dropped
	out.fil = mk.Kills
	out.doc = s.assembler("halo_infinite", opt)
	canal := &canalDesGestesAvecUnite{}
	if err := grammar.Distribuer(grammar.NewFilmContextForMap(film, &entry, nil), canal); err != nil {
		return restesFilm{}, fmt.Errorf("lecture des gestes refusee : %w", err)
	}
	out.gestes = canal.out
	return out, nil
}

// restesCumul porte les comptes que chaque sonde additionne sur le parc.
type restesCumul struct {
	finDeVie  map[string]int // build -> films avec au moins une montee sans vie
	unknown   map[string]int // build -> vies unknown de joueurs nommes
	vies      map[string]int // build -> vies de joueurs nommes
	victimes0 []string
	gestes    map[string]int // « build|genre|rubrique » -> compte
}

func (c *restesCumul) ajouter(m *map[string]int, k string, n int) {
	if *m == nil {
		*m = map[string]int{}
	}
	(*m)[k] += n
}

func (c *restesCumul) resume() string {
	var b strings.Builder
	rendre := func(titre string, m map[string]int) {
		if len(m) == 0 {
			return
		}
		cles := make([]string, 0, len(m))
		for k := range m {
			cles = append(cles, k)
		}
		sort.Strings(cles)
		fmt.Fprintf(&b, "%s\n", titre)
		for _, k := range cles {
			fmt.Fprintf(&b, "  %s\t%d\n", k, m[k])
		}
	}
	rendre("films avec une montee du compteur de morts sans vie, par build", c.finDeVie)
	rendre("vies de joueurs nommes, par build", c.vies)
	rendre("dont unknown, par build", c.unknown)
	rendre("gestes (build|genre|rubrique)", c.gestes)
	if len(c.victimes0) > 0 {
		fmt.Fprintf(&b, "films sans aucune victime d'elimination : %s\n", strings.Join(c.victimes0, " "))
	}
	return b.String()
}

// indexDuJoueur : xuid du document -> index de joueur du film (le seul nom d'un joueur dans cette sortie).
func indexDuJoueur(doc *ReplayDocument) map[string]int {
	out := map[string]int{}
	for _, e := range doc.Roster {
		if e.XUID != "" {
			out[e.XUID] = e.FilmIndex
		}
	}
	return out
}

// sondeFinDeVie : points 3 et 6.
func sondeFinDeVie(f restesFilm, c *restesCumul) string {
	doc := &f.doc
	var b strings.Builder
	fmt.Fprintf(&b, "film %s (%s) fin de vie", f.id, f.build)
	if doc.Coverage == nil || doc.Coverage.Tracks == nil || doc.Coverage.Tracks.EndCauses == nil {
		return b.String() + " : aucune couverture des causes"
	}
	cov := doc.Coverage.Tracks.EndCauses
	fmt.Fprintf(&b, " : killed %d died %d left %d roundEnd %d filmEnd %d unknown %d (sans ligne %d) deathsWithoutLife %d, %d images au pas de %d ms\n",
		cov.Killed, cov.Died, cov.Left, cov.RoundEnd, cov.FilmEnd, cov.Unknown, cov.UnknownNoCounter, cov.DeathsWithoutLife,
		doc.FrameCount, doc.FrameIntervalMS)
	idx := indexDuJoueur(doc)
	parJoueur := map[string][]int{}
	for i, tr := range doc.Tracks {
		if tr.XUID != "" {
			parJoueur[tr.XUID] = append(parJoueur[tr.XUID], i)
			c.ajouter(&c.vies, f.build, 1)
		}
	}
	if cov.DeathsWithoutLife > 0 {
		c.ajouter(&c.finDeVie, f.build, 1)
		if doc.ScoreTimeline != nil {
			for _, p := range doc.ScoreTimeline.Players {
				montees := monteesDuCompteur(p.Deaths.Total)
				prises := 0
				for _, i := range parJoueur[p.XUID] {
					if doc.Tracks[i].EndCause == EndCauseKilled || doc.Tracks[i].EndCause == EndCauseDied {
						prises++
					}
				}
				if len(montees) <= prises {
					continue
				}
				fmt.Fprintf(&b, "  joueur %d : %d montees du compteur, %d vies mortes ; montees aux images %v\n", idx[p.XUID], len(montees), prises, montees)
				for _, i := range parJoueur[p.XUID] {
					tr := doc.Tracks[i]
					fmt.Fprintf(&b, "    vie images %d a %d, fin lue %d, raison %q, cause %s\n", tr.StartFrame, tr.EndFrame, finLueDeLaVie(tr), tr.EndReason, tr.EndCause)
				}
			}
		}
	}
	for i, tr := range doc.Tracks {
		if tr.XUID == "" || tr.EndCause != EndCauseUnknown {
			continue
		}
		c.ajouter(&c.unknown, f.build, 1)
		fin := finLueDeLaVie(tr)
		fmt.Fprintf(&b, "  unknown : joueur %d, vie %d sur %d, images %d a %d, fin lue %d (%d avant la fin du film), raison %q, horloge a la fin arretee=%v\n",
			idx[tr.XUID], rangDeLaVie(doc, parJoueur[tr.XUID], i)+1, len(parJoueur[tr.XUID]), tr.StartFrame, tr.EndFrame, fin,
			doc.FrameCount-1-fin, tr.EndReason, horlogeArreteeA(doc.RoundClock, fin))
		fmt.Fprintf(&b, "    horloge autour de la fin :")
		for _, s := range doc.RoundClock {
			if s.T >= fin-90 && s.T <= fin+90 {
				fmt.Fprintf(&b, " [t=%d reste=%.0f limite=%.0f etat=%d]", s.T, s.Left, s.Limit, s.State)
			}
		}
		fmt.Fprintln(&b)
	}
	return b.String()
}

// rangDeLaVie : le rang (depuis 0) de la piste `i` parmi celles de son joueur, dans l'ordre des images de debut.
func rangDeLaVie(doc *ReplayDocument, pistes []int, i int) int {
	rang := 0
	for _, k := range pistes {
		if doc.Tracks[k].StartFrame < doc.Tracks[i].StartFrame {
			rang++
		}
	}
	return rang
}

// sondeVictimes : point 5.
func sondeVictimes(f restesFilm, c *restesCumul) string {
	doc := &f.doc
	if doc.Coverage == nil || doc.Coverage.Eliminations == nil {
		return fmt.Sprintf("film %s (%s) victimes : aucun calque d'eliminations", f.id, f.build)
	}
	e := doc.Coverage.Eliminations
	humains := 0
	for _, k := range f.kills {
		if k.Feed.Present && k.Feed.Killer != "" {
			humains++
		}
	}
	ligne := fmt.Sprintf("film %s (%s) victimes : %d eliminations, %d avec victime (dont %d par le fil), %d ambigues, %d ambigues au fil, "+
		"tueur bot %d, victime bot %d, fil lu=%v ; kills decodes %d dont %d avec un tueur au fil", f.id, f.build, e.Eliminations,
		e.WithVictim, e.VictimFeed, e.VictimAmbiguous, e.VictimFeedAmbiguous, e.BotEliminations, e.VictimPlaces, e.FeedRead, len(f.kills), humains)
	if e.Eliminations > 0 && e.WithVictim == 0 {
		c.victimes0 = append(c.victimes0, f.id)
		ligne += "  <- AUCUNE VICTIME"
	}
	return ligne
}

// sondeGestes : points 7 et 8.
func sondeGestes(f restesFilm, c *restesCumul) string {
	doc := &f.doc
	if len(f.gestes) == 0 {
		return fmt.Sprintf("film %s (%s) gestes : aucun lu", f.id, f.build)
	}
	filmIndex := map[int]string{} // index de joueur du film -> xuid
	for _, e := range doc.Roster {
		if e.XUID != "" {
			filmIndex[e.FilmIndex] = e.XUID
		}
	}
	idx := indexDuJoueur(doc)
	cle := func(genre, rubrique string) string { return f.build + "|" + genre + "|" + rubrique }
	var b strings.Builder
	fmt.Fprintf(&b, "film %s (%s) gestes : %d lus", f.id, f.build, len(f.gestes))
	paires := map[[2]int]int{} // (index du geste, index du proprietaire de la piste) -> gestes en desaccord
	var temoin [3]int          // desaccords departages : l'index du geste, la regle, aucun des deux
	var controle [2]int        // accords departages : tueur = auteur du geste, autre
	fil, _ := feedDuMatch(MatchKillsInput{Read: true, Kills: f.fil}, doc.OriginMs, doc.FrameIntervalMS)
	avecJoueur, desaccords := 0, 0
	for _, g := range f.gestes {
		genre := "melee"
		if !g.melee {
			genre = "lancer"
		}
		if !g.aUnite {
			c.ajouter(&c.gestes, cle(genre, "sans unite lisible"), 1)
			continue
		}
		t, ok := frameDuGeste(doc, premierPaquetUS(f.in.Positions), g.ts)
		piste := pisteDeLUnite(doc, g.unite, t)
		proprietaire := "aucune piste"
		switch {
		case !ok:
			proprietaire = "hors axe"
		case piste != nil && piste.XUID != "":
			proprietaire = "humain"
		case piste != nil:
			proprietaire = "bot"
		}
		if g.joueur == lect.RefAbsente {
			c.ajouter(&c.gestes, cle(genre, "sans joueur, piste "+proprietaire), 1)
			continue
		}
		if piste == nil || piste.XUID == "" {
			c.ajouter(&c.gestes, cle(genre, "avec joueur, piste "+proprietaire), 1)
			continue
		}
		c.ajouter(&c.gestes, cle(genre, "avec joueur, piste humaine"), 1)
		auteur := filmIndex[int(g.joueur)]
		avecJoueur++
		if auteur == piste.XUID {
			c.ajouter(&c.gestes, cle(genre, "accord de la regle"), 1)
			if tueur := tueurDuFilApresLeCoup(fil, t, doc.FrameIntervalMS); genre == "melee" && ok && tueur != "" {
				if tueur == auteur {
					controle[0]++
				} else {
					controle[1]++
				}
			}
			continue
		}
		desaccords++
		c.ajouter(&c.gestes, cle(genre, "desaccord de la regle"), 1)
		paires[[2]int{int(g.joueur), idx[piste.XUID]}]++
		if genre == "melee" {
			switch tueur := tueurDuFilApresLeCoup(fil, t, doc.FrameIntervalMS); {
			case !ok || tueur == "":
			case tueur == auteur:
				temoin[0]++
			case tueur == piste.XUID:
				temoin[1]++
			default:
				temoin[2]++
			}
		}
	}
	fmt.Fprintf(&b, "\n  RESTES_PAR_FILM film=%s build=%s desaccords=%d avec_joueur=%d", f.id, f.build, desaccords, avecJoueur)
	fmt.Fprintf(&b, "\n  controle (accords suivis d'un kill du fil dans la seconde) : tueur = auteur du geste %d, autre %d", controle[0], controle[1])
	c.ajouter(&c.gestes, f.build+"|melee|controle : accord, tueur = auteur", controle[0])
	c.ajouter(&c.gestes, f.build+"|melee|controle : accord, tueur autre", controle[1])
	if len(paires) > 0 {
		cles := make([][2]int, 0, len(paires))
		for k := range paires {
			cles = append(cles, k)
		}
		slices.SortFunc(cles, func(x, y [2]int) int { return paires[y] - paires[x] })
		fmt.Fprintf(&b, "\n  desaccords (index du geste -> index du proprietaire de la piste : gestes) :")
		for _, k := range cles {
			fmt.Fprintf(&b, " %d->%d:%d", k[0], k[1], paires[k])
		}
		fmt.Fprintf(&b, "\n  coups de melee en desaccord suivis d'un kill du fil dans la seconde : tueur = index du geste %d, tueur = proprietaire de la piste %d, ni l'un ni l'autre %d",
			temoin[0], temoin[1], temoin[2])
		c.ajouter(&c.gestes, f.build+"|melee|temoin : tueur = index du geste", temoin[0])
		c.ajouter(&c.gestes, f.build+"|melee|temoin : tueur = piste de la regle", temoin[1])
		c.ajouter(&c.gestes, f.build+"|melee|temoin : ni l'un ni l'autre", temoin[2])
	}
	return b.String()
}

// frameDuGeste pose un geste sur l'axe du document, comme le calque des gestes.
func frameDuGeste(doc *ReplayDocument, origine, ts uint64) (int, bool) {
	if doc.OriginMs == nil || doc.FrameIntervalMS <= 0 {
		return 0, false
	}
	t, refus := frameDeLAction(ts, axeDeFrames{origin: origine, step: uint64(doc.FrameIntervalMS) * 1000, frames: doc.FrameCount})
	return t, refus == refusAucun
}

// pisteDeLUnite : la piste que la regle « unite vers piste » designe a l'image `t` (slot = unite + 512, image dans les bornes
// de la piste a une image pres), nil sans piste.
func pisteDeLUnite(doc *ReplayDocument, unite uint16, t int) *Track {
	for i := range doc.Tracks {
		tr := &doc.Tracks[i]
		if tr.Slot == uint32(unite)+decalageDesSlotsDUnite && t >= tr.StartFrame && (tr.EndFrame == 0 || t <= tr.EndFrame+1) {
			return tr
		}
	}
	return nil
}

// fenetreTemoinMS est la fenetre, apres un coup de melee, ou le kill du fil est pris pour son resultat.
const fenetreTemoinMS = 1000

// tueurDuFilApresLeCoup rend le tueur (xuid) du premier kill du fil dont l'image tombe de `t` a `t` + fenetreTemoinMS, vide sinon.
func tueurDuFilApresLeCoup(fil []feedKill, t, frameIntervalMS int) string {
	fenetre := fenetreTemoinMS / max(frameIntervalMS, 1)
	for _, k := range fil {
		if k.T >= t && k.T <= t+fenetre {
			return k.Killer
		}
	}
	return ""
}
