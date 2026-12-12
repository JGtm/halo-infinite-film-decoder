package replay

// flag_lacher_objet.go — LA POSITION DU LACHER, LUE SUR L'OBJET DRAPEAU : le dernier point de la vie libre nee au lacher,
// que la piste du porteur date le lacher ou non.

import (
	"math"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// repositionFlagDrops remplace la position de LACHER par le dernier point de la piste LIBRE.
//
// POURQUOI CE N'EST PAS LA MEME POSITION. `dropped` valait la derniere position du PORTEUR :
// c'est la ou il est mort, pas la ou l'objet repose. Un drapeau tombe, roule et s'immobilise ;
// sa piste libre le suit jusqu'a ce qu'il cesse d'emettre, c'est-a-dire jusqu'a son repos.
//
// UNE FIN CHEZ LUI N'EST PAS UN LACHER : capture, retour credite ou rentree de l'objet, le
// drapeau rentre a sa base et sa position vient du socle. Elle n'est donc jamais repositionnee.
func repositionFlagDrops(raws []flagCarryRaw, ctx flagCarryCtx, scan FlagCarryScan) int {
	if len(scan.Free) == 0 {
		return 0
	}
	// Les lachers que la piste du porteur date passent d'abord : la vie libre qui en explique un n'est plus a prendre
	// pour un lacher que la piste ne date pas ([flagFreeAtUnreadDrop]).
	moved, prises := 0, map[types.LifeKey]bool{}
	for i := range raws {
		if !raws[i].finSansRetour() || raws[i].lacherNonLu {
			continue
		}
		if l, ok := flagFreeAtDrop(raws[i], ctx, scan); ok {
			prises[l.Key] = true
			moved += reposeLeLacher(&raws[i], l)
		}
	}
	var finsNonLues []int64
	for _, r := range raws {
		if r.finSansRetour() && r.lacherNonLu {
			finsNonLues = append(finsNonLues, r.t1)
		}
	}
	for i := range raws {
		if !raws[i].finSansRetour() || !raws[i].lacherNonLu {
			continue
		}
		if l, ok := flagFreeAtUnreadDrop(raws[i], finsNonLues, ctx, scan, prises); ok {
			raws[i].lacherNonLu = false
			moved += reposeLeLacher(&raws[i], l)
		}
	}
	return moved
}

// finSansRetour dit que le portage est clos par un lacher : ni capture, ni retour, ni rentree de l objet.
func (r flagCarryRaw) finSansRetour() bool { return r.closed && !r.endsHome() }

// reposeLeLacher pose le lacher au dernier point de la vie libre ; rend 1 quand la position change.
func reposeLeLacher(r *flagCarryRaw, l flagFreeLife) int {
	// La chute se garde meme quand le point de repos ne change pas : elle dit comment l'objet y est arrive.
	r.fall = l.Pts
	x, y := l.Last()
	if x == r.x1 && y == r.y1 {
		return 0
	}
	r.x1, r.y1 = x, y
	return 1
}

// flagFreeAtUnreadDrop rend la vie libre qui DONNE le lacher de `r`, que la piste du porteur ne date pas : nee dans la
// seconde qui entoure la fin du portage, hors socle, et qu'aucun lacher date par sa piste n'a prise (`prises`). Le point
// publie n'est alors que la position de la prise ; la distance a lui ne dit rien, et c'est l'unicite du point de
// naissance qui designe l'objet : toutes les vies nees dans la fenetre le sont au meme point (a `originDropMaxDist`
// pres), sinon aucune n'est rendue. Le film peut ecrire plusieurs vies d'une meme naissance ; la rendue est celle
// repliquee le plus longtemps, dont la derniere position est celle ou l'objet repose.
//
// Deux lachers non dates dont les fenetres se recouvrent (`finsNonLues`, les fins de tous les lachers non dates, celle
// de `r` comprise) ne se departagent pas : aucune vie n'est rendue.
func flagFreeAtUnreadDrop(r flagCarryRaw, finsNonLues []int64, ctx flagCarryCtx, scan FlagCarryScan,
	prises map[types.LifeKey]bool) (flagFreeLife, bool) {
	voisins := 0
	for _, t1 := range finsNonLues {
		if d := t1 - r.t1; d >= -2*flagFreeDropWindowMS && d <= 2*flagFreeDropWindowMS {
			voisins++
		}
	}
	if voisins > 1 {
		return flagFreeLife{}, false
	}
	var retenue flagFreeLife
	trouve := false
	for _, l := range scan.Free {
		gap := ctx.matchMSOfUS(l.T0US) - r.t1
		if gap > flagFreeDropWindowMS || gap < -flagFreeDropWindowMS || prises[l.Key] {
			continue
		}
		x, y := l.First()
		if flagFreeAtSpawn(scan.Spawns, x, y) {
			continue
		}
		if !trouve {
			retenue, trouve = l, true
			continue
		}
		if rx, ry := retenue.First(); sqDist(rx, ry, x, y) > originDropMaxDist*originDropMaxDist {
			return flagFreeLife{}, false
		}
		if l.T1US > retenue.T1US {
			retenue = l
		}
	}
	return retenue, trouve
}

// flagFreeAtDrop rend la vie libre qui EXPLIQUE ce lacher : nee dans la seconde qui l'entoure, a
// moins de `originDropMaxDist` du point de lacher publie, et pas a un socle. La plus proche en
// temps l'emporte.
//
// LA FENETRE EST SYMETRIQUE : on ne suppose pas l'ordre entre l'instant que les compteurs du
// statborg datent et celui ou le film cree l'objet, on mesure leur voisinage.
func flagFreeAtDrop(r flagCarryRaw, ctx flagCarryCtx, scan FlagCarryScan) (flagFreeLife, bool) {
	var best flagFreeLife
	bestGap, found := int64(math.MaxInt64), false
	for _, l := range scan.Free {
		at := ctx.matchMSOfUS(l.T0US)
		gap := at - r.t1
		if gap < 0 {
			gap = -gap
		}
		if gap > flagFreeDropWindowMS || gap >= bestGap {
			continue
		}
		x, y := l.First()
		if flagFreeAtSpawn(scan.Spawns, x, y) {
			continue
		}
		if sqDist(r.x1, r.y1, x, y) > originDropMaxDist*originDropMaxDist {
			continue
		}
		best, bestGap, found = l, gap, true
	}
	return best, found
}
