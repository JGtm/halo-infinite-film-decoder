package grammar

// equipement_porte_identite.go — L IDENTITE D UN OBJET PORTE, LUE SUR L OBJET (canal de l equipement porte).
//
// Le record de creation d un objet ti=37 porte, dans le bloc `object-multiplayer-properties` de son etat par
// defaut, un mot de 32 bits inconditionnel : le GlobalID du tag `eqip` de l objet ([MPPWord32]). C est l identite
// de l objet, ecrite par le jeu a sa creation, quelle que soit la facon dont le joueur l a obtenu (ramasse au
// sol, equipement de reapparition, equipement de depart de match). Aucune jointure avec une annonce du porteur
// n est necessaire, et aucune n est devinee.
//
// LE MOT SE RELIT, il ne se capture pas a la marche : la marche des trames lit l etat par defaut d un record
// NEW sans observateur, et poser un crochet sur son observation commune ferait dependre l identite de ceux qui
// la partagent. Le canal reprend donc le record a son en-tete (`HeaderBit` + [woNewHeaderBits], le meme
// positionnement que la lecture de la position i0 d une creation) avec un lecteur a lui, charge du profil du
// film, et deroule le MEME deserialiseur ([consumeDefaultStateTI37]) : aucun second lecteur de l etat.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
)

// lecteurDIdentite relit l identite d une creation ti=37 : l observation qui retient le mot, et le contexte de
// lecture du film. Un seul par canal ; chaque lecture le remet a zero.
type lecteurDIdentite struct {
	ctx     ContexteDeLecture
	mot     uint64
	present bool
}

// nouveauLecteurDIdentite prepare la relecture des identites pour le film `fc`.
func nouveauLecteurDIdentite(fc *FilmContext) *lecteurDIdentite {
	l := &lecteurDIdentite{}
	obs := NouvelleObservation()
	obs.MppHook = func(f MPPField, v uint64, present bool) {
		if f == MPPWord32 {
			l.mot, l.present = v, present
		}
	}
	l.ctx = ContexteDeLecture{Profil: fc.ProfilDeBalayage(), Obs: obs}
	return l
}

// identite rend le GlobalID de l objet que le record NEW `r` du paquet `p` cree, et faux quand le deserialiseur
// ne le livre pas (bloc illisible).
func (l *lecteurDIdentite) identite(p *lecture.Paquet, r *FrameRecord) (uint32, bool) {
	return l.motAvec(p, r, consumeDefaultStateTI37)
}

// motDe rend le mot de type de l objet que le record NEW `r` du paquet `p` cree, lu par le deserialiseur d etat de SON archetype ; faux quand
// l archetype n a pas de deserialiseur ou que le bloc ne livre pas de mot.
func (l *lecteurDIdentite) motDe(p *lecture.Paquet, r *FrameRecord) (uint32, bool) {
	fn, ok := defaultStateDeserByTI[r.TypeIndex]
	if !ok {
		return 0, false
	}
	return l.motAvec(p, r, fn)
}

// motAvec deroule le deserialiseur `fn` sur l etat de creation du record `r` et rend le mot de 32 bits qu il a publie.
func (l *lecteurDIdentite) motAvec(p *lecture.Paquet, r *FrameRecord, fn func(*Lecteur)) (uint32, bool) {
	l.mot, l.present = 0, false
	br := LecteurSur(p.Payload)
	br.PoserContexte(l.ctx)
	br.SetBitPos(r.HeaderBit + woNewHeaderBits)
	fn(br)
	return uint32(l.mot), l.present //nolint:gosec // mot de 32 bits (R(32))
}

// motDImageCle rend le mot de type de l objet que le record d image-cle `r` du paquet `p` montre : l etat par defaut de l enregistrement complet de
// l entite, lu apres l en-tete et le mot de taille ([consumeFullStateDefaultBlock]) par le deserialiseur d etat de SON archetype. Faux quand
// l etat par defaut est absent, que l archetype n a pas de deserialiseur ou que le bloc ne livre pas de mot.
func (l *lecteurDIdentite) motDImageCle(p *lecture.Paquet, r *lecture.Record) (uint32, bool) {
	l.mot, l.present = 0, false
	br := relecteurDEtatComplet(p.Payload, l.ctx, l.ctx.Obs)
	br.SetBitPos(int(r.Debut) + br.cadre().EnTeteBits)
	consumeFullStateDefaultBlock(br, uint32(r.TI), false) //nolint:gosec // TI positif garde par l appelant
	return uint32(l.mot), l.present                       //nolint:gosec // mot de 32 bits (R(32))
}
