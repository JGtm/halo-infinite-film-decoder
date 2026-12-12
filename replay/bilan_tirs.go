package replay

// bilan_tirs.go — LE BILAN DES TIRS D'UN JOUEUR, PAR ARME : CE QUE L'API COMPTE, RAMENE DEPUIS CE QUE LE FILM ECRIT.
//
// Le film n'ecrit pas le nombre de tirs que l'API compte. Le jeu numerote les tirs de chaque joueur modulo 256, a CHAQUE tir, ecrit
// ou non (document_numerotation.go) ; l'API compte un tir par projectile sorti du canon. Le bilan par joueur et par arme
// ([ShotStat.Weapons]) tient les deux ensemble, selon la REGLE COMMUNE A TOUS LES MODES :
//
//	tirs = numerotation, moins les sauts attribues au Rayon de Sentinelle, plus ses coups (chargeur ou rafales),
//	       plus les tirs que les armes a plusieurs projectiles tirent de plus (canon ou projectiles crees),
//	       plus les projectiles secondaires du Marteau.
//
// Pour une arme ordinaire (un projectile par tir, tous ses tirs ecrits) le terme ajoute est nul : le total est la numerotation. Les
// regles par arme sont dans `precisionrules/data/regles.tsv` ; ce fichier les applique :
//
//   - UN TIR ECRIT = UN TIR, range sous l'arme du tir ; un trou de numerotation (des tirs que le film n'ecrit pas) va a l'arme du tir
//     qui le revele, l'arme tenue ;
//   - le Rayon de Sentinelle (aucun tir ecrit) : les sauts de numerotation qu'une de ses rafales recouvre lui reviennent ; ses coups
//     se lisent ensuite sur les baisses du chargeur (bilan_munitions.go), a defaut sur les rafales (approximatif) ;
//   - le Calcineur : tirs ecrits fois les projectiles par tir du canon ([weaponcanon]) ;
//   - une arme dont le film ecrit les projectiles crees (Cremateur, Dechiqueteur, Marteau) compte un tir par projectile cree
//     (bilan_creations.go) ; le Pistolet a plasma compte un tir par projectile cree quand le tir en cree, sinon un ;
//   - l'Epee n'a aucun tir ;
//   - les armes de vehicule et les tourelles, qui n'ecrivent aucun tir (Ghost, Banshee, Chopper ; tourelles du Warthog, du Wasp, du
//     Wraith, du Scorpion et du Falcon) : les tirs d'avant le premier tir ecrit quand une de leurs rafales le precede, la part lue sur le
//     compteur de tirs du tableau des scores, puis, approximatifs, les trous a la cadence ou au modele du tag (rien pour le Scorpion et le
//     Falcon) et leurs rafales apres le dernier tir ecrit (bilan_vehicules.go, bilan_vehicules_estimes.go) ;
//   - aucun tir ecrit apres le debut de la queue du film ([axeDeFrames.finDuMatchUS]) : l'API ne le compte pas ;
//   - UN MESSAGE DE TIR SANS UNITE N'EST PAS UN TIR : il n'entre ni dans la numerotation ni dans le bilan. Mesure du 2026-12-09 sur le parc :
//     116 tels messages chez 72 joueurs, jamais de visee, des identifiants d'arme sans forme connue, des numeros sans suite (0, 53, 166) ;
//     sur 084a804d, un numero 53 entre deux tirs de fusil 16 et 19 faisait compter +37 puis +222 pour trois tirs reels.
//   - UN MESSAGE DE TIR D'UNE ARME QUE LE JEU NE CONNAIT PAS N'EST PAS UN TIR, meme s'il nomme une unite : le haut de son identifiant (le
//     tag `weap`, que le film ecrit ; zero quand il ne l'ecrit pas) est absent du catalogue des canons du decodeur ([weaponcanon.Lookup],
//     tous les tags `weap` du jeu). C'est une lecture, pas un repli. Sur 9b3b9c1a, un numero 80 d'une telle arme entre les tirs de fusil 42
//     et 43 placait la tete en avant, et le tir 44 se lisait ensuite comme un tour : +256 pour deux tirs reels.
//
// CE QUI EST APPROXIMATIF EST DIT, ET NOMME. Une regle qui repose sur un repli (les rafales a defaut du chargeur, la batterie du Marteau a
// defaut des projectiles crees, les tirs ecrits d'une arme dont les projectiles ne se lisent pas, la cadence ou le modele du tag d'une arme
// de vehicule, les coefficients ajustes des touches) porte sa part dans [WeaponStat.ShotsApprox] ou [WeaponStat.HitsApprox] ; un bot est
// approximatif en entier. Chaque part approximative est un repli du registre (`internal/facts/fallback`, tranche `replay/precision`), compte
// par film dans `coverage.fallbacks` : le jour ou le film se lit mieux, la regle devient caduque et son compte le dit. Le bilan publie la
// part, jamais un verdict.

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
	"github.com/JGtm/halo-infinite-film-decoder/weaponcanon"
)

// queueDuFilmUS est la duree, en microsecondes, que l'API retranche a la fin du film : un tir ecrit apres elle n'est pas compte.
// Mesure : la queue vaut 229 images de 33 ms (7,6 s) sur 1 170 matchs sur 1 362.
const queueDuFilmUS = 7_557_000

// finDuMatchUS rend l'instant du film (microsecondes) a partir duquel un tir ou une touche n'est plus compte : la fin de l'axe moins
// la queue du film. Un axe sans pas, ou aussi court que la queue, n'a pas de fin : rien n'est retranche.
func (axe axeDeFrames) finDuMatchUS() uint64 {
	duree := uint64(max(axe.frames, 0)) * axe.step //nolint:gosec // frames positif
	if axe.step == 0 || duree <= queueDuFilmUS {
		return math.MaxUint64
	}
	return axe.origin + duree - queueDuFilmUS
}

// WeaponStat est le bilan d'une arme d'un joueur : ses tirs et ses touches, et la part de chacun qui vient d'une regle ajustee ou
// d'un repli. Un lecteur qui veut la precision de l'arme divise `hits` par `shots` ; il lit `shotsApprox` et `hitsApprox` pour
// savoir ce que la valeur doit a une approximation.
type WeaponStat struct {
	// Weapon est l'identifiant global de l'arme, meme forme que [Shot.Weapon] ; absent pour les touches dont aucune source ne nomme l'arme.
	Weapon string `json:"w,omitempty"`
	// Shots est le nombre de tirs de l'arme (regle commune, cf. l'en-tete) ; Hits celui de ses touches, au centieme, coefficients compris
	// (touches_regles.go).
	Shots int     `json:"shots"`
	Hits  float64 `json:"hits"`
	// ShotsApprox est la part des tirs qui vient d'un repli, HitsApprox celle des touches qui vient d'un coefficient ajuste, d'une cible
	// bot, objet ou vehicule, ou d'un projectile cree compte par un coefficient. Zero : le compte de l'arme n'en depend pas.
	ShotsApprox int     `json:"shotsApprox,omitempty"`
	HitsApprox  float64 `json:"hitsApprox,omitempty"`
	// Zones range les touches de l'arme par zone du corps (`head`, `chest`, `pelvis`, `leftArm`, `rightArm`, `leftLeg`, `rightLeg`) : chaque
	// touche comptee dans Hits ajoute son poids a la zone de son message, selon les memes regles, poids et arrondi. ZoneUnknown est la part
	// des touches sans zone (zone 0 ou inconnue du film, touche d'un projectile cree). Un bot garde la zone que le film ecrit, qu'il soit cible ou tireur. La somme de Zones et de ZoneUnknown vaut
	// Hits, au centieme pres de chaque terme. Zones est absent quand il est vide, ZoneUnknown quand il est nul.
	Zones       map[string]float64 `json:"zones,omitempty"`
	ZoneUnknown float64            `json:"zoneUnknown,omitempty"`
}

// armeDuBilan est le bilan en cours d'une arme (par tag) d'un joueur.
type armeDuBilan struct {
	id                 uint64
	shots, shotsApprox int
	hits, hitsApprox   float64
	// zones et sansZone partagent `hits` par zone du corps : leur somme vaut `hits`.
	zones    map[string]float64
	sansZone float64
	// ecrits est le nombre de tirs ecrits de l'arme, instants leurs instants (microsecondes du film).
	ecrits   int
	instants []uint64
	// dates sont les tirs de l'arme rendus a leur instant (microsecondes du film), regle de l'arme comprise : leur somme est `shots`. Le
	// compte du bilan a un instant se lit sur elles (bilan_vehicules.go).
	dates []tirsDates
}

// tirsDates sont `n` tirs comptes a l'instant `us`.
type tirsDates struct {
	us uint64
	n  int
}

// ajouter compte `n` tirs a l'instant `us`.
func (a *armeDuBilan) ajouter(us uint64, n int) {
	a.shots += n
	a.dates = append(a.dates, tirsDates{us: us, n: n})
}

// poser remplace les tirs de l'arme par un tir a chacun des instants `instants`.
func (a *armeDuBilan) poser(instants []uint64) {
	a.shots, a.dates = 0, make([]tirsDates, 0, len(instants))
	for _, us := range instants {
		a.ajouter(us, 1)
	}
}

// multiplier compte chaque tir de l'arme `k` fois.
func (a *armeDuBilan) multiplier(k int) {
	a.shots *= k
	for i := range a.dates {
		a.dates[i].n *= k
	}
}

// compterTouche ajoute `valeur` aux touches de l'arme, dans la zone du corps `zone` (vide : sans zone).
func (a *armeDuBilan) compterTouche(valeur float64, zone string) {
	a.hits += valeur
	if zone == "" {
		a.sansZone += valeur
		return
	}
	if a.zones == nil {
		a.zones = map[string]float64{}
	}
	a.zones[zone] += valeur
}

// tirsJusqua rend les tirs du joueur comptes jusqu'a l'instant `us` compris, sans les armes que `sauf` ecarte.
func (m armesDuJoueur) tirsJusqua(us uint64, sauf func(tag uint32) bool) int {
	n := 0
	for tag, a := range m {
		if sauf(tag) {
			continue
		}
		for _, d := range a.dates {
			if d.us <= us {
				n += d.n
			}
		}
	}
	return n
}

// armesDuJoueur range le bilan en cours de chaque arme d'un joueur, par tag d'arme (32 bits hauts de l'identifiant ; zero : aucune arme
// nommee).
type armesDuJoueur map[uint32]*armeDuBilan

// total rend le nombre de tirs d'un joueur : la somme des tirs de ses armes.
func (m armesDuJoueur) total() int {
	n := 0
	for _, a := range m {
		n += a.shots
	}
	return n
}

// ordinaires rend, pour les armes que le film ecrit tir pour tir (celles dont le role est vide dans `regles.tsv` : un projectile par tir, tous
// ecrits), les tirs ecrits et les tirs comptes. Le Rayon (aucun tir ecrit), l'Epee, le Calcineur et les armes dont les tirs se lisent sur les
// projectiles crees n'y sont pas : leur compte ne se compare pas aux tirs ecrits.
func (m armesDuJoueur) ordinaires() (ecrits, tirs int) {
	for tag, a := range m {
		if _, aRole := precisionrules.RoleDeLArme(tag); aRole {
			continue
		}
		ecrits += a.ecrits
		tirs += a.shots
	}
	return ecrits, tirs
}

// totalDesTouches rend les touches d'un joueur : la somme des touches de ses armes, coefficients compris. La somme se fait dans l'ordre des
// tags : l'addition de flottants n'est pas associative, et l'ordre d'une table donnerait un total arrondi qui change d'un passage a l'autre.
func (m armesDuJoueur) totalDesTouches() float64 {
	tags := make([]uint32, 0, len(m))
	for tag := range m {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	n := 0.0
	for _, tag := range tags {
		n += m[tag].hits
	}
	return n
}

// armesDuBilan range le bilan en cours de chaque arme, par joueur.
type armesDuBilan map[string]armesDuJoueur

// arme rend le bilan de l'arme `id` du joueur `cle`, cree au premier appel ; l'identifiant garde est celui du premier tir lu.
func (b armesDuBilan) arme(cle string, id uint64) *armeDuBilan {
	m := b[cle]
	if m == nil {
		m = armesDuJoueur{}
		b[cle] = m
	}
	tag := tagDeLArme(id)
	if id == 0 {
		tag = 0
	}
	a := m[tag]
	if a == nil {
		a = &armeDuBilan{id: id}
		m[tag] = a
	}
	return a
}

// bilanDesTirs compte, par joueur resolu, les tirs ecrits, la numerotation des tirs et les messages et touches.
type bilanDesTirs map[string]*ShotStat

func (b bilanDesTirs) de(cle string) *ShotStat {
	if b[cle] == nil {
		b[cle] = &ShotStat{XUID: cle}
	}
	return b[cle]
}

// bot marque la fiche de `cle` comme celle d'un bot de bid `bid` : elle n'a pas d'identifiant de joueur.
func (b bilanDesTirs) bot(cle, bid string) *ShotStat {
	s := b.de(cle)
	s.XUID, s.Bid, s.Bot = "", bid, true
	return s
}

// cleDuTireur rend la cle de bilan du joueur que l'index `i` designe a l'instant `ts` : son xuid pour un humain, la cle de son
// entree de roster pour un bot (`bot`), faux quand l'index ne resout personne.
func (r resolveurDeTouches) cleDuTireur(i int, ts uint64) (cle string, bot, ok bool) {
	xuid, res := xuidALaFrame(r.humains, i, r.frameBornee(ts))
	switch res {
	case destinataireResolu:
		return xuid, false, true
	case destinataireSansHumain:
		if b, trouve := r.bots[i]; trouve {
			return b.cle, true, true
		}
	}
	return "", false, false
}

// botDuRoster est l'identite d'un bot du roster : la cle de son bilan et son identifiant stable.
type botDuRoster struct{ cle, bid string }

// botsDuRoster rend, par index de joueur du film, le bot que le roster y place.
func botsDuRoster(roster []RosterEntry) map[int]botDuRoster {
	out := map[int]botDuRoster{}
	for _, e := range roster {
		if !e.Bot {
			continue
		}
		cle := "bot:" + e.Bid
		if e.Bid == "" {
			cle = fmt.Sprintf("bot#%d", e.FilmIndex)
		}
		out[e.FilmIndex] = botDuRoster{cle: cle, bid: e.Bid}
	}
	return out
}

// fiche rend la fiche de bilan de `cle`, marquee bot quand `bot`.
func (b bilanDesTirs) fiche(cle string, bot bool, r resolveurDeTouches, i int) *ShotStat {
	if bot {
		return b.bot(cle, r.bots[i].bid)
	}
	return b.de(cle)
}

// compteurDeTirs porte ce que le compte des tirs d'un film lit et tient a jour.
type compteurDeTirs struct {
	r       resolveurDeTouches
	in      HitInput
	bilan   bilanDesTirs
	armes   armesDuBilan
	fin     uint64
	numeros map[string]*numerotationDuTireur
	// dernier est l'instant du dernier evenement de chaque joueur : un saut de numerotation s'etend de la depuis l'evenement qui le revele.
	dernier map[string]uint64
	rayons  map[string][]intervalleDeRafale
	// vehicules suit les joueurs qui tirent avec une arme de vehicule ou une tourelle (bilan_vehicules.go).
	vehicules suiviDesVehicules
	// replis compte les parts approximatives du bilan, chacune sous son nom de registre ; nil ne compte rien.
	replis *fallback.Compteur
}

// compterLesTirs ajoute au bilan les tirs ecrits et la numerotation des tirs de chaque joueur, par arme, puis applique les regles par
// arme que la numerotation ne suffit pas a donner (cf. l'en-tete du fichier).
func compterLesTirs(fire []grammar.FireEvent, r resolveurDeTouches, in HitInput, bilan bilanDesTirs, armes armesDuBilan) {
	c := &compteurDeTirs{r: r, in: in, bilan: bilan, armes: armes, fin: r.axe.finDuMatchUS(),
		numeros: map[string]*numerotationDuTireur{}, dernier: map[string]uint64{}, rayons: rafalesDuRayon(in.Bursts, r),
		vehicules: suivreLesVehicules(in.Bursts, r), replis: in.replis}
	// LA NUMEROTATION EST CELLE D UN JOUEUR, pas celle d un index : deux humains successifs sur le meme index (un remplacant) ont chacun la leur,
	// et le saut du premier numero du remplacant ne se compte pas contre le dernier du partant.
	tries := slices.Clone(fire)
	slices.SortStableFunc(tries, func(a, b grammar.FireEvent) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	for _, e := range tries {
		if e.HasShooter && e.Unit.Present && armeDuJeu(e.WeaponID) && e.TimestampUS < c.fin { // ni sans unite, ni d'une arme inconnue (cf. l'en-tete)
			c.unTir(e)
		}
	}
	c.appliquerLesRoles()
	c.compterLesVehicules()
}

// unTir compte l'evenement de tir `e` : son saut de numerotation, rendu a l'arme du tir, sauf la part que le Rayon recouvre.
func (c *compteurDeTirs) unTir(e grammar.FireEvent) {
	cle, bot, ok := c.r.cleDuTireur(e.FilmIndex, e.TimestampUS)
	if !ok {
		return
	}
	if role, aRole := precisionrules.RoleDeLArme(tagDeLArme(e.WeaponID)); aRole && role == precisionrules.RoleEpee {
		return
	}
	if c.numeros[cle] == nil {
		c.numeros[cle] = &numerotationDuTireur{}
	}
	s := c.bilan.fiche(cle, bot, c.r, e.FilmIndex)
	s.ShotEvents++
	n := c.numeros[cle].saut(int(e.FireNumber), e.Unit.Slot, e.TimestampUS)
	if _, deja := c.dernier[cle]; deja {
		c.vehicules.noter(cle, c.dernier[cle], e.TimestampUS, max(n-1, 0))
	} else {
		c.vehicules.premierTir(cle, e.TimestampUS, int(e.FireNumber))
	}
	if trou := n - 1; trou > 0 && c.rayons[cle] != nil && recouvre(c.rayons[cle], c.dernier[cle], e.TimestampUS) {
		rayon := c.armes.arme(cle, rayonDuCatalogue())
		rayon.ajouter(e.TimestampUS, trou)
		rayon.shotsApprox += trou
		c.replis.Declenche(fallback.NomTirsDuRayonParSesRafales)
		n -= trou
	}
	c.dernier[cle] = e.TimestampUS
	a := c.armes.arme(cle, e.WeaponID)
	a.ajouter(e.TimestampUS, n)
	a.ecrits++
	a.instants = append(a.instants, e.TimestampUS)
}

// rayonDuCatalogue rend l'identifiant du Rayon de Sentinelle tel que le catalogue des canons le donne.
func rayonDuCatalogue() uint64 {
	return weaponcanon.IDCatalogue(precisionrules.ArmesDuRole(precisionrules.RoleRayon)[0])
}

// appliquerLesRoles applique a chaque arme de chaque joueur la regle de son role : Epee sans tir, Calcineur par ses projectiles, les armes
// dont les projectiles crees se lisent par ces projectiles.
func (c *compteurDeTirs) appliquerLesRoles() {
	creations := compterLesCreations(c.in, c.r, c.fin)
	for cle, m := range c.armes {
		for tag, a := range m {
			role, ok := precisionrules.RoleDeLArme(tag)
			if !ok {
				continue
			}
			switch role {
			case precisionrules.RoleMultiProjectile:
				if canon, trouve := weaponcanon.Lookup(a.id); trouve && canon.ProjectilesParTir > 1 {
					a.multiplier(canon.ProjectilesParTir)
				}
			case precisionrules.RoleCremateur, precisionrules.RoleDechiqueteur, precisionrules.RoleMarteau:
				creations.remplacer(cle, role, a)
			case precisionrules.RolePlasma:
				creations.completerLePlasma(cle, a, c.r.axe)
			}
		}
	}
	creations.ajouterLesArmesSansTir(c.armes, c.bilan)
	if c.in.RandomStarts {
		creations.ajouterLesTouchesDuCremateur(c.armes)
	}
}

// arreterLesBilans pose les armes de chaque joueur, calcule les deux rapports et le verdict, trie le bilan par xuid (les bots d'abord, sans xuid, par
// identifiant) et complete la couverture de leur compte. Un bot n'est jamais suffisant.
func arreterLesBilans(bilan bilanDesTirs, armes armesDuBilan, lecturePleine bool, cov *HitCoverage, replis *fallback.Compteur) []ShotStat {
	stats := make([]ShotStat, 0, len(bilan))
	for cle, s := range bilan {
		s.Weapons = fichesDesArmes(armes[cle], s.Bot, replis)
		s.Shots = armes[cle].total()
		s.Hits = int(math.Round(armes[cle].totalDesTouches()))
		s.ecritsOrdinaires, s.tirsOrdinaires = armes[cle].ordinaires()
		evaluerLaSuffisance(s, lecturePleine)
		if s.Sufficient {
			cov.Sufficient++
		}
		stats = append(stats, *s)
	}
	slices.SortFunc(stats, func(a, b ShotStat) int {
		return cmp.Or(cmp.Compare(a.XUID, b.XUID), cmp.Compare(a.Bid, b.Bid))
	})
	cov.Players = len(stats)
	return stats
}

// evaluerLaSuffisance calcule les rapports d'un joueur et son verdict de suffisance, sur ses tirs et ses touches du moment. La couverture
// se mesure sur les seules armes ordinaires ([armesDuJoueur.ordinaires]) ; un joueur sans arme ordinaire a une couverture de 0 et n'est pas
// suffisant : tout son compte repose sur des regles par arme, que la couverture ne peut pas controler.
func evaluerLaSuffisance(s *ShotStat, lecturePleine bool) {
	s.DamageDealt, s.DamageTaken = math.Round(s.DamageDealt*10)/10, math.Round(s.DamageTaken*10)/10
	s.Coverage, s.Duplicates = 0, 0
	if s.tirsOrdinaires > 0 {
		s.Coverage = float64(s.ecritsOrdinaires) / float64(s.tirsOrdinaires)
	}
	if s.Hits > 0 {
		s.Duplicates = float64(s.Messages) / float64(s.Hits)
	}
	s.Sufficient = !s.Bot && lecturePleine && s.tirsOrdinaires > 0 && s.Hits > 0 && s.Coverage >= minCouvertureDesTirs && s.Duplicates < maxDoublonsDeTouches
}

// fichesDesArmes rend les lignes publiees des armes d'un joueur, triees par identifiant ; une arme sans tir ni touche n'en a pas. Un
// bot est approximatif en entier : chaque ligne d'un bot compte son repli.
func fichesDesArmes(m armesDuJoueur, bot bool, replis *fallback.Compteur) []WeaponStat {
	var out []WeaponStat
	for _, a := range m {
		if a.shots == 0 && a.hits == 0 {
			continue
		}
		w := WeaponStat{Shots: a.shots, Hits: arrondiAuCentieme(a.hits), ShotsApprox: a.shotsApprox, HitsApprox: arrondiAuCentieme(a.hitsApprox),
			ZoneUnknown: arrondiAuCentieme(a.sansZone)}
		for zone, v := range a.zones {
			if w.Zones == nil {
				w.Zones = map[string]float64{}
			}
			w.Zones[zone] = arrondiAuCentieme(v)
		}
		if a.id != 0 {
			w.Weapon = formatWeaponID(a.id)
		}
		if bot {
			w.ShotsApprox, w.HitsApprox = w.Shots, w.Hits
			replis.Declenche(fallback.NomBilanDuBotApproximatifEnEntier)
		}
		out = append(out, w)
	}
	slices.SortFunc(out, func(a, b WeaponStat) int { return cmp.Compare(a.Weapon, b.Weapon) })
	return out
}

// arrondiAuCentieme arrondit un compte de touches au centieme : les coefficients s'additionnent en flottants.
func arrondiAuCentieme(v float64) float64 { return math.Round(v*100) / 100 }

// armeDuJeu dit que l'identifiant d'arme `id` d'un message de tir nomme une arme du jeu : son tag `weap` est au catalogue des canons.
func armeDuJeu(id uint64) bool {
	_, ok := weaponcanon.Lookup(id)
	return ok
}
