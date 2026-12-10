//go:build research

package replay

// restes_corps_research_test.go — la sonde `corps` (points 3 et 6), sortie de restes_gestes_places_research_test.go pour
// tenir le plafond de taille.

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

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
