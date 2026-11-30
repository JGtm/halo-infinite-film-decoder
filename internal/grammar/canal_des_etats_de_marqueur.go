package grammar

// canal_des_etats_de_marqueur.go — LES GROUPES D ETATS VISUELS DES MARQUEURS D ECRAN (ti=12 `i20` a `i27`)
// DANS LES TRAMES DELTA, UN CANAL DE LA MARCHE DES TRAMES (ADR 0037 IR-2).
//
// # CE QUE LE FILM ECRIT
//
// Un marqueur d objectif montre un jeu de groupes d etats visuels : chacun un nom, un etat (deux identifiants
// de chaine) et un jeu de filtres dont une clause designe une equipe ([NavpointStateGroup]). Le premier groupe
// porte l equipe qui tient l objet ; le groupe `control_point` porte, comme etat, la lettre de la zone. Le
// moteur ne reecrit un groupe qu a son changement : la lettre est ecrite a la creation du marqueur, l equipe a
// chaque changement de proprietaire.
//
// # CE QUE CE CANAL REND, ET CE QU IL NE DIT PAS
//
// Les valeurs BRUTES — nom, etat, equipe — de chaque groupe pose, avec le slot du marqueur, l horloge du paquet
// et l indice du groupe, rendues par la couche de capture : jamais un octet. Ce que le nom et l etat veulent
// dire est affaire de la publication. Le canal ne rattache le marqueur a aucune zone : le film ne porte aucun
// identifiant de ce lien (les references de proprietes du marqueur sont vides), seule la concordance des
// changements de proprietaire le dit, et c est un controle de la publication, jamais une lecture.

import "github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"

// navpointStateGroupNames range les huit composants de groupe d etats, dans l ordre de leur indice de groupe.
var navpointStateGroupNames = [...]string{
	compNavpointVisualStateGroups0, compNavpointVisualStateGroups1, compNavpointVisualStateGroups2,
	compNavpointVisualStateGroups3, compNavpointVisualStateGroups4, compNavpointVisualStateGroups5,
	compNavpointVisualStateGroups6, compNavpointVisualStateGroups7,
}

// navpointStateGroupIndex rend l indice de groupe (0 a 7) d un composant de groupe d etats, -1 pour un autre
// composant.
func navpointStateGroupIndex(name string) int {
	for i, n := range navpointStateGroupNames {
		if n == name {
			return i
		}
	}
	return -1
}

// EtatDeMarqueurLu est la lecture d UN groupe d etats visuels d un marqueur, dans une trame delta.
type EtatDeMarqueurLu struct {
	// Slot et Gen sont le slot du marqueur et la generation de sa vie : un slot recycle est un autre marqueur.
	Slot uint32
	Gen  uint8
	// TimestampUS est l horloge du film du paquet qui porte la lecture, en microsecondes.
	TimestampUS uint64
	// Group est l indice du groupe dans le marqueur : 0 pour `i20`, 7 pour `i27`.
	Group int
	// Name, State, Team : la valeur du groupe ([NavpointStateGroup]).
	Name, State uint32
	Team        EquipeDeFiltre
	// Chained dit que le record qui porte la lecture est clos sans desynchronisation.
	Chained bool
}

// StatsDesMarqueurs sont les denominateurs du canal.
type StatsDesMarqueurs struct {
	// Trames : les trames delta dont la liste d entites a ete lue ; TramesNonLues : celles dont la liste n a pas
	// ete localisee, et dont aucune valeur n a donc ete lue.
	Trames, TramesNonLues int
	// Records : les records de marqueur qui portent au moins un groupe pose.
	Records int
}

// MarqueursLus est ce que le canal rend d un film.
type MarqueursLus struct {
	// Lectures sont les groupes poses lus dans les trames delta, dans l ordre du flux.
	Lectures []EtatDeMarqueurLu
	Stats    StatsDesMarqueurs
}

// canalDesEtatsDeMarqueur est le canal des groupes d etats des trames delta ([CanalDesTrames]).
type canalDesEtatsDeMarqueur struct {
	m  *MarcheDistribuee
	lu MarqueursLus
}

func nouveauCanalDesEtatsDeMarqueur() *canalDesEtatsDeMarqueur { return &canalDesEtatsDeMarqueur{} }

// Interets : les huit composants de groupe d etats de ti=12, dans les trames.
func (*canalDesEtatsDeMarqueur) Interets() []Interet {
	out := make([]Interet, len(navpointStateGroupNames))
	for i, n := range navpointStateGroupNames {
		out[i] = Interet{Phase: PhaseTrames, TI: navpointRadialArchIndex, Composant: n}
	}
	return out
}

// Brancher garde ce que la marche expose ; le canal ne pose aucun crochet.
func (c *canalDesEtatsDeMarqueur) Brancher(_ *Observation, m *MarcheDistribuee) { c.m = m }

// Clore : rien, le canal se lit par [canalDesEtatsDeMarqueur.resultat].
func (*canalDesEtatsDeMarqueur) Clore(BilanDeMarche) {}

// Trame range les groupes d etats des records de marqueur de la trame.
func (c *canalDesEtatsDeMarqueur) Trame(p *lecture.Paquet) {
	recs, lus := c.m.recordsDeLaTrame()
	if !lus {
		if listeAnnoncee(&p.VueA) {
			c.lu.Stats.TramesNonLues++
		}
		return
	}
	c.lu.Stats.Trames++
	for i := range recs {
		if recs[i].TypeIndex == navpointRadialArchIndex && c.ranger(p.TS, &recs[i]) {
			c.lu.Stats.Records++
		}
	}
}

// ranger verse les groupes poses du record `r` et dit s il en portait un.
func (c *canalDesEtatsDeMarqueur) ranger(ts uint64, r *FrameRecord) bool {
	vu := false
	for _, comp := range r.Trace.Comps {
		if !comp.Ported {
			continue
		}
		g, ok := comp.NavpointStateGroupOf()
		if !ok || !g.Set {
			continue
		}
		vu = true
		c.lu.Lectures = append(c.lu.Lectures, EtatDeMarqueurLu{Slot: r.Slot, Gen: uint8(r.ID >> 30), TimestampUS: ts,
			Group: navpointStateGroupIndex(comp.Name), Name: g.Name, State: g.State, Team: g.Team,
			Chained: r.DesyncAt == -1})
	}
	return vu
}

// resultat rend ce que le canal a lu.
func (c *canalDesEtatsDeMarqueur) resultat() MarqueursLus { return c.lu }
