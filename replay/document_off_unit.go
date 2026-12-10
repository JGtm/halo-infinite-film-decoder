package replay

// document_off_unit.go — LES DEGATS SUR UNE CIBLE QUI N'EST NI UN JOUEUR NI UN BOT : `offUnitDamage[]`.
//
// Un message `damage_aftermath` nomme l'unité blessée. Quand cette unité n'a pas de piste (ni celle d'un joueur, ni celle d'un
// bot) à cet instant, `damage[]` ne la publie pas (c'est un dégât fait à autre chose qu'un joueur). Ces messages comptent pourtant
// pour qui mesure les tirs qui touchent : l'API compte une partie des tirs sur un objet ou sur un véhicule, selon l'arme et la
// cible (mesure du 2026-12-06, parc de l'hôte). Cette couche les publie, un par message, SANS dédoublonner : la règle de compte
// est à poser par le lecteur, sur le type de la cible.
//
// LE TYPE DE LA CIBLE. `vehicle` : une vie de véhicule PUBLIÉE (`vehicles[]`) tient l'unité à cet instant, par la même clé que les
// collages de projectile (le slot de l'unité vaut son index plus 512, la génération est celle du message, l'instant est entre `t0`
// et `t1max` de la vie) ; `vehicle` porte alors la vie (`slot`, `gen` de `vehicles[]`) et `part` quand c'est une pièce montée.
// `object` : tout le reste (une arme au sol, un mur de protection, un décor, un véhicule que rien ne publie). LA NATURE D'UN OBJET
// SE LIT A SA CREATION ([poserLaNature], document_off_unit_nature.go) : famille, tag et, pour une arme au sol connue, nom ; `slot` et `gen`
// groupent aussi les messages d'un même objet.
//
// CE QUI N'Y EST PAS : un message sans unité blessée ; un message sur un joueur ou un bot (`damage[]`, `hits[]`). Un message
// dont l'instant tombe hors de l'axe est compté (`coverage.hits.offUnitOutOfAxis`) sans ligne.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/damageeffects"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les types de cible d'un message hors piste.
const (
	// TargetVehicle : une vie de véhicule publiée tient l'unité blessée.
	TargetVehicle = "vehicle"
	// TargetObject : tout autre unité sans piste de joueur ni de bot.
	TargetObject = "object"
)

// OffUnitDamage est UN message de dégât sur une cible qui n'est ni un joueur ni un bot.
type OffUnitDamage struct {
	// T est l'index de frame, sur le même axe que Point.T.
	T int `json:"t"`
	// Attacker est l'auteur en décimal (absent : le décor, un bot ou un auteur que le roster ne résout pas), By le slot de l'unité
	// responsable, vie finie comprise (comme `damage[].by`).
	Attacker string `json:"attacker,omitempty"`
	By       uint32 `json:"by,omitempty"`
	// Effect est l'identifiant de l'effet de dégât ; Weapon l'arme de la touche, posée seulement sur un effet d'arme, par la même règle
	// que `hits[].w` (document_hits_arme.go).
	Effect string `json:"effect"`
	Weapon string `json:"w,omitempty"`
	// Target est `vehicle` ou `object` (cf. l'en-tête). Slot et Gen sont ceux de l'unité blessée : le slot vaut l'index d'unité plus 512.
	Target string `json:"target"`
	Slot   uint32 `json:"slot"`
	Gen    uint32 `json:"gen"`
	// Vehicle est la vie de `vehicles[]` qui tient l'unité (cible `vehicle`), Part sa pièce montée quand c'en est une.
	Vehicle *VehicleLifeRef `json:"vehicle,omitempty"`
	Part    string          `json:"part,omitempty"`
	// ObjectKind, ObjectTag et ObjectName sont la nature de l objet (cible `object`) lue a sa creation dans le film (document_off_unit_nature.go) : la famille
	// de l archetype, le mot de type en huit chiffres hexadecimaux, le nom de l arme quand le tag est celui d une arme connue. Absents quand le film ne
	// cree pas l objet dans les trames (present des la premiere image-cle) ; ObjectTag et ObjectName le sont aussi quand la creation ne les porte pas.
	ObjectKind string `json:"objectKind,omitempty"`
	ObjectTag  string `json:"objectTag,omitempty"`
	ObjectName string `json:"objectName,omitempty"`
}

// vehiculeDeLUnite rend la vie de véhicule publiée qui tient l'unité `unite` de génération `gen` à la frame `t`, et si elle existe.
func (r resolveurDeTouches) vehiculeDeLUnite(unite uint16, gen uint8, t int) (VehicleTrack, bool) {
	k := types.LifeKey{Slot: uint32(unite) + decalageDesSlotsDUnite, Gen: uint32(gen)}
	for _, v := range r.vehicles {
		if v.designeLaVie(k) && t >= v.T0 && t <= v.T1Max {
			return v, true
		}
	}
	return VehicleTrack{}, false
}

// poserLesDegatsHorsPiste pose les lignes `offUnitDamage` des messages `msgs` dont l'unité blessée n'a pas de piste, et complète les
// compteurs de la couverture.
func poserLesDegatsHorsPiste(msgs []messageEtPoints, r resolveurDeTouches, armes armesDesTirs, cov *HitCoverage) []OffUnitDamage {
	var out []OffUnitDamage
	for _, m := range msgs {
		d := m.d
		if !d.AVictime {
			continue
		}
		t := r.frameBornee(d.TS)
		if _, piste := r.victime(d.Victime, t); piste {
			continue
		}
		l := OffUnitDamage{T: t, Effect: formaterLEffet(d.Tag), Target: TargetObject, Slot: uint32(d.Victime) + decalageDesSlotsDUnite, Gen: uint32(d.GenVictime)}
		if v, ok := r.vehiculeDeLUnite(d.Victime, d.GenVictime, t); ok {
			l.Target, l.Vehicle, l.Part = TargetVehicle, &VehicleLifeRef{Slot: v.Slot, Gen: v.Gen}, v.Part
			cov.OffUnitVehicle++
		} else {
			cov.OffUnitObject++
			poserLaNature(&l, d, r.objets, cov)
		}
		ligne, issue, ok := ligneHorsPiste(l, m, r, armes)
		if !ok {
			cov.OffUnitOutOfAxis++
			continue
		}
		switch issue {
		case responsableFini:
			cov.OffUnitByEnded++
		case responsableSansVie:
			cov.OffUnitByNoLife++
		}
		cov.OffUnitPublished++
		out = append(out, ligne)
	}
	slices.SortStableFunc(out, func(a, b OffUnitDamage) int {
		return cmp.Or(cmp.Compare(a.T, b.T), cmp.Compare(a.Attacker, b.Attacker), cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.Effect, b.Effect))
	})
	return out
}

// ligneHorsPiste complète la ligne `l` du message `m` : sa frame sur l'axe (faux hors de l'axe), son auteur, son responsable et, sur un
// effet d'arme, l'arme de la touche.
func ligneHorsPiste(l OffUnitDamage, m messageEtPoints, r resolveurDeTouches, armes armesDesTirs) (OffUnitDamage, issueDuResponsable, bool) {
	d := m.d
	t, refus := frameDeLAction(d.TS, r.axe)
	if refus != refusAucun {
		return l, responsableAucun, false
	}
	l.T = t
	l.Attacker = auteurDuDegat(d, r, t)
	var issue issueDuResponsable
	l.By, issue = r.responsableDuDegat(d, t)
	if d.Joueur >= 0 && damageeffects.EstUneTouche(d.Tag) {
		dernier, aTir := armes.dernierTir(l.Attacker, int(d.Joueur), d.TS)
		if id, src := armeDeLaTouche(d.Tag, dernier, aTir); src != armeAucune {
			l.Weapon = formatWeaponID(id)
		}
	}
	return l, issue, true
}
