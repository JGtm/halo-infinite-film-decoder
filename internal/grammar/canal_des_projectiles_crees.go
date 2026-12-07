package grammar

// canal_des_projectiles_crees.go : TOUTES LES CREATIONS DE PROJECTILE, UN CANAL DE LA MARCHE DES TRAMES.
//
// # CE QUE LE FILM ECRIT
//
// Chaque projectile physique que le jeu cree est une entite de l archetype projectile ([ProjectileTypeIndex]), ecrite par un record de creation
// (NEW) dont l etat par defaut porte son TYPE (le mot de 32 bits du tag `proj`) et son CREATEUR (la reference de categorie 1 : l unite qui l a
// cree). La lecture de ces deux valeurs est celle du canal des projectiles colles ([lecteurDeNaissance]) : un seul lecteur de l etat de creation,
// jamais un second. Ce canal-ci s en distingue par ce qu il retient : la creation de TOUS les projectiles, collee ou non.
//
// # CE QUE CE CANAL REND, ET CE QU IL NE DIT PAS
//
// Une ligne par creation lue jusqu au bout : l instant, la cle (slot, generation), le type, le createur quand la porte du film l ecrit, et la fin
// de la vie quand le flux la montre. UNE VIE FINIT A LA SUPPRESSION DE SON SLOT OU A LA CREATION SUIVANTE SOUS CE SLOT, de n importe quel type :
// la cle d un projectile (slot, generation sur deux bits) revient apres quatre vies, la fin se lit donc sur le slot, jamais sur la seule cle.
//
// Le canal ne dit pas quel tir ou quelle arme a produit le projectile : le film ne l ecrit pas. Il ne dit pas non plus ce que valent les
// projectiles que le film n ecrit pas (armes a balle, Calcineur). Un record de creation desaligne avant sa fin est ecarte et compte
// ([types.ProjectileCreationStats.Desynced]) : rien ne prouve ce qu il porte.
//
// Le canal ne marche rien lui-meme, ne pose aucun crochet et ne tient que la table des vies ouvertes : la sortie ne depend ni du nombre de fils
// ni des voies. Il ne depend pas de la declaration d `i10` par l archetype, contrairement au canal des collages.

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// canalDesProjectilesCrees est le canal des creations de projectile de la marche des trames ([CanalDesTrames]).
type canalDesProjectilesCrees struct {
	m   *MarcheDistribuee
	st  types.ProjectileCreationStats
	out []types.ProjectileCreation
	// naissance lit l etat de creation du record NEW ([lecteurDeNaissance.lire]) ; remplacable par un test.
	naissance func(*lecture.Paquet, *FrameRecord) naissanceDeProjectile
	// ouvertes tient, par slot, le rang dans `out` de la vie que le flux montre ouverte.
	ouvertes map[uint32]int
}

// nouveauCanalDesProjectilesCrees prepare le canal du film `fc`.
func nouveauCanalDesProjectilesCrees(fc *FilmContext) *canalDesProjectilesCrees {
	return &canalDesProjectilesCrees{ouvertes: map[uint32]int{}, naissance: nouveauLecteurDeNaissance(fc).lire}
}

// Interets : aucun. Le canal relit l etat de creation a l en-tete du record, sans crochet sur la marche.
func (c *canalDesProjectilesCrees) Interets() []Interet { return nil }

// Brancher garde ce que la marche expose ; le canal ne pose aucun crochet.
func (c *canalDesProjectilesCrees) Brancher(_ *Observation, m *MarcheDistribuee) { c.m = m }

// Clore trie les creations par instant, sans quitter l ordre du flux pour deux creations du meme instant, et marque le canal joue.
func (c *canalDesProjectilesCrees) Clore(BilanDeMarche) {
	slices.SortStableFunc(c.out, func(a, b types.ProjectileCreation) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	c.st.Scanned = true
	c.ouvertes = nil
}

// Trame lit les records de creation de la trame `p`. Une liste que la marche n a pas localisee se relit comme le fait le canal des morts
// ([MarcheDistribuee.recupererLaListe]) ; si elle reste illisible, la trame ne dit rien des projectiles et se compte.
func (c *canalDesProjectilesCrees) Trame(p *lecture.Paquet) {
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

// lire range le record `r` : la suppression d un slot et la creation d un autre type finissent la vie ouverte sous ce slot ; la creation d un
// projectile la finit aussi et ouvre la suivante.
func (c *canalDesProjectilesCrees) lire(p *lecture.Paquet, r *FrameRecord) {
	switch {
	case r.Type == recDel:
		c.finir(r.Slot, p.TS)
	case r.Type != recNew:
	case r.TypeIndex != ProjectileTypeIndex:
		c.finir(r.Slot, p.TS)
	default:
		c.finir(r.Slot, p.TS)
		c.creer(p, r)
	}
}

// finir ferme la vie ouverte sous `slot` a l instant `us`, si le flux en montre une.
func (c *canalDesProjectilesCrees) finir(slot uint32, us uint64) {
	rang, ok := c.ouvertes[slot]
	if !ok {
		return
	}
	delete(c.ouvertes, slot)
	c.out[rang].EndUS, c.out[rang].HasEnd = us, true
	c.st.Ended++
}

// creer rend la creation que le record NEW de projectile `r` pose, ou l ecarte et la compte quand le record s est desaligne avant sa fin.
func (c *canalDesProjectilesCrees) creer(p *lecture.Paquet, r *FrameRecord) {
	if r.DesyncAt != -1 {
		c.st.Desynced++
		return
	}
	n := c.naissance(p, r)
	cr := types.ProjectileCreation{TimestampUS: p.TS, Life: types.LifeKey{Slot: r.Slot, Gen: r.ID >> 30},
		Tag: n.tag, HasTag: n.aTag, Creator: n.createur, HasCreator: n.aCreateur}
	c.st.Read++
	c.st.WithCreator += unSi(cr.HasCreator)
	c.st.NoCreator += unSi(!cr.HasCreator)
	c.st.NoTag += unSi(!cr.HasTag)
	c.ouvertes[r.Slot] = len(c.out)
	c.out = append(c.out, cr)
}
