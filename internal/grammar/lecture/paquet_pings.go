package lecture

// paquet_pings.go — les messages de la vue A que les pings lisent : le message `PlayerCalloutRequest`
// (genre 120) et les événements de jeu (genre 82) qui portent un ping.

// MessagePlayerCallout est un message `PlayerCalloutRequest` (genre 120, lecteur `FUN_142f163e0`,
// [chargeAppelDeJoueur]) de la vue A : le ping-wheel callout request (grammar/vue_a_pings.go). Le
// message était lu pour rester aligné puis jeté en entier.
//
// CE QUE LA FORME ÉTABLIT : trois références de message OPTIONNELLES (domaines 8, 8, 7, dans l'ordre
// lu), un champ `R(5)`, une position quantifiée au MÊME niveau (0x10) que les positions de bipède, et
// deux listes comptées de références à largeur variable.
//
// CE QUE LA FORME N'ÉTABLIT PAS, ET QUE CE TYPE NE DÉCIDE PAS : lequel des trois Ref est le pingeur et
// lequel (s'il y en a un) est la cible marquée ; ce que l'enum R5 encode ; ce que nomment List1 et List2.
// Ce type publie donc les trois références et les deux listes TELLES QUE LUES, dans l'ordre du message,
// jamais relabelisées « pingeur » ou « cible ».
//
// Ce type n'est PAS gelé par `tailles_test.go` : il porte deux listes de longueur variable.
type MessagePlayerCallout struct {
	// Debut est le premier bit du message : le bit de continuation qui l'annonce.
	Debut uint32
	// R5 est le champ `R(5)` brut lu en tête de charge (`FUN_1424e2f20`), 0-31 ; non décodé.
	R5 uint8
	// X, Y, Z est la position du ping, déquantifiée au niveau 0x10 (repère monde) ; valide seulement si
	// Drapeaux&CalloutPositionLue.
	X, Y, Z float32
	// Ref sont les trois références de message, dans l'ordre lu (domaines 8, 8, 7) ; RefGen leurs
	// générations (2 bits). Valide par bit : Drapeaux&(CalloutRef0|CalloutRef1|CalloutRef2).
	Ref    [3]uint16
	RefGen [3]uint8
	// List1 est la première liste comptée (catégorie à largeur variable 1, sonde) ; List2 la seconde
	// (catégorie 0). Ce qu'elles nomment n'est pas établi ; nil quand la liste est vide.
	List1, List2 []CalloutRef
	// Drapeaux : [CalloutRef0], [CalloutRef1], [CalloutRef2], [CalloutPositionLue].
	Drapeaux uint8
}

// CalloutRef est une entrée d'une liste comptée d'un [MessagePlayerCallout] : l'index brut à largeur
// variable de la référence (`FUN_1406d3140`) et sa queue de génération (2 bits), non déquantifiés, sans base.
type CalloutRef struct {
	Index uint64
	Gen   uint64
}

// Les drapeaux d'un [MessagePlayerCallout].
const (
	// CalloutRef0, CalloutRef1, CalloutRef2 : la porte de la référence de message correspondante
	// (indices 0, 1, 2 de Ref/RefGen) est ouverte.
	CalloutRef0 uint8 = 1 << iota
	CalloutRef1
	CalloutRef2
	// CalloutPositionLue : la position a été lue ET déquantifiée.
	CalloutPositionLue
)

// EvenementCourt est un `PlayerGameEventSmall` (genre 82) lu en entier, tel que les pings le lisent : le
// sac texte (la ligne du fil), les propriétés du marqueur et le masque des destinataires. La vue A ne
// range que les événements qui portent l'un des deux ([grammar.evenementDePing]).
type EvenementCourt struct {
	// Texte est le nom du sac texte (l'identifiant de chaîne de la ligne du fil) et TextePresent sa porte.
	Texte        uint32
	TextePresent bool
	// Entrees sont les emplacements du sac texte : sous-type et valeur (un index de participant pour le sous-type 1).
	Entrees []EntreeDEvenement
	// Proprietes sont les entrées du sac de propriétés que les pings lisent.
	Proprietes []ProprieteDEvenement
	// Destinataires est le masque `32 x R(1)` des destinataires, premier bit lu = participant 0.
	Destinataires uint32
}

// EntreeDEvenement est un emplacement du sac texte d'un événement.
type EntreeDEvenement struct {
	SousType uint8
	Valeur   uint64
	AValeur  bool
}

// ProprieteDEvenement est une entrée du sac de propriétés d'un événement : son nom (un identifiant de
// chaîne), son étiquette, la valeur de 32 bits des étiquettes 1, 2, 3 et 6, et la position monde
// déquantifiée d'une étiquette de position.
type ProprieteDEvenement struct {
	Nom     uint32
	Tag     uint8
	Valeur  uint32
	X, Y, Z float32
	// Position dit que X, Y, Z ont été lus et déquantifiés.
	Position bool
}
