package fallback

// Le site et la date que partagent les replis de ce registre.
const (
	ancreReplisDesTirs = "func declarerLesReplisDesTirs("
	datePoseDesTirs    = "2026-12-10"
)

// registre_replay_tirs.go — les replis du TIREUR et de LA VISEE D UN TIR publies au rejeu
// (`replay/tirs_par_place.go`, `replay/shots_visee.go`).
//
// LA LECTURE QUE CE REPLI REMPLACE QUAND ELLE MANQUE. La direction d un tir est la visee i21 de son
// tireur, la derniere lecture du slot au plus tard a l instant du tir, dans la meme vie. Le champ de
// visee du record de tir 36 ne sert qu a defaut : il n est ecrit que sous les deux drapeaux nuls qui
// le precedent, et la ou il l est il rend la visee i21 du meme paquet a moins d un degre.
var registreReplayTirs = []Repli{
	{
		Nom:  NomViseeDuTirLueDansLeRecord,
		Fait: "la direction d un tir publiee au rejeu (`Shot.H`, `Shot.P`)",
		Mecanisme: "le champ de visee du record de tir 36 (grammar.FireEvent.Aim, lu sous ses deux drapeaux " +
			"nuls) sert de direction quand le slot tireur n a aucune lecture i21, avec ou sans position, au " +
			"plus tard a l instant du tir et a moins de 5 s",
		// LA LECTURE QUI MANQUE est la visee i21 du tireur : un slot qui n en replique aucune dans la
		// vie du tir, ou un occupant de vehicule sur un film ou les visees sans position ne sont pas
		// lues (le balayage ne tourne que sur un film a vehicules).
		Condition: CondLectureNonPortee,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "shots_visee.go", Ancre: "func (v *viseurDesTirs) viser("},
		},
		DatePose:     "2026-11-13",
		CibleRetrait: "sans objet pour l instant : le repli ne couvre que les tirs dont le tireur ne replique aucune visee i21 tenable",
		CritereRetrait: "coverage.shots.aim.record mesure a 0 sur le parc complet une fois recuit : alors le repli " +
			"n est plus jamais le chemin d un tir",
		CompteurBranche: true,
	},
	{
		Nom:  NomTireurParLeSiegeDeLaPlace,
		Fait: "le joueur qui tient la place de controle d un tir ou d une rafale (`FireEvent.FilmIndex`, `ContinuousFireBurst.PlayerIndex`)",
		Mecanisme: "le siege du roster (l entree unique dont un intervalle de presence tenu a la place " +
			"couvre l instant, `tireursParPlace.occupant`) rend le tireur quand la lecture des places " +
			"dans les tirs ne tient la place a personne a cet instant ; a defaut d occupant unique, la " +
			"place elle-meme, comme avant la lecture des places ; le repli ne compte que les tirs et rafales dont le tireur " +
			"est effectivement rendu par le siege : un tir sans tenant garde l index du record, hors repli",
		// LA LECTURE QUI TOURNE ET NE TRANCHE PAS : les tirs dont l unite nomme un occupant lient la
		// place a un joueur ; une frame hors des tenues que ces liaisons bornent n est tenue par
		// personne (place jamais liee, ecart que deux presences se disputent, film dont l index de
		// tireur n est pas la place).
		Condition: CondNonResolu,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "tirs_par_place.go", Ancre: "horloge.fb.DeclencheN(fallback.NomTireurParLeSiegeDeLaPlace, parLeSiege)"},
			{Fichier: pkgReplay + "fire_bursts.go", Ancre: "clock.fb.Declenche(fallback.NomTireurParLeSiegeDeLaPlace)"},
		},
		DatePose:     "2026-11-23",
		CibleRetrait: "la pose des sieges du roster par les liaisons lues dans les tirs, qui rendrait la lecture des places et le siege identiques",
		CritereRetrait: "coverage.controlPlaces.shotsBySeat, shotsUnheld, burstsBySeat et burstsUnheld a 0 sur le corpus du " +
			"gate de rejeu, hors les films dont l index de tireur n est pas la place (un temoin par build)",
		CompteurBranche: true,
	},
	{
		Nom:  NomPositionDuTirTenueParLImmobilite,
		Fait: "la position d un tir (`Shot.X`, `Shot.Y`, `Shot.Pos` = `held`) quand aucun echantillon du tireur n est a moins de 120 ms",
		Mecanisme: "les deux echantillons de position qui encadrent le tir portent les memes quanta : le tireur n a pas bouge entre " +
			"eux, la position tenue est celle du tir",
		// Un bipede n ecrit sa position que lorsqu elle change : un tireur immobile n en ecrit aucune.
		Condition: CondFilmMuet,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "shots_replis.go", Ancre: ancreReplisDesTirs},
			{Fichier: pkgReplay + "shots.go", Ancre: "func (s slotTrack) poseeAvecSource("},
		},
		DatePose:        datePoseDesTirs,
		CibleRetrait:    "la lecture de la position du tireur a l instant du tir, que le film n ecrit pas pour un joueur immobile",
		CritereRetrait:  "coverage.shots.position.held mesure a 0 sur le corpus du gate de rejeu : alors aucun tir n est pose sur une position tenue",
		CompteurBranche: true,
	},
	{
		Nom:  NomPositionDuTirInterpoleeDansLaVie,
		Fait: "la position d un tir (`Shot.X`, `Shot.Y`, `Shot.Pos` = `interp`) que ni un echantillon proche ni une position tenue ne donnent",
		Mecanisme: "interpolation lineaire entre les deux echantillons du tireur qui encadrent le tir, dans la meme vie (jamais a travers " +
			"une mort ou une reapparition)",
		Condition: CondFilmMuet,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "shots_replis.go", Ancre: ancreReplisDesTirs},
			{Fichier: pkgReplay + "shots_remplissage.go", Ancre: "func entreLesEchantillons("},
		},
		DatePose:        datePoseDesTirs,
		CibleRetrait:    "la lecture de la position du tireur a l instant du tir",
		CritereRetrait:  "coverage.shots.position.interp mesure a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomPositionDuTirSurLEchantillonVoisin,
		Fait: "la position d un tir (`Shot.X`, `Shot.Y`, `Shot.Pos` = `nearest`) hors de toute vie de son tireur",
		Mecanisme: "l echantillon le plus proche de la vie d avant (si elle ne finit pas sur une mort) ou de la vie d apres, ou l echantillon " +
			"voisin quand un seul cote de la vie existe",
		Condition: CondFilmMuet,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "shots_replis.go", Ancre: ancreReplisDesTirs},
			{Fichier: pkgReplay + "shots_remplissage.go", Ancre: "func (r *remplissage) dansUneVie("},
		},
		DatePose:        datePoseDesTirs,
		CibleRetrait:    "la lecture de la position du tireur a l instant du tir",
		CritereRetrait:  "coverage.shots.position.nearest mesure a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:       NomPositionDuTirALaDerniereConnue,
		Fait:      "la position d un tir (`Shot.X`, `Shot.Y`, `Shot.Pos` = `last`) quand aucun slot du tireur ne peut le porter",
		Mecanisme: "la derniere position connue du joueur, de n importe quelle vie, au plus tard au tir (a defaut sa premiere apres)",
		Condition: CondFilmMuet,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "shots_replis.go", Ancre: ancreReplisDesTirs},
			{Fichier: pkgReplay + "shots_remplissage.go", Ancre: "func (r *remplissage) derniereConnue("},
		},
		DatePose:        datePoseDesTirs,
		CibleRetrait:    "la lecture de la position du tireur a l instant du tir",
		CritereRetrait:  "coverage.shots.position.last mesure a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomTirAmbiguAttribueAuSlotLePlusProche,
		Fait: "le slot d un tir dont le tireur a deux slots capables de le porter (`Shot.Slot`, `coverage.shots.position.ambiguous`)",
		Mecanisme: "le slot du meme joueur dont l echantillon est le plus proche dans le temps, a egalite le plus petit slot ; compte une fois " +
			"par tir publie",
		// La lecture a tourne : deux slots du meme joueur repliquent a cet instant (defaut de pont), aucun ne tranche.
		Condition: CondNonResolu,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "shots_replis.go", Ancre: ancreReplisDesTirs},
			{Fichier: pkgReplay + "shots.go", Ancre: "func slotLePlusProche("},
		},
		DatePose:        datePoseDesTirs,
		CibleRetrait:    "un pont slot -> joueur qui ne laisse jamais deux slots du meme joueur a un meme instant",
		CritereRetrait:  "coverage.shots.position.ambiguous mesure a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomViseeDuTirALaDerniereLectureDuSlot,
		Fait: "la direction d un tir publiee au rejeu (`Shot.H`, `Shot.P`, `coverage.shots.aim.lastKnown`) quand le slot n a aucune lecture i21 recente",
		Mecanisme: "la derniere lecture de visee du slot au plus tard au tir, quel que soit son age, a defaut la premiere apres, quand le " +
			"record de tir ne porte pas non plus de visee",
		Condition: CondFilmMuet,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "shots_replis.go", Ancre: ancreReplisDesTirs},
			{Fichier: pkgReplay + "shots_visee.go", Ancre: "func (v *viseurDesTirs) derniereConnue("},
		},
		DatePose:        datePoseDesTirs,
		CibleRetrait:    "la lecture de la visee du tireur a l instant du tir",
		CritereRetrait:  "coverage.shots.aim.lastKnown mesure a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomTirDuProjectileParLeDepart,
		Fait: "le tir qui a lance un projectile quand des tirs de deux armes ou de deux tireurs le peuvent (`Projectile.Shot`)",
		Mecanisme: "le depart du projectile (du premier echantillon au quatrieme) ecarte les tirs dont la vitesse du canon " +
			"(catalogue du titre) est hors d un rapport de 0,35 a 2 ou dont la visee est a plus de 20 degres ; le lien " +
			"n est pose que si les restants sont d une seule arme et d un seul tireur, l un d eux confirme sur les deux mesures",
		// Le film n ecrit aucune reference entre le projectile et le message de tir : la coincidence d instant et de
		// lieu a tourne et ne tranche pas.
		Condition: CondNonResolu,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "projectiles_depart.go", Ancre: "func departagerParLeDepart("},
		},
		DatePose:        "2026-12-29",
		CibleRetrait:    "la lecture d une reference du projectile a son tir ou a son tireur dans le film",
		CritereRetrait:  "coverage.projectiles.shotResolved mesure a 0 sur le corpus du gate de rejeu : alors aucun lien ne depend du depart",
		CompteurBranche: true,
	},
	{
		Nom:  NomLienDuTirRefuseParLaVisee,
		Fait: "l absence de lien entre un projectile et le seul tir qui coincide avec sa naissance (`Projectile.Shot`)",
		Mecanisme: "createur non lu : le lien est refuse quand chaque tir candidat a une visee lue a plus de 105 degres du depart du " +
			"projectile ; visee absente, tir embarque ou depart non lu : lien pose",
		// La coincidence d instant et de lieu a tourne et designe un tir que la visee contredit.
		Condition: CondNonResolu,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "projectiles_depart.go", Ancre: "func viseeContredit("},
		},
		DatePose:        "2026-12-29",
		CibleRetrait:    "la lecture du createur sur les builds et les vols ou elle manque",
		CritereRetrait:  "coverage.projectiles.shotRejectedByAim mesure a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomProjectileSansTirParSonType,
		Fait: "l absence de lien pour un projectile d un type qu aucun tir ne lance (`Projectile.Shot`)",
		Mecanisme: "le type 572976be, lu a la creation du projectile, n est jamais lie a un tir : mesure sur 63 films, " +
			"aucun de ses departs ne suit la visee d un tir de son createur",
		// Le film ecrit le type ; ce qu il designe n est pas identifie.
		Condition: CondLectureNonPortee,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "projectiles_createur.go", Ancre: "const tagProjectileHorsTir"},
		},
		DatePose:        "2026-12-29",
		CibleRetrait:    "l identification du type dans les fichiers du jeu, qui dira ce qui le lance",
		CritereRetrait:  "coverage.projectiles.shotRejectedByType mesure a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
}
