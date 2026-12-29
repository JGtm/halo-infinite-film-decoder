package profile

// ecriture.go — CE QUE L ECRIVAIN D UN BUILD ECRIT ET QUE LE FLUX NE DIT PAS, LA OU C EST PROUVE.
//
// Dix dispositions de la grammaire ne se lisent ni dans l executable lu (HI_1_13_0) ni dans le flux :
// elles se mesurent sur des films, et la mesure dit sur quels builds elles valent. Une disposition mesuree
// sur un build ne vaut pas pour un autre : un ecrivain plus ancien a ecrit autre chose, et la lire sous la
// grammaire d un autre build lit des bits a un mauvais alignement sans que rien ne le signale. Chaque champ de
// [EcritureDuBuild] est donc pose sur les builds ou une ligne de [tableProfilEcriture] l etablit, et a sa valeur zero
// partout ailleurs : un build absent de la table, un build vide (film sans section d identification), un
// build futur. La lecture s arrete alors la ou elle ne sait plus, ou garde la lecture qui ferme les paquets.

// EcritureDuBuild est ce que l ecrivain d un build ecrit et que le flux ne dit pas.
type EcritureDuBuild struct {
	// ChargesDeVueAMesurees : les charges des genres 12 (`biped_melee_clang`), 14 (`PlayEffectOnObject`) et 106
	// (`ObjectCollisionDamage`) de la vue A se lisent sous leur disposition mesuree
	// (`grammar/vue_a_charges_mesurees.go`). Faux : la vue A s arrete sur le message d un de ces genres.
	ChargesDeVueAMesurees bool
	// CreationParPorte : un record NEW ne lit sa liste de composants que sous une porte a 1, et ne lit pas de
	// porte pour un archetype dont le masque de creation est vide (`grammar/traverse.go`). Faux : la porte et
	// le masque se lisent toujours.
	CreationParPorte bool
	// ProprieteGereeComplete : l etat de creation d un record NEW de l archetype 13 (`managed-object-property-name`)
	// porte la charge de chacune de ses etiquettes, comme celui d une image-cle
	// (`grammar/default_state_ti13_neuf.go`). Faux : il n en lit que les etiquettes.
	ProprieteGereeComplete bool
	// Les quatre charges courtes de la vue A : genre 13 (`motor_system_interruption`), 27 (`controlToggleResponse`), 93
	// (`activate_spartan_ability`, charge inhibee seule) et 117 (`EquipmentTranslocatorTeleportEffects`). Chacune est ouverte la
	// ou la fermeture au bit est prouvee : toutes les occurrences lues sur le build sont dans une trame fermee, et elles sont au
	// moins cinq. Faux : la vue A s arrete sur le message de ce genre, arret compte.
	InterruptionDuMoteurLue         bool
	BasculeDeControleLue            bool
	ActivationDeCapaciteLue         bool
	TeleportationDuTranslocateurLue bool
	// TirSansNumero : la tete du message de tir de la vue A (genre 36) n ecrit pas les huit bits du numero de tir du joueur
	// (`grammar/fire_events.go`). Faux : ils se lisent.
	TirSansNumero bool
	// TirSansGenreDeCoup : le message de tir de la vue A (genre 36) n ecrit pas les trois bits du genre de coup de
	// chaque composante presente (`grammar/vue_a_charges_tir.go`). Le champ est entre dans le message sans que la version du
	// genre change : la table des versions du film ne le dit pas. Faux : les trois bits se lisent.
	TirSansGenreDeCoup bool
	// Numerotation : la correspondance entre les genres de message de la vue A que ce build numerote et ceux du jeu.
	Numerotation NumerotationDesGenres
}

// NumerotationDesGenres est la correspondance entre le numero d un genre de message chez l ecrivain d un build et
// le genre du jeu lu (HI_1_13_0) qu il designe. Des genres ont ete ajoutes au milieu de la table apres les plus
// anciens builds : a partir de Reprise, le genre du jeu est le numero du film plus Ecart. Les numeros de Fixes a
// Reprise - 1 sont de part et d autre du point d insertion, que rien ne place : ils ne designent aucun genre etabli.
// La valeur zero est la numerotation du jeu.
type NumerotationDesGenres struct{ Fixes, Reprise, Ecart uint8 }

// GenreDuJeu rend le genre du jeu que le numero `genre` d un film designe ; faux quand rien ne l etablit.
func (n NumerotationDesGenres) GenreDuJeu(genre int) (int, bool) {
	switch {
	case genre < int(n.Fixes) || n == (NumerotationDesGenres{}):
		return genre, true
	case genre < int(n.Reprise):
		return genre, false
	}
	return genre + int(n.Ecart), true
}

// NumeroDuFilm rend le numero que le genre du jeu `genre` porte dans le film : l inverse de [NumerotationDesGenres.GenreDuJeu]
// pour un genre que la correspondance etablit.
func (n NumerotationDesGenres) NumeroDuFilm(genre int) int {
	if genre < int(n.Fixes) || n == (NumerotationDesGenres{}) {
		return genre
	}
	return genre - int(n.Ecart)
}

// Les champs de la table du profil que ce fichier pose, et la date de leur mesure.
const (
	champChargesDeVueA      = "VueA.ChargesMesurees"
	champCreationParPorte   = "Creation.ParPorte"
	champProprieteGeree     = "Creation.ProprieteGereeComplete"
	champInterruption       = "VueA.InterruptionDuMoteur"
	champBascule            = "VueA.BasculeDeControle"
	champCapacite           = "VueA.ActivationDeCapacite"
	champTeleportation      = "VueA.TeleportationDuTranslocateur"
	champTirSansNumero      = "VueA.TirSansNumero"
	champTirSansGenre       = "VueA.TirSansGenreDeCoup"
	champNumerotation       = "VueA.NumerotationDesGenres"
	dateEcritureMesuree     = "2026-11-12"
	dateInterruptionMesuree = "2026-11-24"
	dateTeleportation1110   = "2026-11-29"
	dateFilmsAnciens        = "2026-12-29"
	valeurEcritureVraie     = "vrai"
)

// EcritureDuBuildPour rend ce que l ecrivain du build `build` ecrit, ou la valeur zero pour un build que la
// mesure n etablit pas. Les trois premiers champs valent ensemble a partir de HI_1_11_0 ; les autres, et les charges mesurees
// des builds HI_1_8_0 a HI_1_10_0, build par build ; les preuves sont dans [tableProfilEcriture], une ligne par build et par champ.
func EcritureDuBuildPour(build string) EcritureDuBuild {
	base := EcritureDuBuild{ChargesDeVueAMesurees: true, CreationParPorte: true, ProprieteGereeComplete: true}
	switch build {
	case buildHI141:
		return EcritureDuBuild{TirSansNumero: true, TirSansGenreDeCoup: true, Numerotation: NumerotationDesGenres{Fixes: 49, Reprise: 58, Ecart: 2}}
	case buildHI151:
		return EcritureDuBuild{TirSansNumero: true, TirSansGenreDeCoup: true, Numerotation: NumerotationDesGenres{Fixes: 49, Reprise: 59, Ecart: 1}}
	case buildHI180, buildHI190:
		return EcritureDuBuild{ChargesDeVueAMesurees: true, TirSansGenreDeCoup: true}
	case buildHI1100:
		return EcritureDuBuild{ChargesDeVueAMesurees: true, TirSansGenreDeCoup: true, InterruptionDuMoteurLue: true,
			BasculeDeControleLue: true, ActivationDeCapaciteLue: true, TeleportationDuTranslocateurLue: true}
	case buildHI1110:
		base.InterruptionDuMoteurLue, base.BasculeDeControleLue = true, true
		base.ActivationDeCapaciteLue, base.TeleportationDuTranslocateurLue = true, true
		return base
	case buildHI1120:
		base.ActivationDeCapaciteLue, base.TeleportationDuTranslocateurLue = true, true
		return base
	case buildHI1131:
		base.BasculeDeControleLue, base.ActivationDeCapaciteLue, base.TeleportationDuTranslocateurLue = true, true, true
		return base
	}
	return EcritureDuBuild{}
}

// tableProfilEcriture : les lignes de [EcritureDuBuildPour], une par build et par champ. Un build absent de
// cette table n a aucune de ces dispositions.
//
//nolint:funlen // une table de donnees : la decouper masquerait la lecture ligne a ligne
func tableProfilEcriture() []LigneProfil {
	return []LigneProfil{
		{
			Cle: cleBuildHI1131, Champ: champChargesDeVueA, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "86 paquets dont la vue A est lue au-dela d un message de genre 12, 14 ou 106, fermes au bit 86 " +
				"sur 86 (53 films) ; fin de vue A egale au debut de vue B du decodeur tiers sur 4 paquets sur 4",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1120, Champ: champChargesDeVueA, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "99 paquets a charge mesuree fermes au bit 99 sur 99 (96 films) ; fin de vue A egale au debut " +
				"de vue B du decodeur tiers sur 10 paquets sur 10 de cinq films",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champChargesDeVueA, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "56 paquets a charge mesuree fermes au bit 56 sur 56 (38 films) ; fin de vue A egale au debut " +
				"de vue B du decodeur tiers sur 5 paquets sur 5 d un film",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1100, Champ: champChargesDeVueA, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "89 messages de genre 12, 14 ou 106 lus sur les films du corpus de ce build, les 89 dans une trame fermee au bit, une fois les tirs lus sans le genre de coup que le build n ecrit pas ([EcritureDuBuild.TirSansGenreDeCoup])",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI190, Champ: champChargesDeVueA, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "14 messages de genre 12, 14 ou 106 sur trois films, les 14 dans une trame fermee au bit, une fois les tirs lus sans le genre de coup",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI180, Champ: champChargesDeVueA, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "29 messages de genre 12, 14 ou 106 sur 13 films, les 29 dans une trame fermee au bit, une fois les tirs lus sans le genre de coup",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI1110, Champ: champInterruption, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "20 messages de genre 13 lus sur 47 films de ce build (carte du catalogue), les 20 dans une trame fermee au bit. Ouvert la ou la fermeture au bit est prouvee : sur HI_1_12_0 (aucun message), HI_1_13_0 (un seul, non lu), HI_1_9_0 et HI_1_8_0 (aucun message) rien ne l etablit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champBascule, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "48 messages de genre 27 sur 47 films, les 48 dans une trame fermee au bit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1100, Champ: champBascule, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "21 messages de genre 27 sur les films du corpus de ce build, les 21 dans une trame fermee au bit. HI_1_8_0 (56 sur 85) : abstention",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI1131, Champ: champBascule, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "28 messages de genre 27 sur 813 films, les 28 dans une trame fermee au bit. HI_1_12_0 (deux messages) : abstention, moins de cinq",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champCapacite, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "15 messages de genre 93 lus (charge inhibee) sur 47 films, les 15 dans une trame fermee au bit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1120, Champ: champCapacite, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "14 messages de genre 93 lus (charge inhibee) sur 97 films, les 14 dans une trame fermee au bit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1131, Champ: champCapacite, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "52 messages de genre 93 lus (charge inhibee) sur 813 films, les 52 dans une trame fermee au bit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champTeleportation, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "charge fermee, 37 trames des 57 films du build s arretent, sur 12 films, les 45 autres n en arretent aucune ; charge ouverte, les 37 se ferment au bit et aucune trame de ces 12 films ne reste arretee : au moins 37 messages de genre 117, tous dans une trame fermee. La trame non fermee de la mesure precedente (36 sur 37) ne se reproduit pas. Deux Grandes batailles Slayer passent a la lecture complete, somme des actions egale au score de l API pour 26 joueurs sur 26 et 24 sur 24",
			Date:   dateTeleportation1110,
		},
		{
			Cle: cleBuildHI1120, Champ: champTeleportation, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "54 messages de genre 117 sur 97 films, les 54 dans une trame fermee au bit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1131, Champ: champTeleportation, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "160 messages de genre 117 sur 813 films, les 160 dans une trame fermee au bit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1131, Champ: champCreationParPorte, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "chaine des records egale a celle du decodeur tiers sur 43 512 paquets sur 43 513 d un film ; " +
				"paquets fermes 99,955 % -> 99,985 % sur 53 films, aucune perte",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1120, Champ: champCreationParPorte, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "chaine des records egale a celle du decodeur tiers sur 100 % des paquets de cinq films ; paquets " +
				"fermes 99,917 % -> 99,942 % sur 96 films, une perte qui est une fermeture fausse (debut de vue B " +
				"different de celui du decodeur tiers)",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champCreationParPorte, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "chaine des records plus proche de celle du decodeur tiers que sous la lecture precedente sur cinq " +
				"films sur cinq ; paquets fermes 99,498 % -> 99,699 % sur 38 films, six pertes qui sont des fermetures " +
				"fausses (debut de vue B a plus de mille bits de celui du decodeur tiers). Sur HI_1_10_0 la meme " +
				"lecture ferme 3 571 paquets de plus et en perd 420, sur HI_1_8_0 810 et 172 : elle n y est pas prouvee",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1131, Champ: champProprieteGeree, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "le gain propre a la charge des etiquettes est de 56 paquets fermes sur 49 films, aucune perte",
			Date:   dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1120, Champ: champProprieteGeree, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "113 paquets fermes de plus sur 96 films, aucune perte ; un paquet que la lecture precedente ne fermait " +
				"pas (un record de ti=13 de 1 218 bits, lu sur 195) se ferme au bit",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champProprieteGeree, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "33 paquets fermes de plus sur 38 films, aucune perte. Sur HI_1_10_0 la meme lecture ferme 62 paquets " +
				"de plus et en perd 22 : elle n y est pas prouvee",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1100, Champ: champTirSansGenre, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "32 films dont la carte est au catalogue : sans les trois bits du genre de coup, 99,80 % des listes de la vue A se lisent jusqu au bout contre 95,38 % avec eux, 99,52 % des paquets se ferment contre 96,23 %, aucun paquet ferme n est perdu, 192 621 degats contre 129 506. Contre-epreuve : lus sans ces bits, 46 films HI_1_11_0 a HI_1_13_0 perdent 4 a 6 % de leurs listes et 2 a 23 % de leurs paquets fermes",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI190, Champ: champTirSansGenre, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "trois films dont la carte est au catalogue : 99,96 % des listes lues jusqu au bout contre 95,50 %, 99,97 % des paquets fermes contre 98,68 %, aucun paquet ferme perdu",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI180, Champ: champTirSansGenre, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "13 films : 99,86 % des listes lues jusqu au bout contre 96,55 % avec les trois bits, 98,99 % des paquets fermes contre 97,06 % ; dans deux films, le message qui suit un tir est d un genre courant dans 100 % des listes que les deux lectures separent, contre 67 et 70 %",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI151, Champ: champTirSansGenre, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "un film, sans carte au catalogue : 4 469 degats lus contre 3 655 avec les trois bits, le message qui suit un tir est d un genre courant dans 100 % des cas contre 98 %. Le build est anterieur a HI_1_8_0, ou l absence est prouvee par la fermeture",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI141, Champ: champTirSansGenre, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "un film : 95,28 % des listes lues jusqu au bout contre 94,05 % avec les trois bits, 2 405 degats contre 2 004, le message qui suit un tir est d un genre courant dans 100 % des cas contre 95 %. Le build est anterieur a HI_1_8_0, ou l absence est prouvee par la fermeture",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI151, Champ: champTirSansNumero, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "un film : l identifiant d arme commence huit bits plus tot que chez le jeu dans 3 942 messages de tir sur 4 057. Sans le numero, le message qui suit un tir est d un genre courant dans 100 % des cas contre 73 %, 90,59 % des listes se lisent jusqu au bout contre 81,29 %, et la fin de la vue A depasse le debut de vue B localise 4 fois contre 387",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI141, Champ: champTirSansNumero, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "un film : l identifiant d arme commence huit bits plus tot que chez le jeu dans 1 821 messages de tir sur 1 900. Sans le numero, le message qui suit un tir est d un genre courant dans 100 % des cas contre 78 %, 95,28 % des listes se lisent jusqu au bout contre 89,12 %, et la fin de la vue A depasse le debut de vue B localise 17 fois contre 225",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI151, Champ: champNumerotation, Valeur: "genres 0 a 48 inchanges, 59 et plus : +1, 49 a 58 non etablis", Source: ProvenanceMesuree,
			Preuve: "119 genres : les versions distinctives du film se retrouvent toutes, dans l ordre, un genre plus haut chez le jeu a partir du 59. Un film : 24 714 messages lus sous la correspondance contre 16 432 sans elle, 132 morts contre 1, fin de vue A au-dela du debut de vue B localise 4 fois contre 316",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI141, Champ: champNumerotation, Valeur: "genres 0 a 48 inchanges, 58 et plus : +2, 49 a 57 non etablis", Source: ProvenanceMesuree,
			Preuve: "116 genres : les versions distinctives du film se retrouvent toutes, dans l ordre, deux genres plus haut chez le jeu a partir du 58. Un film : 19 483 messages lus sous la correspondance contre 10 345 sans elle, 13 morts contre 1",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI1100, Champ: champInterruption, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "dix messages de genre 13 sur deux des 32 films dont la carte est au catalogue, les dix dans une trame fermee",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI1100, Champ: champCapacite, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "dix messages de genre 93 (charge inhibee) sur cinq films, les dix dans une trame fermee. HI_1_8_0 (un message) : abstention, moins de cinq",
			Date:   dateFilmsAnciens,
		},
		{
			Cle: cleBuildHI1100, Champ: champTeleportation, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "31 messages de genre 117 sur neuf films, les 31 dans une trame fermee. HI_1_8_0 : 34 sur 35, abstention ; HI_1_9_0 : aucun message",
			Date:   dateFilmsAnciens,
		},
	}
}
