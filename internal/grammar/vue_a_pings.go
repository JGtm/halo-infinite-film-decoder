package grammar

// vue_a_pings.go — LE MESSAGE `PlayerCalloutRequest` (genre 120) DE LA VUE A, LU AVEC SES VALEURS, et les
// deux propriétés du marqueur de ping des événements de jeu (genre 82). Le message était lu par
// [chargeAppelDeJoueur] (vue_a_charges.go) seulement pour rester aligné, puis jeté en entier. C'est le
// ping-wheel callout, `FUN_142f163e0`.
//
// CE QUI N'EST PAS DÉCIDÉ ET QUE PERSONNE N'A ÉTABLI : lequel des trois références de message est le
// pingeur, lequel (s'il y en a un) est la cible marquée, ce qu'encode le R(5), et ce que nomment les deux
// listes comptées. Tout est publié TEL QUE LU, dans l'ordre du message, et le document de rejeu
// (replay/document_pings.go) ne relabelise rien non plus.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// canalDePings est un canal de tête qui lit les pings : il inscrit la lecture de la vue A, qui range alors
// le genre 120 et les événements de jeu de ping ([grammaireDeLaVueA.pings]).
type canalDePings interface {
	CanalDesTetes
	// LitLesPings dit que le canal lit les pings.
	LitLesPings() bool
}

// veutLesPings dit si l'un des canaux de tête lit les pings.
func veutLesPings(tetes []CanalDesTetes) bool {
	for _, c := range tetes {
		if r, ok := c.(canalDePings); ok && r.LitLesPings() {
			return true
		}
	}
	return false
}

// dequantCalloutPosition déquantifie la position que [chargeAppelDeJoueur] vient de lire (`pos`) et la range
// sur `br.calloutLu`. Mêmes bornes que [dequantDetonationPosition], pour la même raison : la table DÉFAUT du
// build quand la porte est posée (`pos.idx < 0`), la table du profil pour l'index sinon. Une lecture en
// PLEINE PRÉCISION (`pos.brute`) ne porte aucun quantum : rien n'est rangé, [lecture.CalloutPositionLue]
// reste à 0.
func dequantCalloutPosition(br *Lecteur, pos positionQuantifiee) {
	x, y, z, ok := dequantPositionDeMessageSur(pos, br.tablesDuProfil())
	if !ok {
		return
	}
	br.calloutLu.X, br.calloutLu.Y, br.calloutLu.Z = x, y, z
	br.calloutLu.Drapeaux |= lecture.CalloutPositionLue
}

// dequantPositionDeMessageSur déquantifie `pos` avec les lignes des tables sous lesquelles elle a été lue ;
// faux pour une lecture en pleine précision ou un index sans ligne (aucun quantum à placer).
func dequantPositionDeMessageSur(pos positionQuantifiee, tables tablesDePosition) (x, y, z float32, ok bool) {
	if pos.brute || pos.sansLigne {
		return 0, 0, 0, false
	}
	rng := profile.QuantRangeParDefautDuBuild()
	if pos.idx >= 0 {
		l, trouvee := tables.ligneDeLIndex(pos.idx)
		if !trouvee {
			return 0, 0, 0, false
		}
		rng = vec3RangeDeBornes(l.bornes)
	}
	lay := profile.I0Layout{AxisW: pos.w}
	return DequantBipedAxis(uint32(pos.q[0]), 0, lay, rng), DequantBipedAxis(uint32(pos.q[1]), 1, lay, rng),
		DequantBipedAxis(uint32(pos.q[2]), 2, lay, rng), true
}

// messageAppelDeJoueur assemble le message `PlayerCalloutRequest` que la lecture de la vue A vient de lire :
// sa position et son R(5) (rangés sur le lecteur par [chargeAppelDeJoueur]), et ses trois références de
// message (domaines 8, 8, 7, dans l'ordre lu par [lireUnMessage] avant la charge).
func messageAppelDeJoueur(br *Lecteur, debut int) lecture.MessagePlayerCallout {
	m := br.calloutLu
	m.Debut = uint32(debut) //nolint:gosec // position dans un payload
	for i, d := range [3]uint8{lecture.CalloutRef0, lecture.CalloutRef1, lecture.CalloutRef2} {
		if r := br.refsDuMessage[i]; r.presente {
			m.Ref[i], m.RefGen[i] = uint16(r.index), uint8(r.gen) //nolint:gosec // index 13 bits ; génération 2 bits
			m.Drapeaux |= d
		}
	}
	return m
}

// lireProprieteDePing lit la valeur d'une propriété de marqueur de ping (nom `nom`, étiquette `etiquette`) et
// la range sur `br.proprietesLues`, avec EXACTEMENT les bits que [lireValeurDePropriete] consomme. Une
// position se déquantifie sous les tables de la région jouée, comme les détonations : sous celles du profil,
// des pings tombaient 20 unités au-dessus du sol.
func lireProprieteDePing(br *Lecteur, nom uint32, etiquette uint64) bool {
	p := lecture.ProprieteDEvenement{Nom: nom, Tag: uint8(etiquette)} //nolint:gosec // R(3)
	switch etiquette {
	case 1, 2, 3, 6:
		p.Valeur = uint32(br.ReadBits(32)) //nolint:gosec // R(32)
	case 0, 4, 5:
		if !lireValeurDePropriete(br, etiquette) {
			return false
		}
	default: // la lecture de position de lireValeurDePropriete, qui range la position lue
		if !lireValeurDePropriete(br, etiquette) {
			return false
		}
		p.X, p.Y, p.Z, p.Position = dequantPositionDeMessageSur(br.positionDeProprieteLue, br.vueA.positions)
	}
	br.proprietesLues = append(br.proprietesLues, p)
	return true
}
