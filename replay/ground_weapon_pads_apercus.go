package replay

// ground_weapon_pads_apercus.go — L'APERÇU HOLOGRAPHIQUE D'UN SOCLE.
//
// Le script de placement du jeu crée, 30,0 s avant l'arme, un hologramme du même objet au même endroit,
// puis le supprime et crée l'arme. Le film porte les deux créations : même identité, même position. Lire
// l'aperçu comme l'arme montrait le socle plein 30 s trop tôt.
//
// UNE CRÉATION SUIVIE D'UNE AUTRE SUR LE MÊME SOCLE EST UN APERÇU quand la suivante arrive 30,0 à 30,45 s
// après elle (l'avance du script, plus le délai d'animation des distributeurs) et qu'aucune image-clé ne
// prouve sa disparition avant. Un joueur qui passe au socle en attendant l'arme ne prouve rien : un aperçu ne
// se prend pas. Hors de cette fenêtre la création reste une occupation, même sans disparition prouvée : les
// images-clés sont trop espacées pour que leur silence dise qu'une arme n'a pas été prise.
//
// UN RAMASSAGE FAIT AU SOCLE entre les deux créations PROUVE une arme : un aperçu ne se prend pas. C'est le
// râtelier dont le délai de réapparition fait tomber l'écart des créations dans la fenêtre.
//
// La suivante créée à une remise de manche n'est pas un aperçu révélé : la manche recrée l'objet pendant
// que le précédent, réel, est encore là.
//
// C'est une règle déduite (fenêtre chiffrée), comptée par `repli_apercu_de_socle`.

import (
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

const (
	// gwApercuAvanceUS : l'avance écrite par le script entre l'aperçu et l'arme.
	gwApercuAvanceUS = 30_000_000
	// gwApercuSupplementMaxUS : le délai en plus mesuré côté arme (animation d'ouverture des distributeurs).
	gwApercuSupplementMaxUS = 450_000
	// gwRemiseDeMancheMargeUS : l'écart admis entre la recréation d'un socle et le changement de manche.
	gwRemiseDeMancheMargeUS = 1_000_000
)

// PadPreview est l'intervalle pendant lequel le socle montrait l'aperçu de l'arme à venir, en frames.
type PadPreview struct {
	T0 int `json:"t0"`
	T1 int `json:"t1"`
}

// gwApercu est une création écartée comme aperçu : son index dans les objets et l'instant de l'arme.
type gwApercu struct {
	idx        int
	suivanteUS uint64
}

// gwPreuves porte ce qui, hors du recensement, contredit la lecture d'un aperçu.
type gwPreuves struct {
	// resetsUS : les remises de manche, sur l'axe des créations.
	resetsUS []uint64
	// priseAuSocle dit si un ramassage natif de cette arme a été fait au socle dans [deUS, aUS[ ; nil admis.
	priseAuSocle func(arme string, socle [3]float32, deUS, aUS uint64) bool
}

// gwPrisesAuSocle rend la preuve par les ramassages natifs publiés, chaque ramasseur placé par `localiser`.
// Une arme se compare par sa famille hexadécimale, un bonus par son nom canonique, comme à la datation.
func gwPrisesAuSocle(
	pickups []Pickup, localiser localiserRamasseur,
) func(string, [3]float32, uint64, uint64) bool {
	return func(arme string, socle [3]float32, deUS, aUS uint64) bool {
		cle, hexa := PadWeaponFamilyKey(arme)
		return slices.ContainsFunc(pickups, func(p Pickup) bool {
			if p.tUS < deUS || p.tUS >= aUS {
				return false
			}
			w, ok := PadWeaponFamilyKey(p.W)
			if meme := (hexa && p.Kind == PickupWeapon && ok && w == cle) || (!hexa && p.Family == arme); !meme {
				return false
			}
			pos, ok := localiser(p)
			return ok && dist3(pos, socle) < originDropMaxDist
		})
	}
}

// gwSeparerLesApercus partage les créations d'un socle (voir l'en-tête) : les armes, dans l'ordre de
// `members`, et les aperçus, dans l'ordre du temps.
func gwSeparerLesApercus(objs []gwPickupObject, members []int, preuves gwPreuves) ([]int, []gwApercu) {
	ms := gwMembersByTime(objs, members)
	arme := gwPadWeaponID(objs, members)
	ecarte := map[int]bool{}
	var apercus []gwApercu
	for i := 0; i+1 < len(ms); i++ {
		o, suivanteUS := objs[ms[i]], objs[ms[i+1]].Appar.TUS
		if gwEstUnApercu(o, suivanteUS) && !gwPresDUneRemise(suivanteUS, preuves.resetsUS) &&
			(preuves.priseAuSocle == nil || !preuves.priseAuSocle(arme, o.Pos, o.Appar.TUS, suivanteUS)) {
			ecarte[ms[i]] = true
			apercus = append(apercus, gwApercu{idx: ms[i], suivanteUS: suivanteUS})
		}
	}
	var armes []int
	for _, i := range members {
		if !ecarte[i] {
			armes = append(armes, i)
		}
	}
	return armes, apercus
}

// gwEstUnApercu juge une création suivie d'une autre à `suivanteUS` sur le même socle.
func gwEstUnApercu(o gwPickupObject, suivanteUS uint64) bool {
	ecart := suivanteUS - o.Appar.TUS
	if ecart < gwApercuAvanceUS || ecart > gwApercuAvanceUS+gwApercuSupplementMaxUS {
		return false
	}
	// Délogée de son socle par un mouvement, ou absente d'une image-clé avant la suivante : c'était un objet.
	if o.RestUntilUS > 0 && o.RestUntilUS < suivanteUS {
		return false
	}
	return o.Status == gwPickupStatusNever || o.Bounds.HighUS >= suivanteUS
}

// gwPresDUneRemise dit si `tUS` tombe à moins de [gwRemiseDeMancheMargeUS] d'une remise de manche.
func gwPresDUneRemise(tUS uint64, resetsUS []uint64) bool {
	return slices.ContainsFunc(resetsUS, func(r uint64) bool {
		return tUS+gwRemiseDeMancheMargeUS >= r && tUS <= r+gwRemiseDeMancheMargeUS
	})
}

// gwRemisesDeManche place les frontières de manche (horloge des enregistrements) sur l'axe des créations.
// Sans origine résolue, aucune : la règle des aperçus joue alors comme sur un film d'une seule manche.
func gwRemisesDeManche(records []types.StatRecord, originMs *int64, originUS uint64) []uint64 {
	if originMs == nil || len(records) == 0 {
		return nil
	}
	var out []uint64
	for _, ms := range objectives.ResolveRoundBounds(records).Starts() {
		if us := int64(originUS) + (int64(ms)-*originMs)*1000; us >= 0 {
			out = append(out, uint64(us))
		}
	}
	return out
}
