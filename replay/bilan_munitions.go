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
// Comme les tirs ecrits et les touches, rien n'est compte a partir de la fin du match (la queue du film retranchee).
//
// L'arme d'un emplacement a un instant se lit sur ce que le film ecrit pour lui (dotation de naissance, changements d'arme, image-cle
// admise, creation du corps), jamais sur une table ni sur une proximite de temps.

import (
	"cmp"
	"math"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
	"github.com/JGtm/halo-infinite-film-decoder/types"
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

// sourceDEtat est ce qui ecrit l'etat d'un emplacement ; a frame egale, les etats se rangent dans cet ordre (cf. [armesDesEmplacements]).
type sourceDEtat int

const (
	sourceImageCle sourceDEtat = iota
	sourceCreation
	sourceNaissance
	sourceChangement
)

// etatPose est un etat ecrit d'un emplacement : sa frame, sa famille (zero : aucune arme connue), et ce qui l'ecrit.
type etatPose struct {
	t      int
	tag    uint32
	source sourceDEtat
}

// etatsEcritsDesArmes porte ce que le document ne publie pas et que l'arme d'un emplacement lit encore : les armes des images-cles
// admises, par emplacement ([types.KeyframeLoadout.Emplacements]), et les creations de corps, sur l'axe de frames du rejeu.
type etatsEcritsDesArmes struct {
	imagesCles []types.KeyframeLoadout
	creations  []grammar.BipedCreation
	axe        axeDeFrames
}

// frame rend la frame de l'instant `us`, faux avant l'origine ou sans axe.
func (e etatsEcritsDesArmes) frame(us uint64) (int, bool) {
	if e.axe.step == 0 || us < e.axe.origin {
		return 0, false
	}
	return int((us - e.axe.origin) / e.axe.step), true //nolint:gosec // ecart borne par la duree du film
}

// armesDesEmplacements range, par slot puis par rang d'emplacement, les etats ecrits de l'arme dans l'ordre des frames : la dotation de
// naissance et les changements d'arme que le document publie, l'arme que chaque image-cle admise nomme pour l'emplacement, et la creation
// d'un corps, qui remet ses emplacements a « aucune arme connue » (sans elle, l'arme d'une vie sans dotation lue continuerait celle de la
// vie d'avant). A frame egale, l'image-cle vient d'abord (les paquets delta la suivent), puis la creation, la naissance et le changement.
// Une image-cle qui redit l'arme deja en place n'ouvre pas d'etat : deux lectures de part et d'autre restent sous la meme arme.
func armesDesEmplacements(doc *ReplayDocument, ecrits etatsEcritsDesArmes) map[uint32]map[int]*emplacementDuSlot {
	etats := etatsParEmplacement{}
	etats.poserLeDocument(doc)
	etats.poserLesImagesCles(ecrits)
	etats.poserLesCreations(ecrits)
	out := map[uint32]map[int]*emplacementDuSlot{}
	for slot, m := range etats {
		out[slot] = map[int]*emplacementDuSlot{}
		for rang, es := range m {
			out[slot][rang] = suiteDEtats(es)
		}
	}
	return out
}

// etatsParEmplacement range les etats ecrits par slot puis par rang d'emplacement, dans l'ordre ou ils sont poses.
type etatsParEmplacement map[uint32]map[int][]etatPose

// pose ajoute l'etat `e` a l'emplacement `rang` du slot.
func (etats etatsParEmplacement) pose(slot uint32, rang int, e etatPose) {
	if etats[slot] == nil {
		etats[slot] = map[int][]etatPose{}
	}
	etats[slot][rang] = append(etats[slot][rang], e)
}

// poserLeDocument pose les dotations de naissance et les changements d'arme que le document publie.
func (etats etatsParEmplacement) poserLeDocument(doc *ReplayDocument) {
	for _, l := range doc.Loadouts {
		if l.Src != "birth" || len(l.K) != len(l.W) {
			continue
		}
		for i, w := range l.W {
			tag, _ := parseHex32(w)
			etats.pose(l.Slot, l.K[i], etatPose{l.T, tag, sourceNaissance})
		}
	}
	for _, c := range doc.WeaponChanges {
		if c.K != nil {
			tag, _ := parseHex32(c.W) // famille vide (un lacher) : tag zero, l'emplacement n'a plus d'arme
			etats.pose(c.Slot, *c.K, etatPose{c.T, tag, sourceChangement})
		}
	}
}

// poserLesImagesCles pose l'arme que chaque image-cle admise nomme pour ses emplacements ; un releve de la fenetre de bits, sans
// emplacements, n'en pose aucune.
func (etats etatsParEmplacement) poserLesImagesCles(ecrits etatsEcritsDesArmes) {
	for _, l := range ecrits.imagesCles {
		t, ok := ecrits.frame(l.TimestampUS)
		if !ok || len(l.Emplacements) != len(l.Families) {
			continue
		}
		for i, rang := range l.Emplacements {
			tag := l.Families[i]
			if tag == grammar.NoWeaponVariant {
				tag = 0
			}
			etats.pose(l.Slot, rang, etatPose{t, tag, sourceImageCle})
		}
	}
}

// poserLesCreations remet a « aucune arme connue » chaque emplacement connu du slot d'un corps cree.
func (etats etatsParEmplacement) poserLesCreations(ecrits etatsEcritsDesArmes) {
	for _, c := range ecrits.creations {
		if t, ok := ecrits.frame(c.TimestampUS); ok {
			for rang := range etats[c.Slot] {
				etats.pose(c.Slot, rang, etatPose{t, 0, sourceCreation})
			}
		}
	}
}

// suiteDEtats range les etats d'un emplacement par frame puis par source, et ecarte l'image-cle qui redit l'arme deja en place.
func suiteDEtats(es []etatPose) *emplacementDuSlot {
	slices.SortStableFunc(es, func(a, b etatPose) int { return cmp.Or(cmp.Compare(a.t, b.t), cmp.Compare(a.source, b.source)) })
	e := &emplacementDuSlot{}
	for _, x := range es {
		if x.source == sourceImageCle && len(e.tag) > 0 && e.tag[len(e.tag)-1] == x.tag {
			continue
		}
		e.t, e.tag = append(e.t, x.t), append(e.tag, x.tag)
	}
	return e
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
	// premiereDuRayon et premiereDuMarteau sont les frames de la premiere lecture que cette passe compte pour le Rayon (lecture delta du
	// chargeur) et pour le Marteau (lecture de la batterie) ; valables quand lecturesDuRayon, lecturesDuMarteau ne sont pas nuls.
	premiereDuRayon, premiereDuMarteau int
	lecturesDuMarteau                  int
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
		if t.lecturesDuRayon == 0 {
			t.premiereDuRayon = r.T
		}
		t.lecturesDuRayon++
		if memeArme && p.mag != nil && *r.Mag < *p.mag {
			t.baissesDuRayon += int(*p.mag - *r.Mag)
		}
	case slices.Contains(precisionrules.ArmesDuRole(precisionrules.RoleMarteau), tag) && r.Gauge != nil:
		if t.lecturesDuMarteau == 0 {
			t.premiereDuMarteau = r.T
		}
		t.lecturesDuMarteau++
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

// lireLesMunitions range par xuid ce que `ammoReads[]` donne, sous la regle de l'en-tete. Une lecture faite a partir de la fin du match
// ([axeDeFrames.finDuMatchUS]) n'est pas lue : l'API ne compte aucun tir apres elle.
func lireLesMunitions(doc *ReplayDocument, ecrits etatsEcritsDesArmes) map[string]*tirsDesMunitions {
	xuids := xuidsParSlot(doc)
	emplacements := armesDesEmplacements(doc, ecrits)
	fin := ecrits.axe.finDuMatchUS()
	reads := slices.Clone(doc.AmmoReads)
	slices.SortStableFunc(reads, func(a, b AmmoRead) int { return cmp.Or(cmp.Compare(a.Ms, b.Ms), cmp.Compare(a.T, b.T)) })
	avant := map[cleDeLecture]*lecturePrecedente{}
	out := map[string]*tirsDesMunitions{}
	for _, r := range reads {
		xuid, e := xuids[r.Slot], emplacements[r.Slot][r.W]
		if xuid == "" || e == nil || ecrits.axe.origin+uint64(max(r.T, 0))*ecrits.axe.step >= fin { //nolint:gosec // frame positive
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
	munitions := lireLesMunitions(&a.doc, etatsEcritsDesArmes{imagesCles: a.opt.Loadouts, creations: a.opt.BipedCreations,
		axe: axeDeFrames{a.origin, a.step, a.doc.FrameCount}})
	cov := a.doc.Coverage.Hits
	lecturePleine := cov.Frames > 0 && float64(cov.StoppedFrames+cov.VitalsUnread) <= maxPartDeTramesArretees*float64(cov.Frames)
	cov.Sufficient = 0
	for i := range a.doc.ShotStats {
		s := &a.doc.ShotStats[i]
		if m := munitions[s.XUID]; m != nil && !s.Bot {
			s.Weapons = corrigerLesArmes(s.Weapons, m, creationsLues, a.opt.Fallbacks)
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

// corrigerLesArmes pose sur les lignes du Rayon et du Marteau les tirs que les munitions donnent. Les coups du Marteau lus sur sa batterie
// sont approximatifs, et comptent leur repli.
func corrigerLesArmes(armes []WeaponStat, m *tirsDesMunitions, creationsLues bool, replis *fallback.Compteur) []WeaponStat {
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
		replis.Declenche(fallback.NomTirsDuMarteauParSaBatterie)
	}
	return armes
}

// munitionsTenues dit depuis quand (microsecondes du film) la passe des munitions lit le Rayon et le Marteau d'un joueur, quand elle en
// tirera ses tirs : `aRayon`, une lecture du chargeur du Rayon (elle remplace sa ligne) ; `aMarteau`, un coup lu sur la batterie du
// Marteau (elle remplace sa ligne quand la couche des projectiles crees n'est pas lue).
type munitionsTenues struct {
	rayon, marteau   uint64
	aRayon, aMarteau bool
}

// munitionsTenuesParJoueur rend, par xuid, les [munitionsTenues] que [assemblage.ajusterLesTirsParLesMunitions] lira, sous sa regle et sur les
// memes lectures : la regle des vehicules les lit avant que cette passe ne corrige le bilan (bilan_vehicules.go). Sans inventaire lu, rien.
func (a *assemblage) munitionsTenuesParJoueur(axe axeDeFrames) map[string]munitionsTenues {
	if a.opt.Inventory == nil {
		return nil
	}
	reads, _ := buildAmmoReads(a.opt.Inventory, a.opt.InventoryDeltas, a.opt.InventoryDeltaAmmoRefused, publishedSlots(a.doc.Tracks), axe)
	vue := ReplayDocument{AmmoReads: reads, Tracks: a.doc.Tracks, Loadouts: a.doc.Loadouts, WeaponChanges: a.doc.WeaponChanges}
	instant := func(t int) uint64 { return axe.origin + uint64(max(t, 0))*axe.step } //nolint:gosec // frame positive
	out := map[string]munitionsTenues{}
	for xuid, m := range lireLesMunitions(&vue, etatsEcritsDesArmes{imagesCles: a.opt.Loadouts, creations: a.opt.BipedCreations, axe: axe}) {
		out[xuid] = munitionsTenues{rayon: instant(m.premiereDuRayon), marteau: instant(m.premiereDuMarteau),
			aRayon: m.lecturesDuRayon > 0, aMarteau: m.coupsDuMarteau > 0}
	}
	return out
}
