package types

// grammar_object_creation.go : LA CREATION DES OBJETS DU MONDE ET LEUR TYPE, lus dans les records de creation des trames delta.
//
// Le record de creation (NEW) d un objet du monde dont l etat par defaut porte le bloc de proprietes multijoueur (equipement, arme au sol, vehicule
// et les autres archetypes d objet) ecrit le mot de 32 bits de ce bloc : l identifiant du tag de l objet, son TYPE. Le canal rend, par creation,
// l archetype et ce mot. Un objet deja present a la premiere image-cle n a pas de record de creation dans les trames : il n a pas de ligne ici, et
// une absence n est pas « objet sans type ».

// ObjectCreation est la creation d UN objet du monde : le record NEW d une vie, lu jusqu au bout.
type ObjectCreation struct {
	// TimestampUS : l horodatage du paquet porteur, sur la meme horloge que ProjectileCreation.TimestampUS.
	TimestampUS uint64
	// Life : l objet (slot, generation), meme espace de slots que l unite blessee d un message de degat. La cle se reutilise (la generation tient
	// sur deux bits) : TimestampUS la date.
	Life LifeKey
	// Archetype est l index d archetype du record (le rang de la table des composants du film).
	Archetype uint32
	// Tag est le mot de 32 bits du bloc de proprietes multijoueur de la creation (le TYPE de l objet). HasTag est faux quand le bloc n est pas lu.
	Tag    uint32
	HasTag bool
	// FromKeyframe : la creation est celle d une image-cle (l objet y figure sans record de creation dans les trames), a l instant de la premiere image-cle
	// qui montre la cle avec ce mot ; faux : celle d un record NEW des trames.
	FromKeyframe bool
}

// ObjectCreationStats sont les denominateurs de la lecture des objets crees.
type ObjectCreationStats struct {
	// Scanned : la marche des trames a ete jouee et son canal clos ; faux = aucune lecture n a eu lieu, ce qui n est pas « zero creation ».
	Scanned bool
	// Frames : les trames delta dont les records ont ete lus ; UnreadFrames : celles dont la liste est annoncee et dont les records restent
	// illisibles ; WideLocations : les listes que le repli a largeur libre a recuperees.
	Frames, UnreadFrames, WideLocations int
	// Read : les creations rendues. Desynced : les records NEW des archetypes suivis, desalignes avant leur fin, ecartes. NoTag : parmi les
	// creations rendues, celles dont le type n est pas lu.
	Read, Desynced, NoTag int
	// KeyframeRead : les creations d image-cle lues (cle ou mot nouveaux pour les images-cles), avant le retrait de celles qu une creation des trames
	// precede.
	KeyframeRead int
}
