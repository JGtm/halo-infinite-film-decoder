package grammar

// movement_states_composants.go — LES ETIQUETTES DE REGISTRE DES COMPOSANTS D ETAT DE MOUVEMENT ET LA FENTE DU SPRINT.
// Deplacement pur depuis `movement_states.go` (fichier au-dela du seuil de 500 lignes) : aucune ligne de logique ne change.
// `nouveauCanalDesEtats`, a la fin, a ete deplace de la meme facon pour faire place au canal des marqueurs.

import "github.com/JGtm/halo-infinite-film-decoder/types"

// Les etiquettes de registre des trois composants, avec leurs deux orthographes : les films
// portent l une OU l autre (avec ou sans `-component`), comme toute la famille.
// sprintAbilitySlotRaw est la valeur BRUTE d `i57` qui designe la fente du sprint.
//
// DEUX, ET PAS UN : le flux lit `R(2)` et l ecrivain pose `bloc+3 = valeur - 1`
// (`FUN_142f268c4`), donc la fente `1` — celle de `'sasp'`, nommee par `FUN_14319d1ec` — se lit
// `2` dans le flux. Le decalage vit ICI, en un seul point, plutot que dans chaque lecteur.
const sprintAbilitySlotRaw = 2

// abilityComponentName / abilityComponentAlt : l etiquette de registre d `i57`, deux orthographes.
const (
	abilityComponentName = "biped-spartan-ability-component"
	abilityComponentAlt  = "biped-spartan-ability"
)

const (
	crouchComponentName    = "unit-crouch-component"
	crouchComponentNameAlt = "unit-crouch"
	slideComponentName     = "biped-slide-component"
	slideComponentNameAlt  = "biped-slide"
	mobilityComponentName  = "biped-mobility-action-component"
	mobilityComponentAlt   = "biped-mobility-action"
)

// velocityComponentName est l etiquette de registre d `i1` du bipede, la seule que le deserialiseur
// de la vitesse de translation lit et publie ([EtatVitesse], `dispatch_object.go`).
const velocityComponentName = "object-translational-velocity-dynamic-precision-component"

// nouveauCanalDesEtats prepare le canal des etats de mouvement d un film de registre `reg` et
// d archetype bipede `arch`.
//
// AUCUNE ERREUR quand les quatre etats manquent, et c est delibere : un film dont l archetype
// bipede ne declare aucun des quatre ne transmet pas les etats de mouvement. C est un fait MESURE,
// que `Absent` publie au lieu de le confondre avec un film ou personne ne s accroupit.
func nouveauCanalDesEtats(st *types.MovementStateStats, reg *Registry, arch Archetype) *movementStateScanner {
	transmet := componentIndexOfAny(arch, crouchComponentName, crouchComponentNameAlt) >= 0 ||
		componentIndexOfAny(arch, slideComponentName, slideComponentNameAlt) >= 0 ||
		componentIndexOfAny(arch, mobilityComponentName, mobilityComponentAlt) >= 0 ||
		componentIndexOfAny(arch, abilityComponentName, abilityComponentAlt) >= 0
	return &movementStateScanner{st: st, transmet: transmet, vues: map[movementStateKey]types.MovementStateRead{},
		physique: occurrencesDe(reg, compVehicleTypePhysics)}
}

// publierLesEtatsDeMouvement derive les sauts, publie les intervalles d'etat du scanner `sc` et les range dans la marche, qu'il marque lue.
func (m *MarcheDesTrames) publierLesEtatsDeMouvement(sc *movementStateScanner) {
	sc.deriverLesSauts()
	sc.publier()
	m.MovementStateStats.Scanned = true
	m.MovementStates = sc.out
}
