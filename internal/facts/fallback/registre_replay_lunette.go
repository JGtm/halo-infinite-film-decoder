package fallback

// registre_replay_lunette.go — les fins de lunette DEDUITES de la regle du jeu (`replay/zoom_causes.go`), que le film
// n ecrit pas. La sortie ecrite, la mort et la naissance suivante sont lues d abord.

const datePoseDeLaLunette = "2026-12-29"

var registreReplayLunette = []Repli{
	{
		Nom:  NomLunetteSortieAuCoup,
		Fait: "la fin d une periode de lunette (`Point.S`) a l instant d un coup recu",
		Mecanisme: "un message de degat qui retire quelque chose au porteur, hors le degat continu du Disrupteur, sort de la " +
			"lunette quand l arme en main porte le reglage du jeu (table `weaponcanon`) ; arme non nommee : seulement si " +
			"l entree suivante prouve la sortie. Ecarte par toute sortie ecrite avant l entree suivante",
		Condition: CondFilmMuet,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "zoom_causes.go", Ancre: "func scopeCutsOf("},
			{Fichier: pkgReplay + "zoom_state.go", Ancre: "opt.Fallbacks.DeclencheN(fallback.NomLunetteSortieAuCoup, cov.ByHit)"},
		},
		DatePose:        datePoseDeLaLunette,
		CibleRetrait:    "une sortie de lunette ecrite par le film au coup, que l on n a pas trouvee",
		CritereRetrait:  "coverage.scope.byHit a 0 sur le parc : alors toute sortie au coup est lue",
		CompteurBranche: true,
	},
	{
		Nom:  NomLunetteSortieAuChangementDArme,
		Fait: "la fin d une periode de lunette (`Point.S`) quand l arme en main change",
		Mecanisme: "la place en main change (jeu d armes desire) ou recoit une autre arme (changement d arme portee) : la " +
			"lunette finit. Ecarte par toute sortie ecrite avant l entree suivante",
		Condition: CondFilmMuet,
		Ordre:     OrdreApresLecture,
		Sites: []Site{
			{Fichier: pkgReplay + "zoom_causes.go", Ancre: "func scopeCutsOf("},
			{Fichier: pkgReplay + "zoom_state.go", Ancre: "opt.Fallbacks.DeclencheN(fallback.NomLunetteSortieAuChangementDArme, cov.ByWeaponChange)"},
		},
		DatePose:        datePoseDeLaLunette,
		CibleRetrait:    "une sortie de lunette ecrite par le film au changement d arme, que l on n a pas trouvee",
		CritereRetrait:  "coverage.scope.byWeaponChange a 0 sur le parc",
		CompteurBranche: true,
	},
}
