package replay

// mesure_projectile.go — OUTIL DE MESURE, HORS LIVRAISON (branche `mesure/regle-jordan`) : regles PHYSIQUES, sans coefficient, pour
// le Disrupteur, le Fusil electrique et le Ravageur, tirees des donnees du jeu lues par un contributeur externe (valeurs des tags
// `jpt!`, `proj` et `scbd`) :
//
//   - un projectile ecrit son impact et, s'il en a une, sa detonation au meme instant : une touche par (instant, victime) ;
//   - la surcombinaison (effet partage par le Disrupteur et le Fusil electrique) survient a l'impact du coup qui la declenche :
//     meme cle, elle se replie dans ce coup ;
//   - les arcs electriques (effet partage, un saut tous les 0,25 s, au plus 4 projectiles) : comptes ou non selon la variante ;
//   - le degat continu du Disrupteur (apres une surcombinaison, environ 75 tics de 1) : jamais une touche.
//
// Trois variantes, appliquees aux seules lignes de ces trois armes (les autres lignes gardent la regle actuelle) :
// `projectile_sans_arcs`, `projectile_avec_arcs` (un arc = une touche par (instant, victime)) et `projectile_par_effet` (impact,
// detonation, surcombinaison et arc comptes separement : cle (instant, victime, effet)). Comme les autres variantes de la mesure,
// elles ne comptent que les degats sur un bipede autre que le tireur.

import (
	"sync"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// effets de la mesure physique : role de chaque tag `jpt!`.
const (
	roleProjetCoup    = iota + 1 // impact ou detonation d'un projectile, ou surcombinaison
	roleProjetArc                // arc electrique
	roleProjetContinu            // degat continu du Disrupteur
)

var effetsProjet = map[uint32]int{
	0x5f4f28f1: roleProjetCoup, // Disrupteur, impact du projectile 08077026
	0x7fe3cedc: roleProjetCoup, // Disrupteur, impact du projectile b7147a88 (variante)
	0xeea85c26: roleProjetCoup, // Disrupteur, detonation du projectile b7147a88
	0x7ff0849c: roleProjetCoup, // Fusil electrique, impact du projectile 96555d72
	0x0ff7b934: roleProjetCoup, // Fusil electrique, impact du projectile c78181f2 (variante)
	0xd1e01803: roleProjetCoup, // surcombinaison, partagee
	0x62ea636f: roleProjetCoup, // Ravageur, impact du projectile e16e6169
	0x3584ae71: roleProjetCoup, // Ravageur, detonation du projectile e16e6169
	0x1ed34604: roleProjetCoup, // Ravageur, impact des projectiles 40366ab0 et apparentes
	0x1fc1a4e6: roleProjetCoup, // Ravageur, detonation des projectiles 40366ab0 et 5def8151
	0xffebe84e: roleProjetArc,  // arc electrique, partage
	0x7e6a7461: roleProjetContinu,
}

// effetsDesArmesProjet : les effets propres a chaque arme ; leurs armes compatibles sont les lignes que la mesure remplace.
var effetsDesArmesProjet = []uint32{0x5f4f28f1, 0x7fe3cedc, 0xeea85c26, 0x7ff0849c, 0x0ff7b934, 0x62ea636f, 0x3584ae71, 0x1ed34604, 0x1fc1a4e6}

var tagsArmesProjet = sync.OnceValue(func() map[uint32]bool {
	out := map[uint32]bool{}
	for _, e := range effetsDesArmesProjet {
		for _, id := range armesCompatiblesDeLEffet(e, false) {
			out[tagDeLArme(id)] = true
		}
	}
	return out
})

type cleProjet struct {
	tireur string
	frame  int
	unite  uint16
	gen    uint8
}

type cleProjetEffet struct {
	cleProjet
	effet uint32
}

// projetCles porte les cles vues des trois variantes.
type projetCles struct {
	sansArcs, avecArcs map[cleProjet]bool
	parEffet           map[cleProjetEffet]bool
	cibles             map[cleProjet]bool
}

func nouvellesClesProjet() projetCles {
	return projetCles{sansArcs: map[cleProjet]bool{}, avecArcs: map[cleProjet]bool{}, parEffet: map[cleProjetEffet]bool{}, cibles: map[cleProjet]bool{}}
}

// projet compte le degat `d` (frame `t`, deja classe sur un bipede autre que le tireur) dans les trois variantes physiques, sous la
// ligne de la regle actuelle. Un effet hors de la table compte comme un coup.
func (m *mesureur) projet(d grammar.DegatLu, t int, tireur string, tagActuel uint32) {
	role := effetsProjet[d.Tag]
	if role == roleProjetContinu {
		return
	}
	l := m.ligne(tireur, tagActuel)
	k := cleProjet{tireur, t, d.Victime, d.GenVictime}
	if role != roleProjetArc && !m.projetVus.sansArcs[k] {
		m.projetVus.sansArcs[k] = true
		l.TouchesProjetSansArcs++
	}
	if !m.projetVus.avecArcs[k] {
		m.projetVus.avecArcs[k] = true
		l.TouchesProjetAvecArcs++
	}
	if ke := (cleProjetEffet{k, d.Tag}); !m.projetVus.parEffet[ke] {
		m.projetVus.parEffet[ke] = true
		l.TouchesProjetParEffet++
	}
}

// finirProjet pose les variantes physiques de la ligne : ses comptes pour une arme de la mesure, la regle actuelle sinon.
func finirProjet(l *LigneJordan) {
	l.ProjetApplique = tagsArmesProjet()[tagDuTexteHex(l.Arme)]
	if !l.ProjetApplique {
		l.TouchesProjetSansArcs, l.TouchesProjetAvecArcs, l.TouchesProjetParEffet = l.TouchesActuelle, l.TouchesActuelle, l.TouchesActuelle
		l.TouchesProjetVehicules, l.TouchesProjetObjets = 0, 0
	}
}

// projetCible compte le degat `d` sur un vehicule (`vehicule`) ou un objet a la regle physique : une touche par (instant, unite
// touchee), arcs compris, degat continu exclu. Les comptes sont separes (`TouchesProjetVehicules`, `TouchesProjetObjets`) : la
// synthese les ajoute a la variante de son choix. Ils restent a zero pour une arme hors de la mesure (cf. [finirProjet]).
func (m *mesureur) projetCible(d grammar.DegatLu, t int, tireur string, tagActuel uint32, vehicule bool) {
	if effetsProjet[d.Tag] == roleProjetContinu {
		return
	}
	k := cleProjet{tireur, t, d.Victime, d.GenVictime}
	if m.projetVus.cibles[k] {
		return
	}
	m.projetVus.cibles[k] = true
	l := m.ligne(tireur, tagActuel)
	if vehicule {
		l.TouchesProjetVehicules++
	} else {
		l.TouchesProjetObjets++
	}
}
