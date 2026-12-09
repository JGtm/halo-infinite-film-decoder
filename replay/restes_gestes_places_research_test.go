//go:build research

package replay

// restes_gestes_places_research_test.go — SONDES DE LA SUITE DES RESTES DU BACKLOG (points 3, 5, 6, 8, 9).
//
// Elles se branchent sur `TestRestesDuBacklog` (restes_backlog_research_test.go) : meme decodage d'un film a la fois, meme
// verrou, memes variables (DECODEUR_FILM_RACINE_DONNEES, RESTES_CHUNKS, RESTES_FILMS, RESTES_MAX), et RESTES_SONDES nomme celles
// a jouer. Le journal ne porte ni xuid ni gamertag : un film par son identifiant court, un joueur par son index de joueur du film.
//
//	places        (point 8) l'auteur d'un geste de melee ou de lancer, resolu de QUATRE facons et confronte a la piste que la regle
//	              « unite vers piste » designe : index = `filmIndex` unique (la sonde `gestes`), index = `filmIndex` a l'instant
//	              (la resolution de production des touches, `xuidALaFrame`), index = PLACE (`roster[].seat`, a l'instant), index =
//	              rang dans la table du film. Pour chaque paire « index du geste -> index du proprietaire », les entrees du roster
//	              qui portent cet index comme index et comme place, et leurs presences.
//	corps         (points 3 et 6) pour chaque montee du compteur de morts qu'aucune vie ne prend : sa place parmi les vies du joueur ;
//	              pour chaque vie `unknown` d'un joueur a ligne : ce que le film ecrit du corps de son slot (lectures de commande et
//	              suppressions) et la branche de `finDeLaPiste` qui a laisse sa fin vide.
//	victimes-bis  (point 5) ce que le document dit des sources de victime : actions de score, fil lu, kills du fil ecartes.
//	portages      (point 9) les portages du drapeau par joueur : le document assemble par la cuisson contre `PortagesAuSync`, sur les
//	              MEMES lectures du film et a la meme version du decodeur.
//
// LE TABLEAU DES SCORES. Les points 3, 5 et 6 lisent `scoreTimeline`, que l'hote fournit (`Options.Score`, avec les lignes de la
// feuille de match). Sans lui le document n'a ni compteur de morts ni eliminations. RESTES_REJEUX donne le dossier des rejeux
// CUITS (`<id8>.json.gz`, par exemple `data/cache/replays/halo_infinite`) : la sonde y reprend les totaux finaux (frags, morts,
// assistances) pour refaire `Lines`, les camps du roster pour `TeamByXUID`, les scores d'equipe et la cible, et lit les
// enregistrements du film elle-meme. Le rejeu cuit n'est qu'une SOURCE DE LIGNES : tout le reste est recalcule par la branche.
// Controle a lire d'abord : le champ « ctrl » de chaque ligne `corps` compare les causes de fin refaites a celles du rejeu cuit.

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// sondesDeLaSuite : les sondes de ce fichier, par nom de RESTES_SONDES.
var sondesDeLaSuite = map[string]func(restesFilm) string{
	"places": sondePlaces, "corps": sondeCorps, "victimes-bis": sondeVictimesBis, "portages": sondePortages,
}

// rejeuCuit est ce que la sonde reprend d'un rejeu cuit : les lignes du tableau et les camps.
type rejeuCuit struct {
	Roster        []RosterEntry  `json:"roster"`
	ScoreTimeline *ScoreTimeline `json:"scoreTimeline"`
	Coverage      *Coverage      `json:"coverage"`
}

// cuitDuFilm lit le rejeu cuit de l'identifiant court `court` sous RESTES_REJEUX ; nil sans la variable ou sans fichier.
func cuitDuFilm(t *testing.T, court string) *rejeuCuit {
	dossier := os.Getenv("RESTES_REJEUX")
	if dossier == "" {
		return nil
	}
	fh, err := os.Open(filepath.Join(dossier, court+".json.gz"))
	if err != nil {
		t.Logf("film %s : pas de rejeu cuit (%v) : tableau des scores absent", court, err)
		return nil
	}
	defer fh.Close()
	zr, err := gzip.NewReader(fh)
	if err != nil {
		t.Logf("film %s : rejeu cuit illisible (%v)", court, err)
		return nil
	}
	defer zr.Close()
	var c rejeuCuit
	if err := json.NewDecoder(zr).Decode(&c); err != nil {
		t.Logf("film %s : rejeu cuit illisible (%v)", court, err)
		return nil
	}
	return &c
}

// dernierTotal rend la derniere valeur d'une courbe cumulee.
func dernierTotal(s ScoreSeries) int {
	if len(s.Total) == 0 {
		return 0
	}
	return s.Total[len(s.Total)-1].V
}

// lignes rend la feuille de match refaite des totaux finaux du rejeu cuit.
func (c *rejeuCuit) lignes() []types.PlayerLine {
	if c == nil || c.ScoreTimeline == nil {
		return nil
	}
	out := make([]types.PlayerLine, 0, len(c.ScoreTimeline.Players))
	for _, p := range c.ScoreTimeline.Players {
		out = append(out, types.PlayerLine{XUID: p.XUID, Kills: dernierTotal(p.Kills), Deaths: dernierTotal(p.Deaths), Assists: dernierTotal(p.Assists)})
	}
	return out
}

// equipes rend le camp de chaque joueur du roster du rejeu cuit.
func (c *rejeuCuit) equipes() map[string]int {
	out := map[string]int{}
	if c == nil {
		return out
	}
	for _, e := range c.Roster {
		if e.XUID != "" && e.Team != nil && *e.Team >= 0 {
			out[e.XUID] = *e.Team
		}
	}
	return out
}

// scoreRefait rend l'entree du tableau des scores de l'hote, refaite : enregistrements lus dans le film, lignes du rejeu cuit.
// Nil sans rejeu cuit : le document n'a alors pas de tableau.
func (c *rejeuCuit) scoreRefait(film *source.Film, id string) *ScoreInput {
	if c == nil || c.ScoreTimeline == nil {
		return nil
	}
	recs, tronque, _, _ := objectives.StatRecordsAvecReplis(film, id)
	in := &ScoreInput{Records: recs, Lines: c.lignes(), TeamByXUID: c.equipes(), Truncated: tronque}
	var scores [2]int
	vus := 0
	for _, tm := range c.ScoreTimeline.Teams {
		if tm.TeamID != nil && *tm.TeamID >= 0 && *tm.TeamID < 2 && len(tm.Total) > 0 {
			scores[*tm.TeamID] = tm.Total[len(tm.Total)-1].V
			vus++
		}
	}
	if vus == 2 {
		in.TeamScores = &scores
	}
	if c.ScoreTimeline.TargetScore != nil {
		in.TargetScore = *c.ScoreTimeline.TargetScore
	}
	return in
}

// presenceCourte rend les intervalles de presence d'une entree, en images.
func presenceCourte(e RosterEntry) string {
	var p []string
	for _, iv := range e.Presence {
		fin := iv.To
		if iv.ToMax != nil && *iv.ToMax > fin {
			fin = *iv.ToMax
		}
		p = append(p, fmt.Sprintf("%d-%d", iv.From, fin))
	}
	return strings.Join(p, ",")
}

// resume d'une entree du roster : index, place, source de la place, presences. Aucun nom.
func resumeEntree(e RosterEntry) string {
	nature := "H"
	if e.Bot {
		nature = "B"
	}
	return fmt.Sprintf("%s[idx %d place %d %s pres %s]", nature, e.FilmIndex, e.Seat, e.SeatSource, presenceCourte(e))
}

// issueDeGeste range la resolution d'un geste par une methode : accord, desaccord ou sans resultat.
type issueDeGeste [3]int

func (o *issueDeGeste) compter(auteur, proprietaire string) {
	switch {
	case auteur == "":
		o[2]++
	case auteur == proprietaire:
		o[0]++
	default:
		o[1]++
	}
}

// sondePlaces : point 8.
func sondePlaces(f restesFilm) string {
	doc := &f.doc
	var b strings.Builder
	ft := f.in.FilmTable
	rangs := make([]int, 0, len(ft.Seats))
	for _, s := range ft.Seats {
		rangs = append(rangs, s.FilmIndex)
	}
	fmt.Fprintf(&b, "film %s (%s) places : table du film refus=%q lue=%v occupes=%d vacants=%d vacantIntercale=%v rangs=%v",
		f.id, f.build, ft.Refusal, ft.Lue(), ft.Occupied, ft.Vacant, ft.InterleavedVacant, rangs)
	if doc.Identity != nil {
		fmt.Fprintf(&b, "\n  couverture de la table composee : %+v", doc.Identity.Coverage.FilmTable)
	}
	if doc.Coverage != nil && doc.Coverage.Seats != nil {
		fmt.Fprintf(&b, "\n  couverture des places : %+v", *doc.Coverage.Seats)
	}
	humains := humainsParIndex(doc.Roster)
	parPlace := map[int][]RosterEntry{}
	for _, e := range doc.Roster {
		if !e.Bot && e.XUID != "" {
			parPlace[e.Seat] = append(parPlace[e.Seat], e)
		}
	}
	statique := map[int]string{}
	for _, e := range doc.Roster {
		if e.XUID != "" {
			statique[e.FilmIndex] = e.XUID
		}
	}
	idx := indexDuJoueur(doc)
	var r1, r2, r3, r4 issueDeGeste
	type paire struct {
		n, accord, premier, dernier int
	}
	paires := map[[2]int]*paire{}
	accordsParIndex := map[int]int{}
	matrice := map[[2]int]int{} // (index du geste, index du proprietaire de la piste) -> gestes, accords compris
	extrait := map[int][2]int{} // index du geste -> premiere et derniere image de ses gestes
	origine := premierPaquetUS(f.in.Positions)
	for _, g := range f.gestes {
		if !g.aUnite || g.joueur < 0 {
			continue
		}
		t, ok := frameDuGeste(doc, origine, g.ts)
		if !ok {
			continue
		}
		piste := pisteDeLUnite(doc, g.unite, t)
		if piste == nil || piste.XUID == "" {
			continue
		}
		i := int(g.joueur)
		matrice[[2]int{i, idx[piste.XUID]}]++
		if e, vu := extrait[i]; vu {
			extrait[i] = [2]int{min(e[0], t), max(e[1], t)}
		} else {
			extrait[i] = [2]int{t, t}
		}
		r1.compter(statique[i], piste.XUID)
		a2, res := xuidALaFrame(humains, i, t)
		if res != destinataireResolu {
			a2 = ""
		}
		r2.compter(a2, piste.XUID)
		a3 := ""
		n3 := 0
		for _, e := range parPlace[i] {
			if presentALaFrame(e, t) {
				a3, n3 = e.XUID, n3+1
			}
		}
		if n3 != 1 {
			a3 = ""
		}
		r3.compter(a3, piste.XUID)
		a4 := ""
		if i < len(ft.Seats) {
			a4 = strconv.FormatUint(ft.Seats[i].XUID, 10)
		}
		r4.compter(a4, piste.XUID)
		if a2 == piste.XUID {
			accordsParIndex[i]++
			continue
		}
		k := [2]int{i, idx[piste.XUID]}
		p := paires[k]
		if p == nil {
			p = &paire{premier: t, dernier: t}
			paires[k] = p
		}
		p.n++
		p.premier, p.dernier = min(p.premier, t), max(p.dernier, t)
		if a3 == piste.XUID {
			p.accord++
		}
	}
	fmt.Fprintf(&b, "\n  PLACES_PAR_FILM film=%s build=%s [accord desaccord sans-resultat] index-unique=%v index-a-l-instant=%v place=%v rang-de-table=%v",
		f.id, f.build, r1, r2, r3, r4)
	b.WriteString(matriceDesPaires(doc, matrice, extrait))
	cles := make([][2]int, 0, len(paires))
	for k := range paires {
		cles = append(cles, k)
	}
	sort.Slice(cles, func(x, y int) bool { return paires[cles[x]].n > paires[cles[y]].n })
	for rang, k := range cles {
		if rang >= 4 {
			break
		}
		p := paires[k]
		fmt.Fprintf(&b, "\n  paire %d->%d : %d gestes en desaccord aux images %d a %d, dont %d que la place resout au proprietaire ; gestes de l'index %d qui s'accordent : %d",
			k[0], k[1], p.n, p.premier, p.dernier, p.accord, k[0], accordsParIndex[k[0]])
		var porteIndex, porteLaPlace, proprio []string
		for _, e := range doc.Roster {
			switch {
			case e.FilmIndex == k[0]:
				porteIndex = append(porteIndex, resumeEntree(e))
			case e.Seat == k[0]:
				porteLaPlace = append(porteLaPlace, resumeEntree(e))
			}
			if e.FilmIndex == k[1] {
				proprio = append(proprio, resumeEntree(e))
			}
		}
		fmt.Fprintf(&b, "\n    entrees d'index %d : %s ; entrees de place %d (autre index) : %s ; proprietaire : %s",
			k[0], strings.Join(porteIndex, " "), k[0], strings.Join(porteLaPlace, " "), strings.Join(proprio, " "))
	}
	return b.String()
}

// sondeCorps : points 3 et 6.
func sondeCorps(f restesFilm) string {
	doc := &f.doc
	diagScore := f.diagnosticDuScore()
	var b strings.Builder
	cov := (*EndCauseCoverage)(nil)
	if doc.Coverage != nil && doc.Coverage.Tracks != nil {
		cov = doc.Coverage.Tracks.EndCauses
	}
	if cov == nil || !cov.DeathsRead {
		return fmt.Sprintf("film %s (%s) corps : tableau des scores absent ; %s", f.id, f.build, diagScore)
	}
	fmt.Fprintf(&b, "film %s (%s) corps : refait killed %d died %d left %d roundEnd %d filmEnd %d unknown %d (sans ligne %d) deathsWithoutLife %d",
		f.id, f.build, cov.Killed, cov.Died, cov.Left, cov.RoundEnd, cov.FilmEnd, cov.Unknown, cov.UnknownNoCounter, cov.DeathsWithoutLife)
	if f.cuit != nil && f.cuit.Coverage != nil && f.cuit.Coverage.Tracks != nil && f.cuit.Coverage.Tracks.EndCauses != nil {
		c := f.cuit.Coverage.Tracks.EndCauses
		fmt.Fprintf(&b, "\n  ctrl rejeu cuit : killed %d died %d left %d roundEnd %d filmEnd %d unknown %d deathsWithoutLife %d",
			c.Killed, c.Died, c.Left, c.RoundEnd, c.FilmEnd, c.Unknown, c.DeathsWithoutLife)
	}
	idx := indexDuJoueur(doc)
	fen := framesOfMS(deathCounterWindowMS, doc.FrameIntervalMS)
	parJoueur := map[string][]int{}
	for i, tr := range doc.Tracks {
		if tr.XUID != "" {
			parJoueur[tr.XUID] = append(parJoueur[tr.XUID], i)
		}
	}
	pris := make([]bool, len(doc.Tracks))
	if doc.ScoreTimeline != nil {
		for _, p := range doc.ScoreTimeline.Players {
			for _, m := range monteesDuCompteur(p.Deaths.Total) {
				best := -1
				for _, i := range parJoueur[p.XUID] {
					d := abs(finLueDeLaVie(doc.Tracks[i]) - m)
					if !pris[i] && d <= fen && (best < 0 || d < abs(finLueDeLaVie(doc.Tracks[best])-m)) {
						best = i
					}
				}
				if best >= 0 {
					pris[best] = true
					continue
				}
				fmt.Fprintf(&b, "\n  montee sans vie : joueur %d image %d (fenetre %d images) ; %s", idx[p.XUID], m, fen, situerLaMontee(doc, parJoueur[p.XUID], pris, m))
			}
		}
	}
	p := LecturesDePresence{Controls: f.in.UnitControls, Deletions: f.in.BipedDeletions}
	origine, pas := premierPaquetUS(f.in.Positions), uint64(doc.FrameIntervalMS)*1000
	corps := corpsDeCommandeParSlot(p, origine, pas)
	for i, tr := range doc.Tracks {
		if tr.XUID == "" || tr.EndCause != EndCauseUnknown {
			continue
		}
		var c LifeEndCoverage
		suivante := suivanteDuSlot(doc.Tracks, i)
		fin := finDeLaPiste(corps[tr.Slot], tr.StartFrame, suivante, doc.FrameCount, &c)
		branche := fmt.Sprintf("%+v", c)
		fmt.Fprintf(&b, "\n  unknown : joueur %d images %d a %d (%d avant la fin du film), raison %q, branche de fin de corps %s, ouverte a la fin du film=%v ; corps du slot autour :",
			idx[tr.XUID], tr.StartFrame, tr.EndFrame, doc.FrameCount-1-tr.EndFrame, tr.EndReason, branche, fin.ouverteALaFin)
		for _, c := range corps[tr.Slot] {
			if c.fin >= tr.StartFrame-30 && c.ouvert <= tr.EndFrame+30 {
				fmt.Fprintf(&b, " [ouvert %d idx %d fin %d nature %d]", c.ouvert, c.joueur, c.fin, c.nature)
			}
		}
	}
	return b.String()
}

// suivanteDuSlot rend l'image de debut de la piste suivante du meme slot, ou le plus grand entier.
func suivanteDuSlot(tracks []Track, i int) int {
	s := int(^uint(0) >> 1)
	for k, t := range tracks {
		if k != i && t.Slot == tracks[i].Slot && t.StartFrame > tracks[i].StartFrame {
			s = min(s, t.StartFrame)
		}
	}
	return s
}

// situerLaMontee dit ou tombe une montee du compteur parmi les vies du joueur : dedans, entre deux vies, avant, apres.
func situerLaMontee(doc *ReplayDocument, vies []int, pris []bool, m int) string {
	if len(vies) == 0 {
		return "le joueur n'a aucune vie publiee"
	}
	ordre := slices.Clone(vies)
	sort.Slice(ordre, func(a, b int) bool { return doc.Tracks[ordre[a]].StartFrame < doc.Tracks[ordre[b]].StartFrame })
	var plus, avant string
	for k, i := range ordre {
		tr := doc.Tracks[i]
		fin := finLueDeLaVie(tr)
		desc := fmt.Sprintf("vie %d/%d images %d a %d fin lue %d (%d ms) cause %s prise=%v", k+1, len(ordre), tr.StartFrame, tr.EndFrame, fin,
			abs(fin-m)*doc.FrameIntervalMS, tr.EndCause, pris[i])
		if m >= tr.StartFrame && m <= tr.EndFrame {
			return "dans " + desc
		}
		if m < tr.StartFrame && avant == "" {
			avant = "avant " + desc
		}
		if m > tr.EndFrame {
			plus = "apres " + desc
		}
	}
	if avant != "" && plus != "" {
		return "entre deux vies : " + plus + " ; " + avant
	}
	return cmpPremiere(avant, plus)
}

func cmpPremiere(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// sondeVictimesBis : point 5.
func sondeVictimesBis(f restesFilm) string {
	doc := &f.doc
	var b strings.Builder
	fmt.Fprintf(&b, "film %s (%s) victimes-bis :", f.id, f.build)
	if doc.Coverage == nil || doc.Coverage.Eliminations == nil {
		return b.String() + " aucun calque d'eliminations ; " + f.diagnosticDuScore()
	}
	e := doc.Coverage.Eliminations
	fmt.Fprintf(&b, " eliminations %d avec victime %d (fil %d) ambigues %d ambigues au fil %d fil lu=%v ; kills du fil decodes %d, passes a l'hote %d, ecartes %d",
		e.Eliminations, e.WithVictim, e.VictimFeed, e.VictimAmbiguous, e.VictimFeedAmbiguous, e.FeedRead, len(f.kills), len(f.fil), f.filEcarte)
	if sa := doc.Coverage.ScoreActions; sa != nil {
		fmt.Fprintf(&b, "\n  actions de score : groupe manquant=%v groupe=%q publiees %d notees %d messages %d hors arbre %d trames arretees %d vue A illisible=%v",
			sa.GroupMissing, sa.Group, sa.Published, sa.Scored, sa.Messages, sa.OutsideTree, sa.StoppedFrames, sa.ViewAUnreadable)
	}
	sansTueur, sansVictime := 0, 0
	for _, k := range f.kills {
		if !k.Feed.Present || k.Feed.Killer == "" {
			sansTueur++
		}
		if k.Victim == "" {
			sansVictime++
		}
	}
	fmt.Fprintf(&b, "\n  kills du fil : %d sans tueur lu, %d sans victime lue ; eliminations du document %d dont a bot %d", sansTueur, sansVictime, len(doc.Eliminations), e.BotEliminations)
	return b.String()
}

// sondePortages : point 9. Le document de la cuisson et PortagesAuSync, sur les memes lectures et le meme decodeur.
func sondePortages(f restesFilm) string {
	variante := os.Getenv("RESTES_VARIANTE")
	if variante == "" {
		variante = "CTF"
	}
	g := GardesDeLaVariante(variante)
	if g.Aucune() {
		return fmt.Sprintf("film %s (%s) portages : variante %q sans calque de porteur", f.id, f.build, variante)
	}
	ctx := context.Background()
	e := EntreePorteursAuSync{
		MatchID: f.id, Film: f.film, Contexte: f.fc, Carte: f.entry, Variante: variante, ProfilDeBalayage: &f.profil,
		Lignes: f.cuit.lignes(), Equipes: f.cuit.equipes(),
		Identite: IdentityInput{Positions: f.in.Positions, BipedCreations: f.in.BipedCreations, Deaths: f.in.Deaths,
			PlayerIndices: f.in.PlayerIndices, MatchID: f.id,
			Presences: LecturesDePresence{Controls: f.in.UnitControls, ControlStats: f.in.UnitControlStats}},
	}
	sync, bilan := PortagesAuSync(ctx, e)
	// La cuisson : les lectures du film pour toutes les familles, l'entree du drapeau construite comme le sync la construit.
	opt := Options{MapQuant: &f.entry, Fallbacks: fallback.NouveauCompteur(), Score: f.cuit.scoreRefait(f.film, f.id)}
	opt.Flag.Scripts = ScriptsDuFilm(f.film)
	e.lireLesPorteurs(ctx, g, &opt)
	cuit := f.assemble("halo_infinite", opt)
	var bc BilanPortages
	if cuit.Coverage != nil && cuit.Coverage.Bridge.DeathOffsetMs == nil {
		return fmt.Sprintf("film %s (%s) portages : le document de cuisson n'a pas de calage d'horloge", f.id, f.build)
	}
	cuisson := portagesDuDocument(cuit, premierPaquetUS(f.in.Positions), &bc)
	var b strings.Builder
	fmt.Fprintf(&b, "film %s (%s) portages : sync %d intervalles (ouverts %d, vies sans identite %d, lectures %+v) ; cuisson %d intervalles (ouverts %d, vies sans identite %d)",
		f.id, f.build, bilan.Intervalles, bilan.DrapeauOuverts, bilan.ViesSansIdentite, bilan.Lectures, bc.Intervalles, bc.DrapeauOuverts, cuitViesSansIdentite(cuit))
	tous := map[uint64]bool{}
	for x := range sync {
		tous[x] = true
	}
	for x := range cuisson {
		tous[x] = true
	}
	idx := indexDuJoueur(&f.doc)
	egaux, differents := 0, 0
	for x := range tous {
		a, c := sommeDePortage(sync[x]), sommeDePortage(cuisson[x])
		if a == c {
			egaux++
			continue
		}
		differents++
		fmt.Fprintf(&b, "\n  joueur %d : sync %.1f s, cuisson %.1f s", idx[strconv.FormatUint(x, 10)], float64(a)/1000, float64(c)/1000)
	}
	fmt.Fprintf(&b, "\n  PORTAGES_PAR_FILM film=%s build=%s joueurs=%d identiques=%d differents=%d", f.id, f.build, len(tous), egaux, differents)
	return b.String()
}

func cuitViesSansIdentite(doc ReplayDocument) int {
	if doc.Coverage == nil {
		return 0
	}
	return doc.Coverage.Bridge.UnnamedLives
}

// sommeDePortage rend la duree, en ms, de l'union des intervalles de port.
func sommeDePortage(ivs []IntervalleDePort) int64 {
	var total, fin int64
	first := true
	for _, iv := range ivs {
		switch {
		case first || iv.DebutMS > fin:
			total += iv.FinMS - iv.DebutMS
			fin, first = iv.FinMS, false
		case iv.FinMS > fin:
			total += iv.FinMS - fin
			fin = iv.FinMS
		}
	}
	return total
}

// diagnosticDuScore dit ce que la sonde a fourni comme tableau des scores et ce que le document en a fait : sans lui, une
// ligne « tableau absent » ne dit pas si le rejeu cuit manquait, s'il etait vide ou si le pont n'a nomme aucun joueur.
func (f restesFilm) diagnosticDuScore() string {
	if f.cuit == nil {
		return "aucun rejeu cuit lu (RESTES_REJEUX absente ou fichier manquant)"
	}
	if f.score == nil {
		return "rejeu cuit lu sans scoreTimeline : aucune entree de score refaite"
	}
	joueurs := 0
	if f.doc.ScoreTimeline != nil {
		joueurs = len(f.doc.ScoreTimeline.Players)
	}
	cov := "absente"
	if f.doc.Coverage != nil && f.doc.Coverage.Score != nil {
		cov = fmt.Sprintf("%+v", *f.doc.Coverage.Score)
	}
	return fmt.Sprintf("entree refaite : %d enregistrements, %d lignes, %d camps, cible %d, scores d'equipe=%v ; joueurs publies %d ; couverture du score %s",
		len(f.score.Records), len(f.score.Lines), len(f.score.TeamByXUID), f.score.TargetScore, f.score.TeamScores != nil, joueurs, cov)
}

// matriceDesPaires rend la matrice complete « index du geste -> index du proprietaire de la piste : gestes », accords compris,
// puis, pour chaque index du roster, sa place, la source de sa place et sa presence (premiere image, derniere image).
// Lecture : un index de geste dont tous les gestes vont a un proprietaire de MEME index est un accord ; l'ecart j - i d'une paire
// se lit contre les rangs vacants de la table et contre l'arrivee des entrees (presence).
func matriceDesPaires(doc *ReplayDocument, matrice map[[2]int]int, extrait map[int][2]int) string {
	var b strings.Builder
	parIndex := map[int][][2]int{}
	for k, n := range matrice {
		parIndex[k[0]] = append(parIndex[k[0]], [2]int{k[1], n})
	}
	indices := make([]int, 0, len(parIndex))
	for i := range parIndex {
		indices = append(indices, i)
	}
	sort.Ints(indices)
	b.WriteString("\n  MATRICE (index du geste : proprietaire:gestes ; images du premier au dernier geste)")
	for _, i := range indices {
		l := parIndex[i]
		sort.Slice(l, func(x, y int) bool { return l[x][1] > l[y][1] })
		fmt.Fprintf(&b, "\n    %d :", i)
		for _, p := range l {
			fmt.Fprintf(&b, " %d:%d", p[0], p[1])
		}
		fmt.Fprintf(&b, " ; images %d a %d", extrait[i][0], extrait[i][1])
	}
	b.WriteString("\n  ROSTER (index, place, source, presence du premier au dernier instant)")
	entrees := slices.Clone(doc.Roster)
	sort.SliceStable(entrees, func(x, y int) bool { return entrees[x].FilmIndex < entrees[y].FilmIndex })
	for _, e := range entrees {
		debut, fin := -1, -1
		for _, iv := range e.Presence {
			f := iv.To
			if iv.ToMax != nil && *iv.ToMax > f {
				f = *iv.ToMax
			}
			if debut < 0 || iv.From < debut {
				debut = iv.From
			}
			fin = max(fin, f)
		}
		fmt.Fprintf(&b, "\n    %s", resumeEntree(e))
		fmt.Fprintf(&b, " premier-dernier %d-%d", debut, fin)
	}
	return b.String()
}
