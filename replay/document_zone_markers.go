package replay

// document_zone_markers.go — LES MARQUEURS D ECRAN DES ZONES : L ETAT ET L EQUIPE QUE LE FILM LEUR ECRIT.
//
// # CE QUE C EST
//
// Chaque zone d un mode a zones tenues porte, a l ecran, un marqueur (`managed-navpoint`, ti=12). Le film en
// replique les groupes d etats visuels : le premier porte l equipe qui tient l objet, le groupe `has_progress`
// l equipe dont la capture est en cours et, comme etat, `contested` tant que la zone est disputee, le groupe
// `control_point` la lettre de la zone (la lecture est celle de libfilmshell, OpenSpartan, MIT : zones.rs et
// navpoint.rs). Ce calque publie, par marqueur, ces trois faits dans le temps.
//
// # CE QU IL NE DIT PAS
//
// QUELLE zone du catalogue le marqueur designe : le film n en ecrit aucun identifiant (les references de
// proprietes du marqueur sont vides). Le lien ne se lit que par une concordance des changements de proprietaire,
// qui est un CONTROLE du rang de lettre publie (`coverage.zones.lettersAgreed`), jamais une valeur de ce calque.
// Un marqueur est donc publie pour lui-meme, sans `zoneRef`.

// ZoneMarker est l etat dans le temps d un marqueur d ecran de zone.
type ZoneMarker struct {
	// Letter est le rang de la lettre que le marqueur porte (0 = A, 1 = B, 2 = C), lu dans l etat de son groupe
	// `control_point`. Absent quand le marqueur n en porte pas, ou quand l etat n est la lettre d aucune de
	// `a` a `z`.
	Letter *int `json:"letter,omitempty"`
	// States est l etat du marqueur a chaque changement, en frames (meme axe que `ZoneSpan.T0`), trie par T. Chaque
	// entree tient jusqu a la suivante ; la derniere tient jusqu a la fin du film.
	States []ZoneMarkerState `json:"states"`
}

// ZoneMarkerState est ce que le marqueur montre a partir de la frame T.
type ZoneMarkerState struct {
	// T est la frame ou l etat commence.
	T int `json:"t"`
	// Owner est l equipe qui tient la zone, `null` quand le marqueur n en designe aucune. Pointeur et sans
	// `omitempty` : le camp 0 existe, et « personne » doit se voir.
	Owner *int `json:"owner"`
	// Capturing est l equipe dont la capture est en cours, `null` quand personne ne capture.
	Capturing *int `json:"capturing"`
	// Contested dit que la zone est disputee : le groupe de capture porte l etat `contested`.
	Contested bool `json:"contested"`
}
