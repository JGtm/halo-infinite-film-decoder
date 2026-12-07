package replay

// bilan_munitions.go — LES TIRS QUE LES MUNITIONS PORTEES DONNENT : LE RAYON DE SENTINELLE ET LE REPLI DU MARTEAU.
//
// Le calque des munitions (`ammoReads[]`) est pose APRES les touches et le bilan de tirs (ordre de l'assemblage) : cette passe, jouee
// juste apres lui, corrige le bilan deja pose.
//
//   - RAYON DE SENTINELLE : il n'ecrit aucun tir ; chaque cartouche tiree baisse le chargeur d'une unite. Les baisses du chargeur, lues sur
//     les trames delta pendant que l'emplacement tient le Rayon, sont ses tirs, exacts. Un joueur sans lecture delta sur son Rayon garde
//     le repli du bilan (sauts de numerotation et rafales), approximatif.
//   - MARTEAU, REPLI : quand la couche des projectiles crees n'est pas lue, un coup use un dixieme de la batterie (la jauge consommee monte
//     de 0,10) et vaut 21 tirs ; le compte est approximatif. Quand la couche est lue, le compte des projectiles secondaires crees fait foi.
//
// L'arme d'un emplacement a un instant se lit sur la dotation de naissance et les changements d'arme du slot, jamais sur une table.

import (
	"cmp"
	"math"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
	"github.com/JGtm/halo-infinite-film-decoder/weaponcanon"
)

const (
	// pasDeBatterieDuMarteau est la part de batterie qu'un coup use ; tirsParCoupDuMarteau le nombre de tirs que l'API compte pour un coup.
	pasDeBatterieDuMarteau = 0.10
	tirsParCoupDuMarteau   = 21
	// plancherDeCoupDuMarteau est la montee de jauge sous laquelle un changement n'est pas un coup (bruit de lecture).
	plancherDeCoupDuMarteau = 0.05
)

// emplacementDuSlot dit quelle famille d'arme (tag `weap`) tient un emplacement d'un slot, instant apres instant.
type emplacementDuSlot struct {
	t   []int
	tag []uint32
}

// armesDesEmplacements range, par slot puis par rang d'emplacement, les changements de famille d'arme dans l'ordre des frames.
func armesDesEmplacements(doc *ReplayDocument) map[uint32]map[int]*emplacementDuSlot {
	out := map[uint32]map[int]*emplacementDuSlot{}
	pose := func(slot uint32, rang, t int, famille string) {
		tag, _ := parseHex32(famille) // famille vide (un lacher) : tag zero, l'emplacement n'a plus d'arme
		if out[slot] == nil {
			out[slot] = map[int]*emplacementDuSlot{}
		}
		e := out[slot][rang]
		if e == nil {
			e = &emplacementDuSlot{}
			out[slot][rang] = e
		}
		e.t, e.tag = append(e.t, t), append(e.tag, tag)
	}
	for _, l := range doc.Loadouts {
		if l.Src != "birth" || len(l.K) != len(l.W) {
			continue
		}
		for i, w := range l.W {
			pose(l.Slot, l.K[i], l.T, w)
		}
	}
	for _, c := range doc.WeaponChanges {
		if c.K != nil {
			pose(c.Slot, *c.K, c.T, c.W)
		}
	}
	for _, m := range out {
		for _, e := range m {
			ordre := make([]int, len(e.t))
			for i := range ordre {
				ordre[i] = i
			}
			slices.SortStableFunc(ordre, func(a, b int) int { return cmp.Compare(e.t[a], e.t[b]) })
			t, tag := make([]int, len(ordre)), make([]uint32, len(ordre))
			for i, o := range ordre {
				t[i], tag[i] = e.t[o], e.tag[o]
			}
			e.t, e.tag = t, tag
		}
	}
	return out
}

// a rend la famille que l'emplacement tient a la frame `t`, et le rang du changement qui la pose (pour dire que deux frames sont sous la
// meme arme) ; faux avant tout changement connu.
func (e *emplacementDuSlot) a(t int) (tag uint32, rang int, ok bool) {
	i, _ := slices.BinarySearch(e.t, t+1)
	if i == 0 {
		return 0, 0, false
	}
	return e.tag[i-1], i - 1, true
}

// tirsDesMunitions est ce que les munitions d'un joueur donnent : les baisses du chargeur sous le Rayon, et les coups du Marteau.
type tirsDesMunitions struct {
	baissesDuRayon int
	// lecturesDuRayon : lectures delta de chargeur faites pendant que l'emplacement tenait le Rayon ; zero, aucune baisse n'a pu etre vue.
	lecturesDuRayon int
	coupsDuMarteau  int
}

// cleDeLecture designe une main d'un slot : le slot et le rang de l'emplacement.
type cleDeLecture struct {
	slot uint32
	rang int
}

// lecturePrecedente est la derniere lecture de munitions d'une main : ce qu'elle portait et l'arme (rang et tag) qu'elle montrait.
type lecturePrecedente struct {
	mag     *uint32
	jauge   *float32
	rangDeL int
	tag     uint32
	vu      bool
}

// retenir range la lecture `r` de l'arme (`rangDeL`, `tag`) comme la derniere de la main.
func (p *lecturePrecedente) retenir(r AmmoRead, rangDeL int, tag uint32) {
	if r.Mag != nil {
		p.mag = r.Mag
	}
	if r.Gauge != nil {
		p.jauge = r.Gauge
	}
	p.rangDeL, p.tag, p.vu = rangDeL, tag, true
}

// compter ajoute la lecture `r` de l'arme `tag` au compte de son joueur : une lecture et les baisses du chargeur du Rayon, ou les coups du
// Marteau que la hausse de sa batterie donne. `memeArme` dit que la main montrait la meme arme a la lecture precedente `p`.
func (t *tirsDesMunitions) compter(r AmmoRead, tag uint32, p *lecturePrecedente, memeArme bool) {
	switch {
	case slices.Contains(precisionrules.ArmesDuRole(precisionrules.RoleRayon), tag) && r.Src == GrenadeSrcDelta && r.Mag != nil:
		t.lecturesDuRayon++
		if memeArme && p.mag != nil && *r.Mag < *p.mag {
			t.baissesDuRayon += int(*p.mag - *r.Mag)
		}
	case slices.Contains(precisionrules.ArmesDuRole(precisionrules.RoleMarteau), tag) && r.Gauge != nil:
		if memeArme && p.jauge != nil && float64(*r.Gauge-*p.jauge) >= plancherDeCoupDuMarteau {
			t.coupsDuMarteau += int(math.Round(float64(*r.Gauge-*p.jauge) / pasDeBatterieDuMarteau))
		}
	}
}

// xuidsParSlot rend le xuid de la piste de chaque slot, sans les pistes sans xuid.
func xuidsParSlot(doc *ReplayDocument) map[uint32]string {
	xuids := map[uint32]string{}
	for _, tr := range doc.Tracks {
		if tr.XUID != "" {
			xuids[tr.Slot] = tr.XUID
		}
	}
	return xuids
}

// lireLesMunitions range par xuid ce que `ammoReads[]` donne, sous la regle de l'en-tete.
func lireLesMunitions(doc *ReplayDocument) map[string]*tirsDesMunitions {
	xuids := xuidsParSlot(doc)
	emplacements := armesDesEmplacements(doc)
	reads := slices.Clone(doc.AmmoReads)
	slices.SortStableFunc(reads, func(a, b AmmoRead) int { return cmp.Or(cmp.Compare(a.Ms, b.Ms), cmp.Compare(a.T, b.T)) })
	avant := map[cleDeLecture]*lecturePrecedente{}
	out := map[string]*tirsDesMunitions{}
	for _, r := range reads {
		xuid, e := xuids[r.Slot], emplacements[r.Slot][r.W]
		if xuid == "" || e == nil {
			continue
		}
		tag, rangDeL, ok := e.a(r.T)
		if !ok {
			continue
		}
		k := cleDeLecture{r.Slot, r.W}
		p := avant[k]
		if p == nil {
			p = &lecturePrecedente{}
			avant[k] = p
		}
		sortie := out[xuid]
		if sortie == nil {
			sortie = &tirsDesMunitions{}
			out[xuid] = sortie
		}
		sortie.compter(r, tag, p, p.vu && p.rangDeL == rangDeL)
		p.retenir(r, rangDeL, tag)
	}
	return out
}

// ajusterLesTirsParLesMunitions corrige le bilan de tirs des joueurs d'apres les munitions (cf. l'en-tete), puis recalcule leur couverture et
// leur suffisance. Sans bilan, sans couverture des touches ou sans munitions, rien ne change.
func (a *assemblage) ajusterLesTirsParLesMunitions() {
	if a.doc.Coverage == nil || a.doc.Coverage.Hits == nil || len(a.doc.ShotStats) == 0 || len(a.doc.AmmoReads) == 0 {
		return
	}
	creationsLues := a.opt.ProjectileCreations.Stats.Scanned
	munitions := lireLesMunitions(&a.doc)
	cov := a.doc.Coverage.Hits
	lecturePleine := cov.Frames > 0 && float64(cov.StoppedFrames+cov.VitalsUnread) <= maxPartDeTramesArretees*float64(cov.Frames)
	cov.Sufficient = 0
	for i := range a.doc.ShotStats {
		s := &a.doc.ShotStats[i]
		if m := munitions[s.XUID]; m != nil && !s.Bot {
			s.Weapons = corrigerLesArmes(s.Weapons, m, creationsLues)
			s.Shots = 0
			for _, w := range s.Weapons {
				s.Shots += w.Shots
			}
			evaluerLaSuffisance(s, lecturePleine)
		}
		if s.Sufficient {
			cov.Sufficient++
		}
	}
}

// corrigerLesArmes pose sur les lignes du Rayon et du Marteau les tirs que les munitions donnent.
func corrigerLesArmes(armes []WeaponStat, m *tirsDesMunitions, creationsLues bool) []WeaponStat {
	pose := func(tag uint32, tirs, approx int) {
		id := formatWeaponID(weaponcanon.IDCatalogue(tag))
		for i := range armes {
			if armes[i].Weapon == id {
				armes[i].Shots, armes[i].ShotsApprox = tirs, approx
				return
			}
		}
		armes = append(armes, WeaponStat{Weapon: id, Shots: tirs, ShotsApprox: approx})
		slices.SortFunc(armes, func(a, b WeaponStat) int { return cmp.Compare(a.Weapon, b.Weapon) })
	}
	if m.lecturesDuRayon > 0 {
		pose(precisionrules.ArmesDuRole(precisionrules.RoleRayon)[0], m.baissesDuRayon, 0)
	}
	if !creationsLues && m.coupsDuMarteau > 0 {
		n := m.coupsDuMarteau * tirsParCoupDuMarteau
		pose(precisionrules.ArmesDuRole(precisionrules.RoleMarteau)[0], n, n)
	}
	return armes
}
