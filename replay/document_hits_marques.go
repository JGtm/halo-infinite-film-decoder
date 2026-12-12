package replay

import "github.com/JGtm/halo-infinite-film-decoder/damageeffects"

// document_hits_marques.go — LA TOUCHE ET CE QUE SES MESSAGES LUI MARQUENT : LA CATEGORIE, LA ZONE DU CORPS ET L'OS.

// Hit est UNE touche estimée : quand, qui tire, qui est touché, par quel effet et avec quelle arme.
type Hit struct {
	// T est l'index de frame, sur le même axe que Point.T.
	T int `json:"t"`
	// Shooter et Victim sont les joueurs, en décimal — même forme que Track.XUID.
	Shooter string `json:"shooter"`
	Victim  string `json:"victim"`
	// VictimSlot est le slot de la piste de la victime quand c'est un bot (Victim est alors vide) : une touche sur un bot est publiee.
	VictimSlot uint32 `json:"victimSlot,omitempty"`
	// Effect est l'identifiant de l'effet de dégât (le tag `jpt!`), en hexadécimal sur huit chiffres.
	Effect string `json:"effect"`
	// Weapon est l identifiant global de l arme de la touche, même forme que Shot.Weapon (clé de metadata.weapon_labels.weapon_id) :
	// celle que le nom de l effet désigne, à défaut celle de son propriétaire, à défaut celle du dernier tir de l auteur dans les deux
	// secondes qui précèdent (document_hits_arme.go). Absent quand aucune des trois n existe. `coverage.hits` compte les touches par source.
	Weapon string `json:"w,omitempty"`
	// Category est le modificateur de rapport de dégât du message de la touche sous son nom moteur, comme [Damage.Category] ; absent
	// quand il vaut `None`, est hors de l'enum ou n'a pas été lu.
	Category string `json:"category,omitempty"`
	// Zone est la zone du corps que la touche atteint (`head`, `chest`, `pelvis`, `leftArm`, `rightArm`, `leftLeg`, `rightLeg`), lue sur le
	// premier message non nul de son groupe comme Category ; Bone est le nom de l'os du même message. Absents quand le film écrit la zone 0
	// ou une autre valeur, et pour Bone quand le message n'a pas d'os ou que son index n'est pas dans la table (bonename).
	Zone string `json:"zone,omitempty"`
	Bone string `json:"bone,omitempty"`
}

// marqueDeTouche est ce que le groupe de messages d'une touche lui marque : la categorie, la zone du corps et l'os.
type marqueDeTouche struct{ categorie, zone, os string }

// marquesDesTouches rend les marques de chaque touche : plusieurs messages de degat du meme auteur sur la meme victime au meme
// instant forment UNE touche ([cleDeTouche]). Sa categorie est la PREMIERE non nulle du groupe, dans l'ordre du film ; sa zone est
// celle du premier message du groupe dont la zone est nommee, et son os celui de CE message. Elles ne dependent donc pas de l'ordre
// des messages quand l'un d'eux n'en porte pas ; chaque ligne `damage[]` garde les siennes. Un groupe sans marque n'a pas d'entree.
func marquesDesTouches(msgs []messageEtPoints) map[cleDeTouche]marqueDeTouche {
	out := map[cleDeTouche]marqueDeTouche{}
	for _, m := range msgs {
		d := m.d
		if d.Joueur < 0 || !d.ATag || !d.AVictime || !damageeffects.EstUneTouche(d.Tag) {
			continue
		}
		cle := cleDeTouche{int(d.Joueur), d.Victime, d.TS}
		marque := out[cle]
		if marque.categorie == "" {
			marque.categorie = nomDeLaCategorieDuDegat(d)
		}
		if marque.zone == "" {
			marque.zone = nomDeLaZoneDuDegat(d)
			if marque.zone != "" {
				marque.os = nomDeLOsDuDegat(d)
			}
		}
		if marque != (marqueDeTouche{}) {
			out[cle] = marque
		}
	}
	return out
}
