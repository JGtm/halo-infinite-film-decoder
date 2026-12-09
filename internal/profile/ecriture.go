package profile

// ecriture.go — CE QUE L ECRIVAIN D UN BUILD ECRIT ET QUE LE FLUX NE DIT PAS, LA OU C EST PROUVE.
//
// Sept dispositions de la grammaire ne se lisent ni dans l executable lu (HI_1_13_0) ni dans le flux :
// elles se mesurent sur des films, et la mesure dit sur quels builds elles valent. Une disposition mesuree
// sur un build ne vaut pas pour un autre : un ecrivain plus ancien a ecrit autre chose, et la lire sous la
// grammaire d un autre build lit des bits a un mauvais alignement sans que rien ne le signale. Chaque champ de
// [EcritureDuBuild] est donc vrai sur les builds ou une ligne de [tableProfilEcriture] l etablit, et faux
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
	// ActivationDEquipementLue : la charge du genre 30 (`biped_equipment_activation`), ouverte de la meme facon : toutes les
	// occurrences lues sur le build sont dans une trame fermee au bit, et elles sont au moins cinq. Faux : la vue A s arrete sur le
	// message du genre 30, arret compte.
	ActivationDEquipementLue bool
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
	champActivation         = "VueA.ActivationDEquipement"
	dateEcritureMesuree     = "2026-11-12"
	dateInterruptionMesuree = "2026-11-24"
	dateTeleportation1110   = "2026-11-29"
	valeurEcritureVraie     = "vrai"
)

// EcritureDuBuildPour rend ce que l ecrivain du build `build` ecrit, ou la valeur zero pour un build que la
// mesure n etablit pas. Les trois premiers champs valent sur les memes builds, les quatre charges courtes build par build ; les preuves sont dans
// [tableProfilEcriture], une ligne par build et par champ.
func EcritureDuBuildPour(build string) EcritureDuBuild {
	base := EcritureDuBuild{ChargesDeVueAMesurees: true, CreationParPorte: true, ProprieteGereeComplete: true}
	switch build {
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
				"de vue B du decodeur tiers sur 5 paquets sur 5 d un film. Le build HI_1_10_0 (562 paquets sur 760) " +
				"et HI_1_9_0 (9 sur 18) n y sont pas : la fin de vue A lue y contredit le debut de vue B donne par " +
				"la signature du slot 123 dans 47 cas testables sur 47, et aucune largeur constante ne le retrouve",
			Date: dateEcritureMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champInterruption, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "20 messages de genre 13 lus sur 47 films de ce build (carte du catalogue), les 20 dans une trame fermee au bit. Ouvert la ou la fermeture au bit est prouvee : sur HI_1_10_0 (280 messages) et HI_1_9_0 (26) la lecture arrete la vue A au message suivant dans 23 % des cas, contre 2,5 % en general, et sur HI_1_12_0 (aucun message) et HI_1_13_0 (un seul, non lu) rien ne l etablit",
			Date:   dateInterruptionMesuree,
		},
		{
			Cle: cleBuildHI1110, Champ: champBascule, Valeur: valeurEcritureVraie, Source: ProvenanceMesuree,
			Preuve: "48 messages de genre 27 sur 47 films, les 48 dans une trame fermee au bit",
			Date:   dateInterruptionMesuree,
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
	}
}
