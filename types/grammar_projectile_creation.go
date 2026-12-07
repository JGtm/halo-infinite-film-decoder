package types

// grammar_projectile_creation.go : LES PROJECTILES CREES, TOUS, lus dans les records de creation des trames delta.
//
// Chaque projectile physique que le jeu cree (archetype `ti=41`) est ecrit comme une entite : son record de creation porte son TYPE (le mot de
// 32 bits de son tag `proj`) et son CREATEUR (l unite qui l a cree). Le canal des projectiles colles ne rend ces deux valeurs que pour les
// projectiles qui se collent (cf. [ProjectileAttachRead]) ; ce canal-ci rend la creation de TOUS, collee ou non, avec la fin de leur vie quand
// le film la donne. Les projectiles des armes a balle et du Calcineur ne sont pas ecrits : une absence ici n est pas « zero tir ».

// ProjectileCreation est la creation d UN projectile : le record NEW d une vie de l archetype projectile, lu jusqu au bout.
type ProjectileCreation struct {
	// TimestampUS : l horodatage du paquet porteur, sur la meme horloge que ProjectileSample.TimestampUS.
	TimestampUS uint64
	// Life : le projectile (slot, generation), la cle de sa ProjectileTrack quand son vol est publie. La cle se reutilise (la generation tient
	// sur deux bits) : TimestampUS et EndUS bornent la vie.
	Life LifeKey
	// Tag est le mot de 32 bits du bloc de proprietes de la creation (l identifiant du tag `proj`, avant le decalage d un bit qui en fait un
	// identifiant global) : le TYPE du projectile. HasTag est faux quand le film n a pas de deserialiseur d etat de creation du projectile.
	Tag    uint32
	HasTag bool
	// Creator : l unite qui a cree le projectile, la reference de categorie 1 de son etat de creation (meme espace de slots que
	// ProjectileAttachRead.Parent). HasCreator est faux quand la porte du film est fermee : le film ne nomme alors personne.
	Creator    LifeKey
	HasCreator bool
	// EndUS : l instant ou la vie finit, la suppression de son slot ou la creation suivante sous ce slot. HasEnd est faux quand le flux ne
	// montre aucune des deux (le film s arrete avant, ou la suppression n est pas lue).
	EndUS  uint64
	HasEnd bool
}

// ProjectileCreationStats sont les denominateurs de la lecture des projectiles crees.
type ProjectileCreationStats struct {
	// Scanned : la marche des trames a ete jouee et son canal clos ; faux = aucune lecture n a eu lieu, ce qui n est pas « zero creation ».
	Scanned bool
	// Frames : les trames delta dont les records ont ete lus ; UnreadFrames : celles dont la liste est annoncee et dont les records restent
	// illisibles ; WideLocations : les listes que la marche n avait pas localisees et que le repli a largeur libre a recuperees.
	Frames, UnreadFrames, WideLocations int
	// Read : les creations rendues (records NEW de projectile parcourus jusqu au bout). Desynced : les records NEW de projectile desalignes
	// avant leur fin, ecartes : rien ne prouve ce qu ils portent.
	Read, Desynced int
	// WithCreator : parmi les creations rendues, celles dont le createur est lu ; NoCreator : les autres. NoTag : celles dont le type n est
	// pas lu. Ended : celles dont la fin de vie est lue.
	WithCreator, NoCreator, NoTag, Ended int
}
