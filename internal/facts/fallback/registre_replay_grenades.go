package fallback

// registre_replay_grenades.go — le repli de LA POSITION D UN LANCER DE GRENADE (`replay/grenades.go`, `locateThrowFallback`),
// nomme le 2026-12-09 (reprise 11 du contributeur : un lancer que le film enregistre n est plus ecarte faute de position).
//
// Un lancer est place d abord par la naissance du projectile a portee de son auteur, puis par le biped de cet auteur. Quand ni l un ni
// l autre ne le place, ce repli le pose sur la meilleure source restante et `Grenade.Src` dit laquelle (`biped_nearest` ou
// `projectile_nearest`).
var registreReplayGrenades = []Repli{
	{
		Nom:  NomLancerPlaceAuPlusProcheDuLanceur,
		Fait: "la position d un lancer de grenade que ni la naissance d un projectile ni le biped de son auteur ne placent (`Grenade.X/Y`, `Grenade.Src`)",
		Mecanisme: "l echantillon replique le plus proche du lanceur dans le temps quand le pont nomme le lanceur ; sinon la naissance de " +
			"projectile la plus proche dans le temps parmi celles de la fenetre ; sans l un ni l autre, le lancer reste non place",
		Condition: CondNonResolu,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "grenades.go", Ancre: "func locateThrowFallback("},
		},
		DatePose:     "2026-12-09",
		CibleRetrait: "la position du lancer lue dans le message de lancer lui-meme, au lieu d etre deduite de la naissance du projectile ou du biped",
		CritereRetrait: "le message de lancer porte la position du lanceur et la grammaire la lit : le compte de ce repli est a 0 sur le corpus " +
			"du gate de rejeu, sans lancer place par `biped_nearest` ni `projectile_nearest`",
		CompteurBranche: true,
	},
}
