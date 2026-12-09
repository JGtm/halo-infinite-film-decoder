package fallback

// registre_replay_precision.go — LES PARTS ESTIMEES DU BILAN DE PRECISION PAR ARME (`shotStats[].weapons[]`, `replay/bilan_*.go`,
// `replay/touches_regles.go`), nommees le 2026-12-09.
//
// POURQUOI CE SONT DES REPLIS (decision de l utilisateur du 2026-12-09 : une regle qui estime devient caduque le jour ou le film
// se lit mieux, son nom et son compte le disent). Chaque entree est une regle qui ESTIME ce que l API compte la ou le film ne
// l ecrit pas, ou ou le decodeur ne le lit pas encore : sa part est publiee dans `shotsApprox` ou `hitsApprox`, et son declenchement
// se compte par film dans `coverage.fallbacks`. Le critere de retrait de chacune est LA LECTURE qui la rendrait caduque.
//
// UN DECLENCHEMENT EST UNE DECISION : un saut de numerotation donne au Rayon, un trou ou une queue estimes, un message de degat
// compte a un coefficient ajuste, une ligne d arme laissee a ses tirs ecrits, une ligne d un bot. Une ligne que la passe des munitions
// remplace ensuite (le Rayon par son chargeur, le Marteau par sa batterie) garde le compte de la decision d avant : elle a pris effet
// sur le bilan (le saut retire a l arme qui le revelait).

// Les jours ou ces regles ont ete posees, publiees approximatives sans nom : la v1.9.0 du decodeur (Rayon par ses rafales, coefficients
// des touches, Cremateur, tirs ecrits a defaut des projectiles crees, batterie du Marteau, bots), la v1.9.3 (Ghost, Banshee, Chopper) ;
// le jour ou elles sont nommees et ou naissent les regles des tourelles.
const (
	datePrecisionV190      = "2026-12-07"
	datePrecisionV193      = "2026-12-08"
	datePrecisionTourelles = "2026-12-09"
)

// fichiers des sites de ce registre.
const (
	siteBilanTirs       = pkgReplay + "bilan_tirs.go"
	siteBilanEstimes    = pkgReplay + "bilan_vehicules_estimes.go"
	siteBilanCreations  = pkgReplay + "bilan_creations.go"
	retraitSansLecture  = "sans objet tant que le film ne l ecrit pas : le repli est le seul chemin, son compte le dit"
	critereCompteurLu   = "le compteur de tirs du tableau des scores lu a chaque elimination, ou un compteur par arme"
	critereDegatsParAPI = "une lecture par message de ce que l API compte comme touche (la categorie de degat par touche, en cours de lecture)"
)

var registreReplayPrecision = []Repli{
	{
		Nom:  NomTirsDuRayonParSesRafales,
		Fait: "les tirs du Rayon de Sentinelle au bilan (`shotStats[].weapons[]`), quand la passe des munitions ne lit pas son chargeur",
		Mecanisme: "un saut de numerotation qu une rafale publiee du Rayon recouvre lui revient, approximatif, et quitte l arme du tir " +
			"ecrit qui le revele ; le chargeur lu remplace ensuite la ligne du Rayon par ses baisses (exactes)",
		// Le Rayon n ecrit aucun tir (mesure de la v1.9.0) ; son chargeur, quand le canal des munitions est garde, donne le compte exact.
		Condition:       CondFilmMuet,
		Ordre:           OrdreApresLecture,
		Sites:           []Site{{Fichier: siteBilanTirs, Ancre: "c.replis.Declenche(fallback.NomTirsDuRayonParSesRafales)"}},
		DatePose:        datePrecisionV190,
		CibleRetrait:    "la lecture du chargeur du Rayon a chaque instant de tir, qui dirait les coups sans passer par la numerotation",
		CritereRetrait:  "un tir du Rayon ecrit par le film, ou le chargeur lu pour tous les joueurs qui le tiennent sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomToursDuVehiculeALaCadence,
		Fait: "les tours de 256 tirs que la numerotation perd pendant les rafales du Ghost, de la Banshee et du Chopper",
		Mecanisme: "pour un trou de numerotation a rafale que la part lue sur le compteur ne couvre pas, 256 x l arrondi de (cadence " +
			"du tag x duree des rafales - saut de numero) / 256",
		Condition:       CondFilmMuet,
		Ordre:           OrdreApresLecture,
		Sites:           []Site{{Fichier: siteBilanEstimes, Ancre: "c.replis.Declenche(fallback.NomToursDuVehiculeALaCadence)"}},
		DatePose:        datePrecisionV193,
		CibleRetrait:    retraitSansLecture,
		CritereRetrait:  critereCompteurLu + " : chaque trou couvert par une lecture, et le compte de ce repli a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:             NomQueueDuVehiculeALaCadence,
		Fait:            "les tirs du Ghost, de la Banshee et du Chopper apres le dernier tir ecrit du joueur, jusqu a la fin du match",
		Mecanisme:       "cadence du tag x duree des rafales, arrondi",
		Condition:       CondFilmMuet,
		Ordre:           OrdreApresLecture,
		Sites:           []Site{{Fichier: siteBilanEstimes, Ancre: "c.replis.Declenche(fallback.NomQueueDuVehiculeALaCadence)"}},
		DatePose:        datePrecisionV193,
		CibleRetrait:    retraitSansLecture,
		CritereRetrait:  "le compteur de tirs de fin de match lu dans le film (ecriture du tableau des scores apres le dernier tir ecrit)",
		CompteurBranche: true,
	},
	{
		Nom:  NomToursDeLaTourelleAuModeleDuTag,
		Fait: "les tirs des tourelles du Warthog, du Wasp et du Wraith dans un trou de numerotation que la part lue ne couvre pas",
		Mecanisme: "les tours que le modele de la numerotation (cadence du tag, montee et retombee, periode au tic de 1/60 s) choisit, " +
			"plus l ecart au modele nominal, seulement si le saut de numero s accorde au modele a 6 % ou 4 tirs pres, modulo 256",
		Condition:       CondFilmMuet,
		Ordre:           OrdreApresLecture,
		Sites:           []Site{{Fichier: siteBilanEstimes, Ancre: "c.replis.Declenche(fallback.NomToursDeLaTourelleAuModeleDuTag)"}},
		DatePose:        datePrecisionTourelles,
		CibleRetrait:    retraitSansLecture,
		CritereRetrait:  critereCompteurLu + ", ou les instants de chaque coup de la tourelle lus dans le film",
		CompteurBranche: true,
	},
	{
		Nom:             NomQueueDeLaTourelleAuModeleDuTag,
		Fait:            "les tirs des tourelles du Warthog, du Wasp et du Wraith apres le dernier tir ecrit du joueur, jusqu a la fin du match",
		Mecanisme:       "le modele nominal du tag (montee et retombee du regime, sans arrondi au tic) sur la duree des rafales, arrondi, sans garde",
		Condition:       CondFilmMuet,
		Ordre:           OrdreApresLecture,
		Sites:           []Site{{Fichier: siteBilanEstimes, Ancre: "c.replis.Declenche(fallback.NomQueueDeLaTourelleAuModeleDuTag)"}},
		DatePose:        datePrecisionTourelles,
		CibleRetrait:    retraitSansLecture,
		CritereRetrait:  "le compteur de tirs de fin de match lu dans le film, ou un match d essai qui finit gachette tenue et mesure la queue",
		CompteurBranche: true,
	},
	{
		Nom:  NomToucheParCoefficientAjuste,
		Fait: "la valeur d un message de degat au compte des touches (`hits`, `hitsApprox`)",
		Mecanisme: "un coefficient ajuste de la mesure du 2026-12-06 : celui du groupe d effets dans les modes a armes aleatoires quand il " +
			"differe de la physique, ou celui de la categorie de cible pour un coup direct sur un objet ou un vehicule",
		Condition:       CondFilmMuet,
		Ordre:           OrdreSansLecture,
		Sites:           []Site{{Fichier: pkgReplay + "touches_regles.go", Ancre: "c.in.replis.Declenche(fallback.NomToucheParCoefficientAjuste)"}},
		DatePose:        datePrecisionV190,
		CibleRetrait:    critereDegatsParAPI,
		CritereRetrait:  "chaque groupe et chaque categorie de cible ramenes a un coefficient physique (statut `physique` dans `regles.tsv`) par cette lecture",
		CompteurBranche: true,
	},
	{
		Nom:             NomTouchesDuCremateurParSesSecondaires,
		Fait:            "les touches du Cremateur de Fiesta en plus de sa zone",
		Mecanisme:       "un coefficient ajuste (`cremateur_secondaire_fiesta`) par projectile secondaire cree, dans les modes a armes aleatoires",
		Condition:       CondFilmMuet,
		Ordre:           OrdreSansLecture,
		Sites:           []Site{{Fichier: siteBilanCreations, Ancre: "c.replis.Declenche(fallback.NomTouchesDuCremateurParSesSecondaires)"}},
		DatePose:        datePrecisionV190,
		CibleRetrait:    critereDegatsParAPI,
		CritereRetrait:  "les touches des secondaires du Cremateur lues message par message, le coefficient retire de `regles.tsv`",
		CompteurBranche: true,
	},
	{
		Nom:  NomTirsEcritsADefautDesProjectilesCrees,
		Fait: "les tirs du Cremateur, du Dechiqueteur, du Marteau et du Pistolet a plasma, qui se comptent par leurs projectiles crees",
		Mecanisme: "les tirs ecrits de l arme restent son compte, approximatifs, quand la couche des creations de projectile n est pas lue, " +
			"ou qu aucune creation n est lue alors que des tirs sont ecrits",
		Condition: CondSectionAbsente,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: siteBilanCreations, Ancre: "func (c creationsDuFilm) remplacer("},
			{Fichier: siteBilanCreations, Ancre: "func (c creationsDuFilm) completerLePlasma("},
		},
		DatePose:        datePrecisionV190,
		CibleRetrait:    "la couche des creations de projectile lue sur tous les films",
		CritereRetrait:  "coverage des creations de projectile `scanned` vrai et le compte de ce repli a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomTirsDuMarteauParSaBatterie,
		Fait: "les tirs du Marteau antigravite quand la couche des creations de projectile n est pas lue",
		Mecanisme: "les coups lus sur la batterie (une baisse de 10 %) fois les tirs que l API compte pour un coup (21), en remplacement de " +
			"la ligne du Marteau, approximatifs",
		Condition:       CondSectionAbsente,
		Ordre:           OrdreApresLecture,
		Sites:           []Site{{Fichier: pkgReplay + "bilan_munitions.go", Ancre: "replis.Declenche(fallback.NomTirsDuMarteauParSaBatterie)"}},
		DatePose:        datePrecisionV190,
		CibleRetrait:    "la couche des creations de projectile lue sur tous les films (les secondaires du Marteau se comptent alors un par un)",
		CritereRetrait:  "le compte de ce repli a 0 sur le corpus du gate de rejeu",
		CompteurBranche: true,
	},
	{
		Nom:  NomBilanDuBotApproximatifEnEntier,
		Fait: "le bilan d un bot (`shotStats[]` sans xuid)",
		Mecanisme: "le tireur se resout par l index de joueur que le roster donne au bot (aucune piste nommee) ; tout le compte de chaque " +
			"ligne d arme est publie approximatif",
		Condition:       CondLectureNonPortee,
		Ordre:           OrdreSansLecture,
		Sites:           []Site{{Fichier: siteBilanTirs, Ancre: "replis.Declenche(fallback.NomBilanDuBotApproximatifEnEntier)"}},
		DatePose:        datePrecisionV190,
		CibleRetrait:    "les pistes des bots nommees par leur unite, qui donneraient au bot les regles des humains (rafales, compteur)",
		CritereRetrait:  "le bilan d un bot tenu par les memes regles que celui d un humain, mesure contre l API sur les matchs a bots",
		CompteurBranche: true,
	},
}
