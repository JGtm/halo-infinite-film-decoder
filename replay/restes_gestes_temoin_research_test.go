//go:build research

package replay

// restes_gestes_temoin_research_test.go — la sonde `gestes` du backlog (points 7 et 8) et ses aides, sorties de
// restes_backlog_research_test.go pour tenir le plafond de taille.

import (
	"fmt"
	"slices"
	"strings"

	lect "github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
)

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
