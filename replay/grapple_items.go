package replay

// grapple_items.go — LE GRAPPIN QUI TIRE UN OBJET jusqu'à la main du porteur.
//
// CE QUE LE FILM PORTE (un film du parc : un joueur accroche le fusil à choc posé sur son socle). Le
// préfixe du corps i59 tag==3 nomme un OBJET au lieu d'un point : la référence de catégorie 1 est
// présente, donc le jeu ne lit aucune position (`FUN_142f04664`, c != 0). Les quatre lectures de ce
// tir, horloge du film, nomment toutes l'objet de slot 1405 génération 1 (valeur de référence 893 plus
// base 0x200), l'arme que le film crée sur ce socle avec la famille 0x1a22fee6 en (16,13 ; -13,70 ; 4,49) :
//
//	étiquette 1  3073,004 s   (non publiée : le verrou du crochet avant le tir)
//	étiquette 2  3073,104 s   le TIR
//	étiquette 6  3073,254 s   l'ACCROCHE (0,150 s après le tir, l'écart d'une traction vers un point)
//	étiquette 6  3073,271 s   la même accroche, répétée
//
// et plus rien jusqu'au ramassage natif de 0x1a22fee6 par le même bipède, 1,0 s après l'accroche. La
// passe des surfaces (grapple_lines.go) les écartait toutes (pas de position) : ni corde ni vol.
//
// LA TRACTION : du tir (ou de l'accroche) au ramassage, par le porteur, de la famille de cet objet, qui
// doit tomber à moins de grapplePullCapUS de l'accroche. L'ancre est l'endroit où l'objet a été créé (le
// socle, pour une arme de socle) : le crochet y vole, l'objet vole de là à la main. Une accroche dont
// l'objet n'est pas un objet arme du film, ou que le porteur ne ramasse jamais dans la borne, est
// comptée et pas dessinée.

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// buildItemGrappleLines construit les tractions d'objet et ajoute leurs comptes à `cov`. `objs` sont les
// objets arme du film (attachWeaponPads), `pickups` les ramassages natifs publiés.
func buildItemGrappleLines(reads []types.GrappleRead, objs []gwPickupObject, pickups []Pickup,
	origin, step uint64, tracks []Track, cov *GrappleCoverage) []GrappleLine {
	if step == 0 || cov == nil {
		return nil
	}
	var list []types.GrappleRead
	for _, r := range reads {
		if r.HasTarget {
			list = append(list, r)
		}
	}
	if len(list) == 0 {
		return nil
	}
	slices.SortStableFunc(list, func(a, b types.GrappleRead) int {
		return cmp.Or(cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.TimestampUS, b.TimestampUS))
	})
	byTrack := make(map[uint32][]*Track, len(tracks))
	for i := range tracks {
		byTrack[tracks[i].Slot] = append(byTrack[tracks[i].Slot], &tracks[i])
	}
	var out []GrappleLine
	for i, r := range list {
		if !r.Heavy {
			cov.ItemFires++
			continue
		}
		if repeatedAttach(list, i) {
			continue
		}
		cov.ItemAttaches++
		startUS := r.TimestampUS
		if f := itemFireOf(list, i); f >= 0 {
			startUS = list[f].TimestampUS
		}
		obj := itemObjectAt(objs, r)
		if obj == nil {
			cov.ItemUnresolved++
			continue
		}
		w := fmt.Sprintf("%08x", obj.FamilyID)
		pk := itemPickupOf(pickups, r, w)
		if pk == nil {
			cov.ItemNoPickup++
			continue
		}
		tAttach := frameOf(r.TimestampUS, origin, step)
		track := lifeCovering(byTrack[r.Slot], tAttach)
		if track == nil {
			cov.ItemNoPickup++ // aucune vie publiée ne tient le crochet : nulle part où dessiner la traction
			continue
		}
		t0 := max(frameOf(startUS, origin, step), track.StartFrame)
		t1 := min(pk.T, track.EndFrame)
		if t1 <= t0 {
			cov.ItemNoPickup++
			continue
		}
		out = append(out, GrappleLine{
			Slot: r.Slot, T0: t0, T1: t1,
			AX: round2(obj.Appar.X), AY: round2(obj.Appar.Y), AZ: round2(obj.Appar.Z),
			Item: &GrappleItem{Obj: r.TargetSlot, W: w, TA: max(tAttach, t0)},
		})
	}
	cov.ItemPulls = len(out)
	return out
}

// repeatedAttach dit que l'accroche en `i` répète une accroche plus tôt du même porteur sur le même objet
// à moins de grapplePairGapUS (le film envoie l'accroche deux fois, à 0,017 s d'écart).
func repeatedAttach(list []types.GrappleRead, i int) bool {
	r := list[i]
	for j := i - 1; j >= 0; j-- {
		p := list[j]
		if p.Slot != r.Slot || r.TimestampUS-p.TimestampUS > grapplePairGapUS {
			return false
		}
		if p.Heavy && sameItemTarget(p, r) {
			return true
		}
	}
	return false
}

// itemFireOf rend l'index du tir qui ouvre l'accroche en `i` : le dernier tir du même porteur sur le même
// objet à moins de grapplePairGapUS avant elle, ou -1.
func itemFireOf(list []types.GrappleRead, i int) int {
	r := list[i]
	for j := i - 1; j >= 0; j-- {
		p := list[j]
		if p.Slot != r.Slot || r.TimestampUS-p.TimestampUS > grapplePairGapUS {
			return -1
		}
		if !p.Heavy && sameItemTarget(p, r) {
			return j
		}
	}
	return -1
}

func sameItemTarget(a, b types.GrappleRead) bool {
	return a.TargetSlot == b.TargetSlot && a.TargetGen == b.TargetGen
}

// itemObjectAt rend l'objet arme que l'accroche nomme : même slot et même génération, le dernier créé
// avant l'accroche (un slot se réutilise, et sa génération de 2 bits boucle).
func itemObjectAt(objs []gwPickupObject, r types.GrappleRead) *gwPickupObject {
	var best *gwPickupObject
	for k := range objs {
		o := &objs[k]
		if o.Key.Slot != r.TargetSlot || o.Key.Gen != r.TargetGen || o.Appar.TUS > r.TimestampUS {
			continue
		}
		if best == nil || o.Appar.TUS > best.Appar.TUS {
			best = o
		}
	}
	return best
}

// itemPickupOf rend le premier ramassage de la famille `w` par le porteur, à l'accroche ou après, à moins de
// grapplePullCapUS d'elle.
func itemPickupOf(pickups []Pickup, r types.GrappleRead, w string) *Pickup {
	var best *Pickup
	for k := range pickups {
		p := &pickups[k]
		if p.Slot != r.Slot || p.W != w || p.tUS < r.TimestampUS || p.tUS > r.TimestampUS+grapplePullCapUS {
			continue
		}
		if best == nil || p.tUS < best.tUS {
			best = p
		}
	}
	return best
}
