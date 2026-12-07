package grammar

// canal_des_objets_crees.go : LA CREATION DES OBJETS DU MONDE ET LEUR TYPE, UN CANAL DE LA MARCHE DES TRAMES ET DES IMAGES-CLES.
//
// # CE QUE LE FILM ECRIT
//
// Le record de creation (NEW) d un objet dont l etat par defaut porte le bloc `object-multiplayer-properties` (l equipement, l arme au sol, le
// vehicule et les autres archetypes d objet : [aUnMotDeType]) ecrit le mot de 32 bits inconditionnel de ce bloc ([MPPWord32]) : l identifiant
// du tag de l objet, son TYPE. Le mot se relit comme celui de l equipement ([lecteurDIdentite]) : le canal reprend le record a son en-tete avec un
// lecteur a lui et deroule le MEME deserialiseur d etat que la marche, celui de l archetype du record.
//
// # LES OBJETS DEJA PRESENTS A L IMAGE-CLE
//
// Un objet que le film ne cree pas dans les trames (present des la premiere image-cle, ou dont le record de creation est illisible) figure dans les
// images-cles : l enregistrement complet de l entite y porte le MEME etat par defaut ([consumeFullStateDefaultBlock]), donc le meme mot. Le canal le
// relit a l en-tete du record et rend une creation marquee `FromKeyframe`, a l instant de l image-cle qui montre la cle (ou son nouveau mot) pour la
// premiere fois ; une cle deja rendue avec le meme mot, par sa creation ou par une image-cle precedente, n est pas rendue de nouveau.
//
// # CE QUE CE CANAL REND, ET CE QU IL NE DIT PAS
//
// Une ligne par creation lue jusqu au bout : l instant, la cle (slot, generation), l archetype et le mot. Il ne dit pas quand la vie finit : une cle
// (slot, generation) se reutilise apres quatre vies, un lecteur qui cherche le type d un objet a un instant prend la DERNIERE creation de sa cle
// avant cet instant. Un record de trame desaligne avant sa fin est ecarte et compte ([types.ObjectCreationStats.Desynced]).
//
// Le canal ne marche rien lui-meme et ne pose aucun crochet : la sortie ne depend ni du nombre de fils ni des voies.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// aUnMotDeType dit si l archetype `ti` fait partie des archetypes d objet dont l etat par defaut porte le bloc de proprietes multijoueur, donc le mot de type. Le projectile
// (ti=41) a son canal ([canalDesProjectilesCrees]) ; le bipede et les archetypes sans ce bloc n ecrivent aucun mot.
func aUnMotDeType(ti uint32) bool {
	switch ti {
	case 36, EquipmentTypeIndex, 38, 39, VehicleTypeIndex, GroundWeaponTypeIndex, 43:
		return true
	}
	return false
}

// canalDesObjetsCrees est le canal des creations d objet de la marche des trames ([CanalDesTrames]) et des images-cles ([CanalDImageCle]).
type canalDesObjetsCrees struct {
	m   *MarcheDistribuee
	st  types.ObjectCreationStats
	out []types.ObjectCreation
	// motDeType lit le mot de type du record NEW ([lecteurDIdentite.motDe]) ; motImageCle celui d un record d image-cle. Remplacables par un test.
	motDeType   func(*lecture.Paquet, *FrameRecord) (uint32, bool)
	motImageCle func(*lecture.Paquet, *lecture.Record) (uint32, bool)
	// derniers tient, par cle, le dernier mot que les images-cles ont montre : une image-cle qui montre la meme cle avec le meme mot ne rend rien.
	derniers map[types.LifeKey]uint32
}

// nouveauCanalDesObjetsCrees prepare le canal du film `fc`.
func nouveauCanalDesObjetsCrees(fc *FilmContext) *canalDesObjetsCrees {
	c := &canalDesObjetsCrees{derniers: map[types.LifeKey]uint32{}}
	if fc == nil {
		c.motDeType = func(*lecture.Paquet, *FrameRecord) (uint32, bool) { return 0, false }
		c.motImageCle = func(*lecture.Paquet, *lecture.Record) (uint32, bool) { return 0, false }
		return c
	}
	l := nouveauLecteurDIdentite(fc)
	c.motDeType = l.motDe
	c.motImageCle = l.motDImageCle
	return c
}

// Interets : aucun. Le canal relit l etat de creation a l en-tete du record, sans crochet sur la marche.
func (c *canalDesObjetsCrees) Interets() []Interet { return nil }

// Brancher garde ce que la marche expose ; le canal ne pose aucun crochet.
func (c *canalDesObjetsCrees) Brancher(_ *Observation, m *MarcheDistribuee) { c.m = m }

// Clore trie les creations par instant, sans quitter l ordre du flux pour deux creations du meme instant, et marque le canal joue.
func (c *canalDesObjetsCrees) Clore(BilanDeMarche) {
	c.retirerLesReconfirmations()
	slices.SortStableFunc(c.out, func(a, b types.ObjectCreation) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	c.st.Scanned = true
	c.derniers = nil
}

// retirerLesReconfirmations retire les creations d image-cle que la creation d une trame, de meme cle et de meme mot, precede : l image-cle ne fait alors
// que montrer un objet que sa creation a deja rendu.
func (c *canalDesObjetsCrees) retirerLesReconfirmations() {
	type cleEtMot struct {
		vie types.LifeKey
		mot uint32
	}
	nees := map[cleEtMot]uint64{}
	for _, o := range c.out {
		if !o.FromKeyframe && o.HasTag {
			k := cleEtMot{o.Life, o.Tag}
			if t, ok := nees[k]; !ok || o.TimestampUS < t {
				nees[k] = o.TimestampUS
			}
		}
	}
	c.out = slices.DeleteFunc(c.out, func(o types.ObjectCreation) bool {
		t, ok := nees[cleEtMot{o.Life, o.Tag}]
		return o.FromKeyframe && ok && t <= o.TimestampUS
	})
}

// ImageCle relit le mot de type des objets que l image-cle montre et que le canal ne connait pas encore.
func (c *canalDesObjetsCrees) ImageCle(p *lecture.Paquet, _ *MarcheDistribuee) {
	for i := range p.Records {
		r := &p.Records[i]
		if r.TI < 0 || !aUnMotDeType(uint32(r.TI)) { //nolint:gosec // TI positif garde
			continue
		}
		mot, aMot := c.motImageCle(p, r)
		if !aMot {
			continue
		}
		if dernier, vu := c.derniers[r.Vie]; vu && dernier == mot {
			continue
		}
		c.st.KeyframeRead++
		c.derniers[r.Vie] = mot
		c.out = append(c.out, types.ObjectCreation{TimestampUS: p.TS, Life: r.Vie, Archetype: uint32(r.TI), Tag: mot, HasTag: true, FromKeyframe: true}) //nolint:gosec // TI positif garde
	}
}

// Trame lit les records de creation de la trame `p`. Une liste que la marche n a pas localisee se relit comme le fait le canal des projectiles
// crees ; si elle reste illisible, la trame ne dit rien des objets et se compte.
func (c *canalDesObjetsCrees) Trame(p *lecture.Paquet) {
	annoncee := listeAnnoncee(&p.VueA)
	recs, lus := c.m.recordsDeLaTrame()
	if !lus && annoncee {
		var libre bool
		recs, lus, libre = c.m.recupererLaListe()
		c.st.WideLocations += unSi(libre)
	}
	if !lus {
		if annoncee && p.VueA.Etat != lecture.VueArretee {
			c.st.UnreadFrames++
		}
		return
	}
	c.st.Frames++
	for i := range recs {
		c.lire(p, &recs[i])
	}
}

// lire range le record `r` s il est la creation d un archetype suivi : la creation est rendue avec son mot, ou ecartee et comptee quand le record
// s est desaligne avant sa fin.
func (c *canalDesObjetsCrees) lire(p *lecture.Paquet, r *FrameRecord) {
	if r.Type != recNew || !aUnMotDeType(r.TypeIndex) {
		return
	}
	if r.DesyncAt != -1 {
		c.st.Desynced++
		return
	}
	mot, aMot := c.motDeType(p, r)
	vie := types.LifeKey{Slot: r.Slot, Gen: r.ID >> 30}
	c.st.Read++
	c.st.NoTag += unSi(!aMot)
	c.out = append(c.out, types.ObjectCreation{TimestampUS: p.TS, Life: vie, Archetype: r.TypeIndex, Tag: mot, HasTag: aMot})
}
