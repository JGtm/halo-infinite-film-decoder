package replay

// mesure_jordan.go — OUTIL DE MESURE, HORS LIVRAISON (branche `mesure/regle-jordan`) : compare, par joueur et par arme, le compte des
// touches de la regle actuelle, une regle fondee sur les degats bruts, la methode proposee par un contributeur externe et UNE regle
// unifiee. Rien ici n'est appele par la production ; le fichier ne modifie aucun code de production, il lit ce que `buildHits` lit.
//
// LES DEUX REGLES MESUREES, en plus de la regle actuelle (`touches_regles.go`, lue sur le bilan du document) :
//
//   - JORDAN (Disrupteur seulement) : le responsable du degat est la charge, pas le joueur. Un degat dont le responsable n'est pas
//     un joueur et dont l'effet est un effet du Disrupteur est credite au tir de Disrupteur du tireur tire dans les 2 s avant, le plus
//     recent ; les enregistrements qui ont le meme objet responsable, le meme tir et la meme victime se replient en une touche. Pour
//     toute autre arme la methode se reduit a la regle actuelle (le responsable est le joueur) : la ligne porte alors la valeur de la
//     regle actuelle et `jordan_applique` vaut 0.
//   - UNIFIEE (toutes les armes) : chaque degat d'arme sur un bipede qui n'est pas le tireur se rattache a UN tir du tireur : le plus
//     recent des 2 s precedentes dont l'arme est compatible avec l'effet (meme correspondance effet -> arme que la regle actuelle :
//     nom de l'etiquette puis proprietaire, [armesCompatiblesDeLEffet]). Une touche est un couple distinct (tir, victime).
//
// DECISIONS (a relire dans le rapport) :
//   - VEHICULES : un degat dont l'unite blessee est un vehicule (occupe ou vide : le message ne dit pas l'occupation) ou un objet ne
//     compte pas dans la regle unifiee ; il est compte a part (`ignores_vehicule_objet`).
//   - DEGAT SANS TIR : un degat sans tir compatible dans les 2 s est `non_rattache` ; il n'est pas rattache au dernier tir d'une autre
//     arme. Il est range sous l'arme que l'effet nomme, ou sous l'arme « aucune » (tag 0) quand l'effet n'en nomme aucune.
//   - EFFET SANS ARME : un effet que ni l'etiquette ni le proprietaire ne rattachent a une arme ne se rattache a aucun tir (on
//     n'invente pas la correspondance) ; il compte dans `non_rattaches` de la ligne « aucune ».
//   - Les armes sans tir ecrit (Rayon, armes de vehicule) n'ont aucun tir a qui rattacher : tous leurs degats sont non rattaches.
//   - Les bots ne sont pas mesures (le tireur doit se resoudre en humain, comme dans le bilan).

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/JGtm/halo-infinite-film-decoder/damageeffects"
	"github.com/JGtm/halo-infinite-film-decoder/filmshell"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
	"github.com/JGtm/halo-infinite-film-decoder/weaponcanon"
)

// fenetreDeRattachementUS : un degat se rattache a un tir tire au plus 2 s avant lui.
const fenetreDeRattachementUS = 2_000_000

// LigneJordan est une ligne de mesure : un joueur et une arme d'un film.
type LigneJordan struct {
	MatchID, XUID string
	// Arme est le tag de l'arme (32 bits hauts), huit chiffres hexadecimaux ; 00000000 : aucune arme nommee.
	Arme, ArmeNom string
	// TirsFilm et TouchesActuelle : le bilan de tirs du document, tel qu'il est servi (coefficients compris).
	TirsFilm        int
	TouchesActuelle float64
	// DegatsBruts : les enregistrements de degat d'arme sur un bipede autre que le tireur, ranges sous l'arme de la regle actuelle.
	DegatsBruts int
	// TouchesJordan et JordanApplique : cf. l'en-tete.
	TouchesJordan  float64
	JordanApplique bool
	// TouchesUnifiee et les trois comptes de rattachement (par enregistrement de degat) de la regle unifiee.
	TouchesUnifiee                                    int
	RattachesSansAmbiguite, RattachesAmbigus, NonRatt int
	Suffisant                                         bool
	// IgnoresVehiculeObjet : les degats sur un vehicule ou un objet, hors regle unifiee.
	IgnoresVehiculeObjet int
	// NonRattachesHeritables : parmi les non rattaches, ceux d'un objet responsable (non joueur) dont un enregistrement precedent, de
	// moins de 2 s avant, est rattache : un degat continu qui depasse la fenetre.
	NonRattachesHeritables int
	// TouchesImpact : la regle par impact (cf. [mesureur.impact]), sans tir, sans coefficient ni regle par arme.
	TouchesImpact int
	// TouchesProjet* et ProjetApplique : les regles physiques de [mesureur.projet] (Disrupteur, Fusil electrique, Ravageur).
	TouchesProjetSansArcs, TouchesProjetAvecArcs, TouchesProjetParEffet float64
	ProjetApplique                                                      bool
	// TouchesProjetVehicules et TouchesProjetObjets : [mesureur.projetCible].
	TouchesProjetVehicules, TouchesProjetObjets int

	jordanCles map[cleJordan]bool
	unifCles   map[cleUnifiee]bool
}

type cleJordan struct {
	tir         int
	responsable uint16
	unite       uint16
	gen         uint8
}

type cleUnifiee struct {
	tir   int
	unite uint16
	gen   uint8
}

type cleLigne struct {
	xuid string
	tag  uint32
}

// BuildFromFilmPourMesure est [BuildFromFilm], qui rend en plus les lignes de mesure. COPIE de la sequence de
// [BuildFromFilmAvecFaits] (moins les faits) et de [BuildFromPositions] ; `TestMesureSuitLaSequenceDeProduction` la tient alignee.
func BuildFromFilmPourMesure(ctx context.Context, matchID, titleSlug string, film *source.Film, opt Options) (ReplayDocument, []LigneJordan, error) {
	if opt.Fallbacks == nil {
		opt.Fallbacks = fallback.NouveauCompteur()
	}
	opt.ReplisHorsBalayage.Consultations = opt.enregistreurDesConsultations()
	if len(opt.Flag.Scripts) == 0 {
		opt.Flag.Scripts = ScriptsDuFilm(film)
	}
	avertirFormatSansProfil(ctx, film, matchID)
	fc := opt.Contexte
	if fc == nil || fc.Film() != film || decoupageForce(opt) != nil || !fc.PrendrePourLaCuisson() {
		fc = grammar.NewFilmContextForMap(film, opt.MapQuant, decoupageForce(opt))
	}
	poserLesFils(fc, opt.Vitesse)
	fc.PoserLeSuiviDuCalcul(suiviDuCalculDe(ctx))
	poserProfilPuisCarte(ctx, fc, matchID, opt)
	opt.FilmIdentity = identiteDuFilm(fc)
	s, err := scanFilmInputs(ctx, matchID, film, fc, opt)
	JournaliserDiagnostics(ctx, fc.Diagnostics().Relever())
	if err != nil {
		return ReplayDocument{}, nil, err
	}
	versementDuBalayage(opt.Fallbacks, fc)
	s.in.applyTo(&opt)
	doc, lignes := buildFromPositionsPourMesure(ctx, matchID, titleSlug, s.in.Positions, s.in.Fire, opt)
	for i := range lignes {
		lignes[i].MatchID = matchID
	}
	return doc, lignes, nil
}

// buildFromPositionsPourMesure est [BuildFromPositions], qui garde l'assemblage pour lire ses entrees de degats.
func buildFromPositionsPourMesure(ctx context.Context, matchID, titleSlug string, pos []grammar.BipedPosition, fire []grammar.FireEvent,
	opt Options) (ReplayDocument, []LigneJordan) {
	a := &assemblage{ctx: ctx, matchID: matchID, opt: opt, pos: pos, fire: fire}
	defer a.journaliserLesDiagnostics()
	if !a.ouvrir(titleSlug) {
		a.poserLesCalquesProduits()
		return a.doc, nil
	}
	a.passerLaPorte()
	a.poserLesPistes()
	a.poserLesEquipesEtLeRoster()
	a.poserTirsProjectilesEtGrenades()
	a.poserScoreEtObjectifs()
	a.poserEpisodesDEquipement()
	a.composerLaCouverture()
	a.poserLesHorloges()
	a.poserLeCoupDEnvoi()
	a.poserLesRegles()
	a.poserGrappinEtPoses()
	a.poserPrisesEtSocles()
	a.poserGrappinsSurObjet()
	a.poserArmesAuSolEtVehicules()
	a.poserLesProjectilesColles()
	a.poserLesProjectilesCrees()
	a.poserObjectifsVivants()
	a.poserLesMedailles()
	a.poserLesScoresParAction()
	a.poserLesRechargements()
	a.poserLesRepliques()
	a.poserLesGestes()
	a.poserLesArmesTirees()
	a.poserLesVitalites()
	a.poserLesCommandes()
	a.poserLesEliminations()
	a.poserLesCausesDeFin()
	a.poserLesTouches()
	a.poserLibellesEtInventaire()
	a.poserCapacitesEtTranslocations()
	a.poserImpulsionsEtCharges()
	a.clore()
	a.poserLesCalquesProduits()
	var lignes []LigneJordan
	if a.opt.Damages.Read {
		in := a.opt.Damages
		in.Vehicles = a.doc.Vehicles
		axe := axeDeFrames{a.origin, a.step, a.doc.FrameCount}
		lignes = MesurerLesDegats(in, a.tirsDuCombat(), a.doc.Roster, a.doc.Tracks, axe, a.doc.ShotStats)
	}
	return a.doc, lignes
}

var (
	tagsEffetsDisrupteur = sync.OnceValue(func() map[uint32]bool {
		out := map[uint32]bool{}
		for _, g := range []string{"disrupteur_direct", "disrupteur_zone", groupeDegatContinu} {
			for _, t := range precisionrules.EffetsDuGroupe(g) {
				out[t] = true
			}
		}
		return out
	})
	tagsArmesDisrupteur = sync.OnceValue(func() map[uint32]bool {
		out := map[uint32]bool{}
		for t := range tagsEffetsDisrupteur() {
			for _, id := range armesCompatiblesDeLEffet(t, false) {
				out[tagDeLArme(id)] = true
			}
		}
		return out
	})
)

// tete rend l'identifiant de la tete de famille de `id`.
func tete(id uint64) uint64 {
	if t, ok := filmshell.IDCanonique(id); ok {
		return t
	}
	return id
}

// armesCompatiblesDeLEffet rend les armes que l'effet `tag` peut designer : celles que son etiquette nomme, celles de son proprietaire
// (la correspondance de [armeDeLaTouche], sans le dernier tir) et, pour l'effet du Marteau, le Marteau (`marteau`).
func armesCompatiblesDeLEffet(tag uint32, marteau bool) []uint64 {
	if marteau {
		if t := precisionrules.ArmesDuRole(precisionrules.RoleMarteau); len(t) > 0 {
			return []uint64{weaponcanon.IDCatalogue(t[0])}
		}
		return nil
	}
	ids, _ := armesNommeesParLEffet(tag)
	if e, ok := damageeffects.Lookup(tag); ok {
		ids = append(ids, idsDesTags(e.ArmesDuProprietaire())...)
	}
	return ids
}

// compatible dit que l'arme `arme` (identifiant du film) est l'une des `candidates` : meme tag, ou meme tete de famille.
func compatible(arme uint64, candidates []uint64) bool {
	for _, c := range candidates {
		if tagDeLArme(c) == tagDeLArme(arme) || tagDeLArme(tete(c)) == tagDeLArme(tete(arme)) {
			return true
		}
	}
	return false
}

// nomDeLArme rend le nom du catalogue de l'arme de tag `tag`, vide quand il n'est pas connu.
func nomDeLArme(tag uint32) string {
	if tag == 0 {
		return ""
	}
	for _, id := range catalogueDesArmes().parTag[tag] {
		if n, ok := filmshell.NomDArme(id); ok {
			return n
		}
	}
	return ""
}

// mesureur porte l'etat d'une mesure.
type mesureur struct {
	r         resolveurDeTouches
	armes     armesDesTirs
	fin       uint64
	lignes    map[cleLigne]*LigneJordan
	stats     map[string]ShotStat
	attache   map[objetResponsable]uint64
	chaines   map[chaineImpact]uint64
	impacts   map[impactDeJoueur]bool
	projetVus projetCles
}

// objetResponsable est un objet responsable (index d'unite) d'un tireur.
type objetResponsable struct {
	tireur string
	unite  uint16
}

func (m *mesureur) ligne(xuid string, tag uint32) *LigneJordan {
	k := cleLigne{xuid, tag}
	l := m.lignes[k]
	if l == nil {
		l = &LigneJordan{XUID: xuid, Arme: fmt.Sprintf("%08x", tag), ArmeNom: nomDeLArme(tag), Suffisant: m.stats[xuid].Sufficient,
			jordanCles: map[cleJordan]bool{}, unifCles: map[cleUnifiee]bool{}}
		m.lignes[k] = l
	}
	return l
}

// MesurerLesDegats calcule les lignes de mesure d'un film. Les parametres sont ceux de [buildHits], plus le bilan de tirs du document.
func MesurerLesDegats(in HitInput, fire []grammar.FireEvent, roster []RosterEntry, tracks []Track, axe axeDeFrames, stats []ShotStat) []LigneJordan {
	r := resolveurDeTouches{humains: humainsParIndex(roster), bots: botsDuRoster(roster), tracks: tracks, axe: axe, vehicles: in.Vehicles,
		objets: rangerLesObjets(in.Objects)}
	m := &mesureur{r: r, armes: rangerLesTirs(fire, r), fin: axe.finDuMatchUS(), lignes: map[cleLigne]*LigneJordan{},
		stats: map[string]ShotStat{}, attache: map[objetResponsable]uint64{},
		chaines: map[chaineImpact]uint64{}, impacts: map[impactDeJoueur]bool{}, projetVus: nouvellesClesProjet()}
	for _, s := range stats {
		if s.Bot || s.XUID == "" {
			continue
		}
		m.stats[s.XUID] = s
		for _, w := range s.Weapons {
			l := m.ligne(s.XUID, tagDuTexte(w.Weapon))
			l.TirsFilm, l.TouchesActuelle = w.Shots, w.Hits
		}
	}
	for _, x := range messagesParInstant(in) {
		m.unDegat(x.d)
	}
	out := make([]LigneJordan, 0, len(m.lignes))
	for _, l := range m.lignes {
		l.TouchesUnifiee = len(l.unifCles)
		finirProjet(l)
		l.JordanApplique = tagsArmesDisrupteur()[tagDuTexteHex(l.Arme)]
		if l.JordanApplique {
			l.TouchesJordan = float64(len(l.jordanCles))
		} else {
			l.TouchesJordan = l.TouchesActuelle
		}
		out = append(out, *l)
	}
	slices.SortFunc(out, func(a, b LigneJordan) int { return cmp.Or(cmp.Compare(a.XUID, b.XUID), cmp.Compare(a.Arme, b.Arme)) })
	return out
}

// tagDuTexte lit le tag (32 bits hauts) d'un identifiant d'arme publie « 0x%016X » ; zero pour un identifiant absent.
func tagDuTexte(s string) uint32 {
	var id uint64
	if _, err := fmt.Sscanf(s, "0x%x", &id); err != nil {
		return 0
	}
	return tagDeLArme(id)
}

func tagDuTexteHex(s string) uint32 {
	var t uint32
	if _, err := fmt.Sscanf(s, "%x", &t); err != nil {
		return 0
	}
	return t
}

// unDegat range un message de degat dans les trois mesures.
func (m *mesureur) unDegat(d grammar.DegatLu) {
	if d.Joueur < 0 || !d.ATag || !d.AVictime || d.TS >= m.fin {
		return
	}
	_, _, marteau, arme := effetDuMessage(d.Tag)
	if !arme {
		return
	}
	t := m.r.frameBornee(d.TS)
	tireur, res := m.r.auteurDuMessage(d, t)
	if res != destinataireResolu {
		return // bot ou tireur non resolu : hors mesure
	}
	// l'arme de la regle actuelle : celle que le bilan range la touche sous
	dernier, aTir := m.armes.dernierTir(tireur, int(d.Joueur), d.TS)
	idActuel, src := armeDeLaTouche(d.Tag, dernier, aTir)
	if marteau {
		if ids := armesCompatiblesDeLEffet(d.Tag, true); len(ids) > 0 {
			idActuel, src = ids[0], armeParEffet
		}
	}
	tagActuel := uint32(0)
	if src != armeAucune {
		tagActuel = tagDeLArme(idActuel)
	}
	switch cible := m.r.classerLaCible(d, t, tireur, res); cible {
	case uniteSoi:
		return
	case uniteVehicule, uniteObjet:
		m.ligne(tireur, tagActuel).IgnoresVehiculeObjet++
		m.projetCible(d, t, tireur, tagActuel, cible == uniteVehicule)
		return
	}
	m.ligne(tireur, tagActuel).DegatsBruts++
	m.impact(d, t, tireur, tagActuel)
	m.projet(d, t, tireur, tagActuel)
	m.unifier(d, t, tireur, marteau)
}

// unifier rattache le degat a un tir et le compte dans la regle unifiee et, pour le Disrupteur, dans celle de Jordan.
func (m *mesureur) unifier(d grammar.DegatLu, t int, tireur string, marteau bool) {
	candidates := armesCompatiblesDeLEffet(d.Tag, marteau)
	// responsable non joueur : un objet (projectile, charge, flaque) que ni un joueur ni un bot ne tient a cette frame
	objet := m.estObjet(d, t)
	cle := objetResponsable{tireur, d.Responsable}
	tir, n, ok := -1, 0, false
	var arme uint64
	if len(candidates) > 0 {
		tir, n, arme, ok = m.tirRecent(tireur, int(d.Joueur), d.TS, candidates)
	}
	if !ok {
		id := uint64(0)
		if len(candidates) > 0 {
			id = candidates[0]
		}
		l := m.ligne(tireur, tagDeLArme(id))
		l.NonRatt++
		if prec, vu := m.attache[cle]; objet && vu && d.TS-prec <= fenetreDeRattachementUS {
			l.NonRattachesHeritables++
		}
		return
	}
	l := m.ligne(tireur, tagDeLArme(arme))
	if n == 1 {
		l.RattachesSansAmbiguite++
	} else {
		l.RattachesAmbigus++
	}
	if objet {
		m.attache[cle] = d.TS
	}
	l.unifCles[cleUnifiee{tir, d.Victime, d.GenVictime}] = true
	if objet && tagsEffetsDisrupteur()[d.Tag] {
		l.jordanCles[cleJordan{tir, d.Responsable, d.Victime, d.GenVictime}] = true
	}
}

// tirRecent rend, parmi les tirs du tireur dans les 2 s avant `ts` dont l'arme est l'une des `candidates`, l'indice du plus recent, le
// nombre de candidats et l'arme du tir. Un tir est celui que le bilan compte : une unite, une arme du jeu, avant la queue, et pas l'Epee.
func (m *mesureur) tirRecent(tireur string, joueur int, ts uint64, candidates []uint64) (indice, n int, arme uint64, ok bool) {
	cle := auteurDArme{xuid: tireur}
	s := m.armes.tirs[cle]
	haut, _ := slices.BinarySearchFunc(s, ts, func(e grammar.FireEvent, ts uint64) int {
		if e.TimestampUS <= ts {
			return -1
		}
		return 1
	})
	indice = -1
	for i := haut - 1; i >= 0; i-- {
		e := s[i]
		if ts-e.TimestampUS > fenetreDeRattachementUS {
			break
		}
		if !e.Unit.Present || !armeDuJeu(e.WeaponID) || e.TimestampUS >= m.fin || !compatible(e.WeaponID, candidates) {
			continue
		}
		if role, a := precisionrules.RoleDeLArme(tagDeLArme(e.WeaponID)); a && role == precisionrules.RoleEpee {
			continue
		}
		if indice < 0 {
			indice, arme = i, e.WeaponID
		}
		n++
	}
	return indice, n, arme, indice >= 0
}

// estObjet dit que le responsable du degat est un objet que ni un joueur ni un bot ne tient a cette frame (projectile, charge, flaque).
func (m *mesureur) estObjet(d grammar.DegatLu, t int) bool {
	if !d.AResponsable {
		return false
	}
	xuid, piste := m.r.victime(d.Responsable, t)
	return xuid == "" && !piste
}

// chaineImpact est un couple (objet responsable, victime) d'un tireur ; impactDeJoueur, un impact a responsable joueur ou absent.
type chaineImpact struct {
	tireur string
	objet  uint16
	unite  uint16
	gen    uint8
}

type impactDeJoueur struct {
	tireur string
	ts     uint64
	unite  uint16
	gen    uint8
	effet  uint32
}

// impact compte le degat dans la regle PAR IMPACT, la meme pour toutes les armes, sans tir, sans coefficient :
//   - responsable objet : une touche par (objet, victime unite+generation) ; un enregistrement du meme couple de moins de 2 s apres le
//     DERNIER de ce couple se replie dans la touche en cours (chaine), au-dela c'est une nouvelle touche (l'index d'objet peut avoir
//     ete recycle) ;
//   - responsable joueur ou absent : une touche par (instant, victime unite+generation, effet) ; l'impact ecrit deux fois au meme
//     instant compte une fois.
func (m *mesureur) impact(d grammar.DegatLu, t int, tireur string, tagActuel uint32) {
	l := m.ligne(tireur, tagActuel)
	if m.estObjet(d, t) {
		k := chaineImpact{tireur, d.Responsable, d.Victime, d.GenVictime}
		dernier, vu := m.chaines[k]
		m.chaines[k] = d.TS
		if !vu || d.TS-dernier > fenetreDeRattachementUS {
			l.TouchesImpact++
		}
		return
	}
	k := impactDeJoueur{tireur, d.TS, d.Victime, d.GenVictime, d.Tag}
	if !m.impacts[k] {
		m.impacts[k] = true
		l.TouchesImpact++
	}
}
