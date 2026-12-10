package replay

// grenade_items.go — LES GRENADES QU'UN DISTRIBUTEUR PORTE, de leur création à leur fin, et LA
// DÉTONATION DE CELLE QU'ON TIRE.
//
// CE QUE LE FILM ÉCRIT. Les grenades d'un distributeur sont des objets ti=37 créés ATTACHÉS à l'objet du
// distributeur (i10 ouvre la porte « attaché », son handle parent nomme le distributeur), avec le
// GlobalID de leur étiquette `eqip` dans le record de création : le balayage de l'équipement porté les lit
// déjà (grammar/equipement_porte.go), résout leur famille par la même référence que l'équipement porté
// (`grenade_plasma` pour 0xcaaadcb0, l'identifiant que les ramassages nomment aussi) et les compte
// (`coverage.carriedEquipment.grenades`) sans les publier. Leur record de suppression (`del`) est lu par le
// même balayage quand la marche des trames l'atteint ; leur position à la création est celle du balayage des
// créations d'équipement du monde (`Pads.Powerups`, la voie ti=37 des socles).
//
// UNE GRENADE TIRÉE DÉTONE COMME UN PROJECTILE. Quand des tirs détruisent la grenade d'un distributeur, le
// film écrit un message `projectile_detonate` (vue A, genre 5) à la grenade, qui nomme un projectile qu'aucun
// lancer n'a créé et qu'aucune piste ne réplique, dans le MÊME paquet que la suppression de l'objet grenade sur une partie personnalisée, quelques paquets
// plus tôt que sa suppression sur un film de matchmaking ([grenadeItemEndAfterUS]).
// Mesuré sur deux films de Live Fire (grenades à plasma du distributeur en (11,37 ; 23,22) : chacune est
// supprimée dans le paquet d'une détonation de projectile, trois images après les tirs du joueur ; la paire
// précédente, ramassée, est supprimée sans détonation).
//
// Live Fire est la seule carte dont les positions de la vue A portent un index de région
// (`regionIndexBits` 2) : sans ses tables de région dans le catalogue de cartes, la vue A n'y lit aucune
// détonation et la marche perd des records. Quand la suppression d'une grenade n'est pas lue, la détonation
// seule la termine.
//
// LE LIEN EST LE LIEU ET LA VIE, jamais une fenêtre de temps seule : une détonation nomme une grenade d'un
// distributeur quand la grenade est vivante à cet instant (créée avant, sa suppression non lue avant) et que
// la détonation se tient là où elle gît ([grenadeItemReachH], [grenadeItemReachZ]). Une suppression lue doit
// tomber dans le paquet de la détonation ou juste après ([grenadeItemEndAfterUS]) : une grenade qui survit à
// la détonation n'est pas celle qui a été détruite. Les détonations qu'un lancer ou un vol publié possède
// (le handle de leur projectile, [detonationHandleBase]) ne sont jamais prises. Parmi plusieurs grenades
// qui conviennent : celle dont la suppression est lue dans le paquet de la détonation, puis la plus proche,
// puis le plus petit slot.
//
// CE QUI N'EST PAS COUVERT. Une grenade posée au SOL (lâchée par un joueur mort) n'est attachée à rien : le
// balayage de l'équipement porté ne la lit pas, ni son identité ni sa détonation ne sont publiées (aucun
// film sous la main n'en montre une tirée). Le tireur n'est pas nommé : le message de détonation ne porte
// pas d'auteur.

import (
	"cmp"
	"context"
	"log/slog"
	"math"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// GrenadeItem est une grenade posée sur un distributeur, de sa création à sa fin. T0 et T1 sont des
// frames de l'axe du document (Point.T), T1 absent quand le film ne dit aucune fin ; X, Y, Z sa position à
// la création (axes des pistes, Z la hauteur) ; R le rang de la grenade (`grenadeLabels`), -1 pour une
// famille hors d'eux ; Family la famille que son étiquette nomme ; Holder le slot de l'objet du
// distributeur (les grenades d'un même distributeur le partagent). Deto est sa détonation quand on l'a
// tirée (sa frame égale T1).
type GrenadeItem struct {
	T0     int                `json:"t0"`
	T1     *int               `json:"t1,omitempty"`
	X      float32            `json:"x"`
	Y      float32            `json:"y"`
	Z      float32            `json:"z"`
	R      int                `json:"r"`
	Family string             `json:"family"`
	Holder uint32             `json:"holder"`
	Deto   *GrenadeDetonation `json:"deto,omitempty"`
}

// GrenadeItemCoverage dit ce que le calque a lu et ce qu'il a laissé. Read : objets grenade que la marche a
// lus attachés à autre chose qu'un joueur ; Unpositioned : ceux sans position à la création (non publiés) ;
// BeforeOrigin : ceux finis avant l'origine. EndsRead : grenades publiées dont la suppression est lue ;
// Detonated : celles qu'une détonation termine ; DetonatedEndUnread : parmi elles, sans suppression lue ;
// Open : publiées sans fin. Unlinked : détonations de genre 5 qu'aucun lancer, vol ni grenade de
// distributeur ne possède.
type GrenadeItemCoverage struct {
	Read               int `json:"read"`
	Unpositioned       int `json:"unpositioned"`
	BeforeOrigin       int `json:"beforeOrigin"`
	Published          int `json:"published"`
	EndsRead           int `json:"endsRead"`
	Detonated          int `json:"detonated"`
	DetonatedEndUnread int `json:"detonatedEndUnread"`
	Open               int `json:"open"`
	Unlinked           int `json:"unlinked"`
}

// grenadeItemReachH et grenadeItemReachZ bornent la distance de la position d'une grenade à sa création à
// sa détonation : mesurée à 0,06 m et 0,11 m à l'horizontale, 0,31 m et 0,18 m en hauteur (les grenades
// flottent au-dessus du distributeur, sur ses deux prises), sur les deux films. Les autres détonations
// sans propriétaire du premier film (64) se tiennent à 2,3 m ou plus de tout distributeur.
const (
	grenadeItemReachH = 0.5
	grenadeItemReachZ = 1.0
)

// grenadeItemEndAfterUS borne le délai après lequel une suppression lue nomme encore la grenade qu'une
// détonation a détruite. Mesuré : 0 ms (même paquet) sur les parties personnalisées (deux films de Live
// Fire) ; 117, 133 et 168 ms sur un film de matchmaking de Recharge, dont les trois grenades tirées d'un
// distributeur sont supprimées 4 à 5 frames après leur détonation (celle de 133 ms est la mort par
// détonation à distance). La grenade intacte de la paire n'est supprimée qu'au plus tôt 368 ms après la
// détonation de sa sœur : la borne tient entre 168 et 368 ms. L'ancienne borne de 66 ms, mesurée sur des
// parties personnalisées seules, laissait toutes les grenades tirées d'un film de matchmaking sans
// détonation. Mesure et correctif repris de la copie du contributeur llampwall (projet Hindsight, voir
// `NOTICE.md`), réécrits ici.
const grenadeItemEndAfterUS uint64 = 250_000

// grenadeRanks nomme le rang de chaque famille de grenade, dans l'ordre de `grenadeLabels` (fragmentation,
// plasma, dynamo, pointes ; refdata replay_labels.json), l'ordre de tout rang de grenade du document.
var grenadeRanks = map[string]int{
	usageFamilyGrenadeFrag: 0, usageFamilyGrenadePlasma: 1, "grenade_dynamo": 2, usageFamilyGrenadeSpike: 3,
}

// grenadeItemInputs est ce que l'assemblage du calque reçoit.
type grenadeItemInputs struct {
	reads       []types.CarriedEquipmentRead
	creations   []types.EquipmentCreation
	detos       []types.ProjectileDetonation
	throws      []grammar.GrenadeThrow
	projectiles []types.ProjectileTrack
	refs        *referenceDesObjetsPortes
	bipeds      map[uint32]bool
	origin      uint64
	step        uint64
}

// grenadeItemLife est un objet grenade pendant l'assemblage du calque.
type grenadeItemLife struct {
	life      types.LifeKey
	holder    uint32
	family    string
	createdUS uint64
	endUS     uint64
	endRead   bool
	x, y, z   float32
	deto      *types.ProjectileDetonation
}

// buildGrenadeItems assemble les grenades des distributeurs et lie chacune de celles qu'on a tirées à sa
// détonation.
func buildGrenadeItems(in grenadeItemInputs) ([]GrenadeItem, GrenadeItemCoverage) {
	var cov GrenadeItemCoverage
	if in.step == 0 {
		return nil, cov
	}
	lives := grenadeItemLives(in, &cov)
	lierLesDetonationsAuxGrenades(lives, in, &cov)
	var out []GrenadeItem
	for _, g := range lives {
		if it, ok := publierLaGrenade(g, in, &cov); ok {
			out = append(out, it)
		}
	}
	slices.SortStableFunc(out, func(a, b GrenadeItem) int {
		return cmp.Or(cmp.Compare(a.T0, b.T0), cmp.Compare(a.Holder, b.Holder))
	})
	cov.Published = len(out)
	return out, cov
}

// lierLesDetonationsAuxGrenades pose sur chaque grenade de `lives` la détonation que [grenadeShotBy] lui
// trouve, dans l'ordre du temps. Une détonation qu'un lancer ou un vol publié possède, ou sans projectile ni
// position, est ignorée ; une détonation sans grenade se compte dans `cov.Unlinked`.
func lierLesDetonationsAuxGrenades(lives []*grenadeItemLife, in grenadeItemInputs, cov *GrenadeItemCoverage) {
	owned := ownedDetonationHandles(in.throws, in.projectiles)
	detos := slices.Clone(in.detos)
	slices.SortStableFunc(detos, func(a, b types.ProjectileDetonation) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	for i := range detos {
		d := &detos[i]
		if d.Genre != grammar.GenreProjectileDetonate || !d.HasProjectile || !d.HasPosition || owned[d.Projectile] {
			continue
		}
		if g := grenadeShotBy(lives, d); g != nil {
			g.deto = d
			continue
		}
		cov.Unlinked++
	}
}

// publierLaGrenade rend l'objet publié de la grenade `g` et met à jour `cov` ; faux (et la grenade
// comptée dans `cov.BeforeOrigin`) quand sa fin est connue et tombe avant l'origine de l'axe.
func publierLaGrenade(g *grenadeItemLife, in grenadeItemInputs, cov *GrenadeItemCoverage) (GrenadeItem, bool) {
	// Une grenade tirée finit à sa détonation, l'instant où elle est détruite (la frame de Deto égale T1) : sa
	// suppression peut n'être lue que quelques paquets plus tard ([grenadeItemEndAfterUS]).
	end := g.endUS
	if g.deto != nil {
		end = g.deto.TimestampUS
	}
	if (g.endRead || g.deto != nil) && end < in.origin {
		cov.BeforeOrigin++
		return GrenadeItem{}, false
	}
	it := GrenadeItem{T0: itemFrame(g.createdUS, in.origin, in.step), X: round2(g.x), Y: round2(g.y), Z: round2(g.z),
		R: -1, Family: g.family, Holder: g.holder}
	if r, ok := grenadeRanks[g.family]; ok {
		it.R = r
	}
	switch {
	case g.endRead || g.deto != nil:
		t1 := itemFrame(end, in.origin, in.step)
		it.T1 = &t1
	default:
		cov.Open++
	}
	if g.endRead {
		cov.EndsRead++
	}
	if g.deto != nil {
		cov.Detonated++
		if !g.endRead {
			cov.DetonatedEndUnread++
		}
		it.Deto = &GrenadeDetonation{T: itemFrame(g.deto.TimestampUS, in.origin, in.step),
			X: round2(g.deto.X), Y: round2(g.deto.Y), Z: round2(g.deto.Z)}
	}
	return it, true
}

// grenadeItemLives lit les objets grenade attachés à autre chose qu'un joueur, avec leur position à la
// création et leur suppression lue, dans l'ordre de création.
func grenadeItemLives(in grenadeItemInputs, cov *GrenadeItemCoverage) []*grenadeItemLife {
	where := map[types.LifeKey][3]float32{}
	for _, c := range in.creations {
		k := types.LifeKey{Slot: c.Slot, Gen: c.Gen}
		if _, seen := where[k]; !seen {
			where[k] = [3]float32{c.X, c.Y, c.Z}
		}
	}
	var lives []*grenadeItemLife
	byLife := map[types.LifeKey]*grenadeItemLife{}
	for _, l := range in.reads {
		switch l.Kind {
		case types.CarriedNew:
			if !l.HasGlobalID || in.bipeds[l.Carrier] {
				continue
			}
			family, issue := in.refs.famille(l.GlobalID)
			if issue != identiteGrenade {
				continue
			}
			cov.Read++
			p, ok := where[l.Object]
			if !ok {
				cov.Unpositioned++
				continue
			}
			g := &grenadeItemLife{life: l.Object, holder: l.Carrier, family: family, createdUS: l.TimestampUS,
				x: p[0], y: p[1], z: p[2]}
			lives = append(lives, g)
			byLife[l.Object] = g
		case types.CarriedDel:
			if g := byLife[l.Object]; g != nil && !g.endRead && l.TimestampUS >= g.createdUS {
				g.endUS, g.endRead = l.TimestampUS, true
			}
		}
	}
	return lives
}

// ownedDetonationHandles liste les handles de détonation qu'un lancer ou un vol publié possède : la vie du
// projectile sans la base de la bande ([detonationHandleBase]).
func ownedDetonationHandles(throws []grammar.GrenadeThrow, projectiles []types.ProjectileTrack) map[types.LifeKey]bool {
	out := map[types.LifeKey]bool{}
	for _, th := range throws {
		if th.HasLife && th.Life.Slot >= detonationHandleBase {
			out[types.LifeKey{Slot: th.Life.Slot - detonationHandleBase, Gen: th.Life.Gen}] = true
		}
	}
	for _, p := range projectiles {
		if p.Slot >= detonationHandleBase {
			out[types.LifeKey{Slot: p.Slot - detonationHandleBase, Gen: p.Gen}] = true
		}
	}
	return out
}

// grenadeShotBy rend la grenade de distributeur que la détonation `d` a détruite (la règle de l'en-tête),
// nil quand aucune ne convient.
func grenadeShotBy(lives []*grenadeItemLife, d *types.ProjectileDetonation) *grenadeItemLife {
	var best *grenadeItemLife
	bestSame, bestH := false, math.MaxFloat64
	for _, g := range lives {
		h, ok := distanceDeLaGrenadeCandidate(g, d)
		if !ok {
			continue
		}
		same := g.endRead && g.endUS == d.TimestampUS
		if best == nil || (same && !bestSame) || (same == bestSame && (h < bestH || (h == bestH && g.life.Slot < best.life.Slot))) {
			best, bestSame, bestH = g, same, h
		}
	}
	return best
}

// distanceDeLaGrenadeCandidate rend la distance horizontale entre la grenade `g` et la détonation `d`, et
// vrai quand `g` peut avoir été détruite par `d` : sans détonation déjà liée, créée au plus tard à l'instant de `d`,
// fin lue (si elle l'est) dans la fenêtre [grenadeItemEndAfterUS] qui suit, et à portée horizontale et verticale.
func distanceDeLaGrenadeCandidate(g *grenadeItemLife, d *types.ProjectileDetonation) (float64, bool) {
	if g.deto != nil || g.createdUS > d.TimestampUS {
		return 0, false
	}
	if g.endRead && (g.endUS < d.TimestampUS || g.endUS > d.TimestampUS+grenadeItemEndAfterUS) {
		return 0, false
	}
	h := math.Hypot(float64(d.X-g.x), float64(d.Y-g.y))
	if h > grenadeItemReachH || math.Abs(float64(d.Z-g.z)) > grenadeItemReachZ {
		return 0, false
	}
	return h, true
}

// itemFrame est un instant sur l'axe de frames du document ([frameOf]) ; un instant avant l'origine est la
// frame 0 (une grenade déjà sur son distributeur quand l'axe du film commence).
func itemFrame(us, origin, step uint64) int {
	return max(0, frameOf(us, origin, step))
}

// poserLesGrenadesDeDistributeur publie les grenades des distributeurs et leurs détonations.
func (a *assemblage) poserLesGrenadesDeDistributeur() {
	items, cov := buildGrenadeItems(grenadeItemInputs{
		reads: a.opt.CarriedEquipment, creations: a.opt.Pads.Powerups.Creations, detos: a.opt.Detonations,
		throws: a.opt.Grenades, projectiles: a.opt.Projectiles,
		refs:   nouvelleReferenceDesObjetsPortes(a.opt.EquipmentEnergy, a.opt.Labels.EquipmentFamilies),
		bipeds: publishedSlots(a.doc.Tracks), origin: a.origin, step: a.step,
	})
	a.doc.GrenadeItems = items
	a.doc.Coverage.GrenadeItems = &cov
	logGrenadeItemCoverage(a.ctx, cov)
}

func logGrenadeItemCoverage(ctx context.Context, cov GrenadeItemCoverage) {
	slog.InfoContext(ctx, "replay: grenades de distributeur",
		"lues", cov.Read, "publiees", cov.Published, "sansPosition", cov.Unpositioned, "avantOrigine", cov.BeforeOrigin,
		"finsLues", cov.EndsRead, "detonees", cov.Detonated, "detoneesSansFinLue", cov.DetonatedEndUnread,
		"ouvertes", cov.Open, "sansProprietaire", cov.Unlinked)
}
