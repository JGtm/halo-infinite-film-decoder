package replay

// projectiles_crees.go : TOUS LES PROJECTILES CREES, PUBLIES (`projectileCreations[]`).
//
// Chaque projectile physique que le jeu cree est ecrit par le film comme une entite, avec son type et son createur ([types.ProjectileCreation]).
// L API de Halo compte un tir par projectile cree pour les armes a plusieurs projectiles (Marteau : un par projectile secondaire ; Cremateur :
// primaire et secondaires ; Dechiqueteur : trois par tir ecrit) : ce calque rend ces creations, toutes, collees ou non, vol publie ou non.
//
// CE QUE LE FILM DONNE, ET QUI SE PUBLIE : la frame de la creation, le TYPE (le mot de 32 bits du tag `proj`, huit chiffres hexadecimaux), le
// CREATEUR resolu en piste comme l auteur d un degat (`by` : slot de la piste a la frame de la creation ; `attacker` : son xuid, absent pour un bot)
// et la frame de la FIN de la vie (suppression du slot, ou creation suivante sous ce slot), quand le flux la montre dans le match.
//
// CE QUE LA CADENCE AJOUTE, ET QUI SE DIT : un secondaire du Cremateur dont la creation ne nomme personne se rattache a la chaine de l unite dont le
// primaire vole encore ([attribuerLesCreateurs]). Le createur rattache porte `via: "cadence"` : il n est jamais confondu avec un createur lu.
//
// CE QUI NE SE PUBLIE PAS : le tir ni l arme. Le film ne les ecrit pas ; l arme se deduit du type par l hote. Les projectiles des armes a balle et
// du Calcineur ne sont pas ecrits par le film : une absence de creation n est pas « zero tir ».

import (
	"fmt"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// viaCadence est le mot publie (`via`) d un createur rattache par la cadence des secondaires du Cremateur.
const viaCadence = "cadence"

// ProjectileCreation est la creation d un projectile : quand, de quel type, par qui, et jusqu a quand il vit.
type ProjectileCreation struct {
	// T est la frame de la creation, sur le meme axe que Point.T.
	T int `json:"t"`
	// Tag est le type du projectile : le mot de 32 bits de sa creation (le tag `proj`), huit chiffres hexadecimaux. Absent quand le type n'est pas lu.
	Tag string `json:"tag,omitempty"`
	// By est le slot de la piste du createur a la frame T, Attacker son xuid (absent pour un bot), comme `damage[].by` et `damage[].attacker`.
	// Absents quand la creation ne nomme pas de createur (et que la cadence n'en rattache aucun), ou que son unite ne tient aucune piste a la frame T.
	By       uint32 `json:"by,omitempty"`
	Attacker string `json:"attacker,omitempty"`
	// Via dit comment le createur est connu quand ce n'est pas une lecture du film : `cadence` (cf. [viaCadence]). Absent : lu dans la creation.
	Via string `json:"via,omitempty"`
	// End est la frame de la fin de la vie du projectile (suppression de son slot, ou creation suivante sous ce slot). Absent : le flux ne la montre pas, ou apres la derniere frame du match.
	End *int `json:"end,omitempty"`
}

// ProjectileCreationInput est ce que l assemblage recoit des creations : les lectures du film et ce que leur canal a vu.
type ProjectileCreationInput struct {
	Reads []types.ProjectileCreation
	Stats types.ProjectileCreationStats
}

// ProjectileCreationCoverage dit ce que le calque a lu, publie et ecarte. `authored + byCadence + noCreator == read` : chaque creation lue compte
// dans UNE classe de createur ; `outOfMatch + published == read`.
type ProjectileCreationCoverage struct {
	// Read : les creations lues jusqu au bout. Desynced : les records de creation desalignes, ecartes. UnreadFrames : les trames dont la liste de
	// records est annoncee et reste illisible. WideLocations : les listes recuperees a largeur libre.
	Read          int `json:"read"`
	Desynced      int `json:"desynced"`
	UnreadFrames  int `json:"unreadFrames"`
	WideLocations int `json:"wideLocations"`
	// OutOfMatch : les creations avant l origine de l axe ou apres sa derniere frame, non publiees. Published : celles de `projectileCreations[]`.
	OutOfMatch int `json:"outOfMatch"`
	Published  int `json:"published"`
	// Authored : les creations dont le film nomme le createur. ByCadence : celles dont le createur est rattache par la cadence (`via`). NoCreator :
	// les autres, sans createur ; Ambiguous : parmi elles, celles que plusieurs chaines pouvaient recevoir.
	Authored  int `json:"authored"`
	ByCadence int `json:"byCadence"`
	NoCreator int `json:"noCreator"`
	Ambiguous int `json:"ambiguous"`
	// Parmi les creations publiees : AuthorNoTrack, celles dont le createur (lu ou rattache) ne tient aucune piste a la frame T ; Tagged, celles dont
	// le type est lu ; Ended, celles dont la fin de vie est lue.
	AuthorNoTrack int `json:"authorNoTrack"`
	Tagged        int `json:"tagged"`
	Ended         int `json:"ended"`
}

// tagHex rend le mot de tag publie : huit chiffres hexadecimaux.
func tagHex(tag uint32) string { return fmt.Sprintf("%08x", tag) }

// poserLesProjectilesCrees publie les creations de projectile du film et pose la couverture du calque. Sans lecture (marche des trames non jouee),
// rien ne se publie et la couverture reste absente.
func (a *assemblage) poserLesProjectilesCrees() {
	in := a.opt.ProjectileCreations
	if !in.Stats.Scanned {
		return
	}
	cov := ProjectileCreationCoverage{Read: in.Stats.Read, Desynced: in.Stats.Desynced, UnreadFrames: in.Stats.UnreadFrames,
		WideLocations: in.Stats.WideLocations}
	axe := axeDeFrames{a.origin, a.step, a.doc.FrameCount}
	for i, createur := range attribuerLesCreateurs(in.Reads) {
		c := in.Reads[i]
		cov.compterLeCreateur(createur)
		t, refus := frameDeLAction(c.TimestampUS, axe)
		if refus != refusAucun {
			cov.OutOfMatch++
			continue
		}
		a.doc.ProjectileCreations = append(a.doc.ProjectileCreations, a.creationPubliee(c, createur, t, axe, &cov))
	}
	cov.Published = len(a.doc.ProjectileCreations)
	if a.projCov == nil {
		a.projCov = &ProjectileCoverage{} // aucune trajectoire lue : le bloc existe pour porter la couverture des creations
	}
	a.projCov.Creations = &cov
	// Le bloc a pu etre cree ci-dessus, apres la recopie de `composerLaCouverture` : il se pose sur le document ici, ce qui est sans effet
	// quand la recopie a deja porte le meme pointeur.
	if a.doc.Coverage != nil {
		a.doc.Coverage.Projectiles = a.projCov
	}
}

// compterLeCreateur ajoute la creation de createur `c` a la classe de createur qui la porte.
func (cov *ProjectileCreationCoverage) compterLeCreateur(c createurDeCreation) {
	switch c.origine {
	case createurLu:
		cov.Authored++
	case createurParCadence:
		cov.ByCadence++
	case createurAmbigu:
		cov.NoCreator++
		cov.Ambiguous++
	default:
		cov.NoCreator++
	}
}

// creationPubliee rend la ligne publiee de la creation `c` de frame `t`, et compte ses types, ses createurs sans piste et ses fins dans `cov`.
func (a *assemblage) creationPubliee(c types.ProjectileCreation, createur createurDeCreation, t int, axe axeDeFrames,
	cov *ProjectileCreationCoverage) ProjectileCreation {
	p := ProjectileCreation{T: t}
	if c.HasTag {
		p.Tag = tagHex(c.Tag)
		cov.Tagged++
	}
	if createur.origine == createurLu || createur.origine == createurParCadence {
		if xuid, piste := unitePortee(createur.unite.Slot, t, a.doc.Tracks); piste {
			p.By, p.Attacker = createur.unite.Slot, xuid
		} else {
			cov.AuthorNoTrack++
		}
		if createur.origine == createurParCadence {
			p.Via = viaCadence
		}
	}
	if c.HasEnd {
		if fin, refus := frameDeLAction(c.EndUS, axe); refus == refusAucun {
			p.End = &fin
			cov.Ended++
		}
	}
	return p
}
