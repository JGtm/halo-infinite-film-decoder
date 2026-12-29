package lecture

// Les rangs des trois vues d'une trame delta, dans la numérotation du film (le frame-processeur
// `FUN_142987460` les parcourt dans cet ordre).
const (
	// RangVueA : la vue des messages.
	RangVueA uint8 = 0
	// RangVueB : la vue des entités, la seule qui porte des records.
	RangVueB uint8 = 1
	// RangVueC : la vue de contrôle.
	RangVueC uint8 = 2
)

// DebutDeVueB dit comment la marche a trouvé le début de la vue B d'une trame delta. Un début
// LOCALISÉ est de la récupération qui vit dans la marche (ADR 0037 IR-6) : la marche ne l'a pas
// atteint en lisant le paquet depuis sa tête. Un début LU ([DebutEnTete], [DebutParVueA]) n'en est
// pas : la marche l'a atteint en lisant la vue A jusqu'à son terminateur.
type DebutDeVueB uint8

// Les débuts de vue B.
const (
	// DebutNonRenseigne : sans objet — un paquet d'image-clé.
	DebutNonRenseigne DebutDeVueB = iota
	// DebutEnTete : lu depuis la tête du paquet (bit de configuration, puis la vue A jusqu'à son
	// terminateur).
	DebutEnTete
	// DebutParSignature : paquet à liste d'événements, liste localisée par la signature du slot
	// 123 (`marchLocateStrict`).
	DebutParSignature
	// DebutParChaine : paquet à liste d'événements, liste ouverte par ses records NEW de tête, dont
	// la chaîne finit au bit près sur le début que la signature a localisé (`localiserLaListe`).
	DebutParChaine
	// DebutParFermeture : paquet à liste d'événements que la signature ne localise pas, liste
	// ouverte par un record NEW de tête depuis lequel la marche ferme le paquet (`localiserLaListe`).
	DebutParFermeture
	// DebutParFermetureAuBit : comme [DebutParFermeture], mais la marche depuis ce record ne ferme
	// le paquet qu'au bit près, une règle de l'écrivain contredite : le repli nommé
	// `repli_debut_de_liste_ferme_au_bit`.
	DebutParFermetureAuBit
	// DebutNonLocalise : paquet à liste d'événements dont le début n'a pas été trouvé ; aucune vue
	// n'est lue.
	DebutNonLocalise
	// DebutParVueA : paquet à liste d'événements dont la vue A a été LUE jusqu'à son terminateur ;
	// la vue B commence au bit qui le suit, chez l'écrivain (`FUN_142f2c3b0`) comme chez le lecteur
	// (`FUN_142987460`). C'est une LECTURE, pas une localisation : aucune position n'est cherchée.
	// Posé quand la table des genres du film est ÉGALE à celle du jeu, ou quand elle en est un
	// préfixe et que la marche depuis cette fin ferme le paquet.
	DebutParVueA
)

// EtatDeVue dit jusqu'où la marche a lu la vue A ou la vue C d'une trame delta.
type EtatDeVue uint8

// Les états d'une vue.
const (
	// VueNonLue : la marche n'a pas lu la vue — la vue C derrière une vue B qui ne s'est pas
	// terminée ; les vues d'un paquet d'image-clé, qui n'en a pas.
	VueNonLue EtatDeVue = iota
	// VueTerminee : la vue a été lue jusqu'à son terminateur.
	VueTerminee
	// VueArretee : la lecture s'est arrêtée dans la vue. Une vue A s'arrête après le genre du
	// message qu'elle ne sait pas lire (charge non portée, film dont la table des genres ne se lit
	// pas, fin du payload) ; une vue C arrêtée porte sa cause dans [Fermeture.Queue].
	VueArretee
)

// SortieVueB dit comment la boucle de records de la vue B s'est terminée (ADR 0037 IR-4).
type SortieVueB uint8

// Les sorties de la vue B.
const (
	// SortieNonAtteinte : la marche n'est pas entrée dans la vue B.
	SortieNonAtteinte SortieVueB = iota
	// SortieTerminateur : le terminateur de la boucle de records.
	SortieTerminateur
	// SortieRejetHorsDatum : un delta dont l'eid n'est dans aucune table de datums connue ; la vue
	// s'arrête après son en-tête, comme chez l'écrivain.
	SortieRejetHorsDatum
	// SortieRejetDeVue : un delta dont le slot appartient à une autre vue.
	SortieRejetDeVue
	// SortieRecordInfranchissable : un record dont la traversée s'est arrêtée ([Record.Desync]).
	SortieRecordInfranchissable
	// SortieFinDePayload : la fin du payload, sans terminateur.
	SortieFinDePayload
	// SortiePlafond : le plafond de records de la boucle hors ligne.
	SortiePlafond
)

// Verdict est le verdict de fermeture d'une trame delta (ADR 0037 IR-4). Les trois verdicts
// rendus ne se confondent jamais.
type Verdict uint8

// Les verdicts de fermeture.
const (
	// VerdictNonRendu : aucun verdict — un paquet d'image-clé, dont chaque record porte sa preuve,
	// ou une trame marchée sans les classes de vue (la vue C n'y est pas lue).
	VerdictNonRendu Verdict = iota
	// VerdictFerme : le prédicat de fermeture de la grammaire tient ; chaque record du paquet est
	// prouvé avec lui.
	VerdictFerme
	// VerdictRefuse : la vue C a été lue jusqu'à son terminateur mais le paquet ne se ferme pas :
	// une largeur est fausse quelque part devant, à une position INCONNUE, ou la lecture contredit
	// une règle de l'écrivain ([Fermeture.Regle]). Les records ne sont pas prouvés.
	VerdictRefuse
	// VerdictQueueOpaque : la marche s'est arrêtée à une position CONNUE, pour une cause typée
	// ([Fermeture.Queue]).
	VerdictQueueOpaque
)

// CauseDeQueue est la cause typée d'une queue opaque : ce qui a arrêté la marche d'une trame
// delta à une position connue.
type CauseDeQueue uint8

// Les causes d'une queue opaque.
const (
	// CauseAucune : la marche ne s'est pas arrêtée avant la fin des vues.
	CauseAucune CauseDeQueue = iota
	// CauseListeNonLocalisee : le début de la liste d'événements n'a pas été trouvé.
	CauseListeNonLocalisee
	// CauseMessageVueANonPorte : la marche partie de la tête du paquet s'est arrêtée sur le premier
	// message de la vue A — elle ne traverse qu'une vue A vide.
	CauseMessageVueANonPorte
	// CauseFinDePayloadVueA : la vue A a atteint la fin du payload avant son terminateur.
	CauseFinDePayloadVueA
	// CauseComposantNonPorte : un composant sans lecteur ([Record.Desync] désigne son index).
	CauseComposantNonPorte
	// CauseArchetypeHorsRegistre : un record dont l'archétype est hors du registre du film.
	CauseArchetypeHorsRegistre
	// CauseSlotNonLie : un delta dont le slot n'est pas lié et dont l'archétype n'a pas été inféré.
	CauseSlotNonLie
	// CauseFinDePayloadVueB : la vue B a atteint la fin du payload sans terminateur.
	CauseFinDePayloadVueB
	// CausePlafondVueB : la vue B a atteint le plafond de records de la boucle hors ligne.
	CausePlafondVueB
	// CauseDebordementVueC : la vue C a atteint la fin du payload avant son terminateur.
	CauseDebordementVueC
	// CauseKindVueCNonPorte : un sélecteur de la vue C (1 ou 2) dont la charge n'est pas portée.
	CauseKindVueCNonPorte
	// CauseBlocBCVueC : le bloc de 0xbc octets d'une entrée de contrôle, non porté.
	CauseBlocBCVueC
	// CausePlafondVueC : la vue C a atteint le plafond de tours de la boucle hors ligne.
	CausePlafondVueC
)

// SansRecord est le [QueueOpaque.Record] d'une cause qui ne désigne aucun record.
const SansRecord int32 = -1

// SansComposant est le [QueueOpaque.Composant] d'une cause qui ne désigne aucun composant.
const SansComposant int16 = -1

// QueueOpaque est le reste d'une trame delta que la marche n'a pas traversé, à partir d'une
// position connue.
type QueueOpaque struct {
	// Debut est le premier bit non traversé.
	Debut uint32
	// Cause est ce qui a arrêté la marche.
	Cause CauseDeQueue
	// Record est le rang, dans [Paquet.Records], du record qui a arrêté la marche ; [SansRecord]
	// sinon.
	Record int32
	// Composant est l'index du composant infranchissable dans son archétype ; [SansComposant]
	// sinon.
	Composant int16
}

// AucuneRegle est la [Fermeture.Regle] d'une lecture qui ne contredit aucune règle de l'écrivain.
const AucuneRegle uint8 = 0

// Fermeture est le verdict de fermeture d'une trame delta et ce qu'elle a consommé. Le prédicat
// appartient à la grammaire (`ecrivain_invariants.go`) ; la structure porte son verdict, jamais
// une seconde définition (ADR 0037 IR-4).
type Fermeture struct {
	// Verdict est le verdict ; [VerdictNonRendu] pour un paquet d'image-clé.
	Verdict Verdict
	// AuBit dit que la vue C s'est lue jusqu'à son terminateur et que le reste du payload fait de 0
	// à 7 bits nuls : la moitié « au bit près » du prédicat.
	AuBit bool
	// Regle est la première règle de l'écrivain que la lecture contredit, codée comme
	// l'`InvariantEcrivain` de la grammaire ; [AucuneRegle] sinon. Le paquet n'est fermé que si
	// [Fermeture.AuBit] tient ET qu'aucune règle n'est contredite.
	Regle uint8
	// Consommes est la position du curseur de la marche à son arrêt, en bits depuis le début du
	// payload.
	Consommes uint32
	// Longueur est la longueur du payload, en bits.
	Longueur uint32
	// Queue est la queue opaque quand le verdict est [VerdictQueueOpaque] ; sa cause est
	// [CauseAucune] sinon.
	Queue QueueOpaque
}

// VueA est la vue des messages (rang 0) d'une trame delta, telle que la lecture unique de la vue A
// l'a lue, une fois par trame, avant que la marche en décide la suite : message par message jusqu'à
// son terminateur quand le film la rend lisible, sa tête seule sinon (la continuation et, quand elle
// annonce un message, son genre). Terminée, son étendue finit sur le bit qui suit le terminateur.
type VueA struct {
	// Debut et Bits sont son étendue ; zéro bit pour une vue non lue.
	Debut, Bits uint32
	// Etat dit jusqu'où la marche l'a lue.
	Etat EtatDeVue
	// PremierPresume est le rang, dans Genres, du premier genre dont la numérotation est PRÉSUMÉE
	// et non lue : sur un film dont la fin de vue A ne vaut que prouvée (classe PRÉFIXE), le premier
	// genre au-delà du dernier dont la version native diffère de 1 (`grammar/vue_a_versions.go`).
	// Ce genre et ceux qui le suivent sont lus sous cette présomption. len(Genres) quand aucun ne
	// l'est — la valeur zéro d'une vue vide.
	PremierPresume uint16
	// Genres sont les sélecteurs `R(7)` des messages lus, dans l'ordre, puis celui du message qui a
	// arrêté la lecture ; le premier est le genre de la tête.
	Genres []uint8
	// Kills sont les messages `PlayerKilledEvent` (genre 85) lus, dans l'ordre.
	Kills []MessageDeKill
	// Fil sont les messages `PlayerGameEventSmall` (genre 82) lus dont le sac texte nomme un couple
	// de participants ([EvenementDeFil]), dans l'ordre.
	Fil []EvenementDeFil
	// Jeu sont TOUS les messages `PlayerGameEventSmall` (genre 82) lus, avec ou sans couple de participants
	// ([EvenementDeJeu]), dans l'ordre.
	Jeu []EvenementDeJeu
	// Degats sont les messages `damage_aftermath` (genre 0) lus ([DegatDeJoueur]), dans l'ordre.
	Degats []DegatDeJoueur
	// Poussees sont les messages de poussée d'équipement lus (genres 104 et 105,
	// [MessageDePoussee]), dans l'ordre.
	Poussees []MessageDePoussee
	// Detonations sont les messages de détonation/impact de projectile lus (genres 5 et 6,
	// [MessageDeDetonation]), dans l'ordre.
	Detonations []MessageDeDetonation
	// Rechargements sont les messages de rechargement d'arme lus (genre 38, [MessageDeRechargement]),
	// dans l'ordre.
	Rechargements []MessageDeRechargement
	// Gestes sont les messages de lancer amorcé et de coup de mêlée lus (genres 39 et 40, [MessageDeGeste]),
	// dans l'ordre.
	Gestes []MessageDeGeste
	// Tirs sont TOUS les messages `action_weapon_fire` (genre 36) lus, à n'importe quel rang
	// ([MessageDeTir]), dans l'ordre.
	Tirs []MessageDeTir
	// Situes sont la position des messages de lunette (genre 21) et de téléportation (genre 117) lus DERRIÈRE un autre
	// ([MessageSitue]), dans l'ordre : leur canal en lit le corps là, comme il lit celui de tête.
	Situes []MessageSitue
	// Repliques sont les messages `AIDialog` (genre 75) lus ([MessageDeReplique]), dans l'ordre ; Annonces
	// les messages `Dialogue2D` (genre 76, [MessageDAnnonce]). Les deux ne se rangent que sous un lecteur
	// inscrit auprès de la marche : vides sinon.
	Repliques []MessageDeReplique
	Annonces  []MessageDAnnonce
	// Pings sont les messages `PlayerCalloutRequest` (genre 120, [MessagePlayerCallout]) lus, dans l'ordre ;
	// Evenements les événements de jeu (genre 82) qui portent un ping ([EvenementCourt]), dans l'ordre. Comme
	// Repliques, ils ne se rangent que sous un lecteur inscrit auprès de la marche.
	Pings      []MessagePlayerCallout
	Evenements []EvenementCourt
}

// MessageDePoussee est un message de poussée d'équipement de la vue A, avec ses deux premières
// références et sa charge :
//
//   - `EquipmentObjectKnockedBack` (genre 105, lecteur `FUN_141118a00`) : réf. 0 l'objet poussé, réf. 1
//     l'unité qui pousse (le gestionnaire `FUN_1410c20bc`, `vtable + 0x78`, la résout en unité) ;
//     charge `R(1)` puis, porte à 1, un `R(32)` ([MessageDePoussee.Mot]).
//   - `EquipmentKnockbackPlayer` (genre 104, lecteur `FUN_14116c344` -> `FUN_14076d528`) : réf. 0 le
//     joueur poussé (le gestionnaire `FUN_140bc8170` applique la charge à cette unité) ; charge `R(1)`
//     puis, porte à 0, la direction `R(19)` et la norme `R(10)` de l'impulsion.
//
// Les références sont les index bruts du domaine 0 (`FUN_1406d3140`), sans base.
//
// Vingt-quatre octets : sa taille est gelée par `tailles_test.go`.
type MessageDePoussee struct {
	// Debut est le premier bit du message : le bit de continuation qui l'annonce.
	Debut uint32
	// Mot est le `R(32)` du genre 105 quand sa porte est ouverte ([MessageDePoussee.MotLu]).
	Mot uint32
	// Direction et Norme sont les deux champs de l'impulsion du genre 104
	// ([MessageDePoussee.ImpulsionLue]).
	Direction uint32
	Norme     uint16
	// Ref sont les index des références 0 et 1 ; Gen leurs générations (2 bits).
	Ref [2]uint16
	Gen [2]uint8
	// Genre est 104 ou 105.
	Genre uint8
	// Drapeaux : [PousseeRef0], [PousseeRef1], [PousseeMotLu], [PousseeImpulsionLue].
	Drapeaux uint8
}

// Les drapeaux d'un [MessageDePoussee].
const (
	// PousseeRef0 et PousseeRef1 : la porte de la référence est ouverte.
	PousseeRef0 uint8 = 1 << iota
	PousseeRef1
	// PousseeMotLu : le `R(32)` du genre 105 est lu.
	PousseeMotLu
	// PousseeImpulsionLue : la direction et la norme du genre 104 sont lues.
	PousseeImpulsionLue
)

// RefAbsente est la valeur d'une référence d'entité qu'un message ne porte pas (garde à 1).
const RefAbsente int8 = -1

// MessageDeKill est un message `PlayerKilledEvent` (genre 85) de la vue A : sa position et ses
// champs (`FUN_14104bd08`), lus sans la queue optionnelle.
//
// Seize octets : sa taille est gelée par `tailles_test.go`.
type MessageDeKill struct {
	// Debut est le premier bit du message : le bit de continuation qui l'annonce.
	Debut uint32
	// PartDuTueur et PartDeLAssistant sont ses deux `R(32)` (`[+8]` et `[+0x14]`).
	PartDuTueur, PartDeLAssistant uint32
	// Victime, Tueur et Assistant sont ses trois références d'entité (`FUN_1407f2058`, 5 bits),
	// dans l'ordre de la lecture ; [RefAbsente] pour une référence que le message ne porte pas.
	Victime, Tueur, Assistant int8
	// Drapeau est le `R(1)` qui suit la part du tueur (`[+0xc]`).
	Drapeau uint8
}

// EvenementDeFil est un message `PlayerGameEventSmall` (genre 82) de la vue A dont le sac texte
// (`FUN_14080b034`) porte exactement deux emplacements participant (`FUN_1407f0ebc`, sous-type 1) :
// le couple (tueur, victime) d'un kill, dans cet ordre. Pour chaque kill, le jeu écrit un tel message
// par rôle — au tueur, à la victime, à leurs alliés, à chaque assistant —, que le masque de ses
// destinataires désigne. Les morts de bot en portent comme les autres : c'est le seul message de la
// vue A qui nomme le couple d'un kill dont la victime est un bot, le `PlayerKilledEvent` ne s'écrivant
// pas pour elle.
//
// Seize octets : sa taille est gelée par `tailles_test.go`.
type EvenementDeFil struct {
	// Debut est le premier bit du message : le bit de continuation qui l'annonce.
	Debut uint32
	// Type est le `R(32)` de tête (`FUN_14080ae70`, `out[0]`) : le rang de l'événement dans la table
	// des événements de la partie. Le rang d'un même événement change d'un build à l'autre.
	Type uint32
	// Destinataires est le masque `32 x R(1)` qui clôt la charge (`FUN_14080ae28`), tel que lu : le
	// premier bit lu, le plus fort, désigne le participant 0 (`grammar.DestineA`).
	Destinataires uint32
	// Tueur et Victime sont les deux participants du sac texte, dans l'ordre de la lecture.
	Tueur, Victime int8
}

// EvenementDeJeu est un message `PlayerGameEventSmall` (genre 82) de la vue A, quel que soit son sac texte :
// la réponse que le script du mode envoie à ses destinataires (un kill, une assistance, une capture, un score
// personnel...). Le jeu écrit une copie du message pour chaque destinataire ; le masque dit lesquels.
//
// Le message ne porte ni le nom de la réponse ni ses points : son rang ([EvenementDeJeu.Rang]) n'a de sens
// qu'avec le groupe de scripts du film, qui fixe l'arbre des événements du mode.
//
// Vingt-quatre octets, dont deux de remplissage : sa taille est gelée par `tailles_test.go`.
type EvenementDeJeu struct {
	// Debut est le premier bit du message : le bit de continuation qui l'annonce.
	Debut uint32
	// Rang est le `R(32)` de tête (`FUN_14080ae70`, `out[0]`) : la position de la réponse dans l'arbre des
	// événements des scripts du mode. Le même rang désigne une autre réponse dans un autre mode.
	Rang uint32
	// Texte est le mot « text » du sous-sac (`FUN_14080b034`) : l'identifiant de chaîne du libellé propre de
	// la réponse. Il n'a de sens que si ATexte.
	Texte uint32
	// Destinataires est le masque `32 x R(1)` qui clôt la charge, tel que lu ([EvenementDeFil.Destinataires]).
	Destinataires uint32
	// Participants sont les deux premières références de participant du sac texte, dans l'ordre de l'écriture
	// (le `%pa` ou le `%pe` du libellé : le joueur que la réponse nomme) ; [RefAbsente] pour une référence que
	// le message ne porte pas.
	Participants [2]int8
	// Sequence est le `R(8)` qui suit le rang : le numéro d'ordre de l'événement, un de plus que celui de
	// l'événement écrit avant lui. Une copie que le jeu renvoie le répète.
	Sequence uint8
	// ATexte dit que le sous-sac porte un mot « text » : la porte `R(1)` de tête était à 1.
	ATexte bool
}

// VueB est la vue des entités (rang 1) d'une trame delta : son étendue et sa sortie. Ses records
// sont [Paquet.Records].
type VueB struct {
	// Debut et Bits sont son étendue ; zéro bit pour une vue non atteinte. Un en-tête rejeté est
	// compris dans l'étendue : l'écrivain l'a écrit, et la vue s'arrête après lui.
	Debut, Bits uint32
	// Sortie dit comment sa boucle de records s'est terminée.
	Sortie SortieVueB
	// EIDRejete est l'eid complet de l'en-tête rejeté, quand la sortie est un rejet ; zéro sinon.
	EIDRejete uint32
}

// IndexDeControleAbsent est l'[EntreeVueC.Index] d'une entrée qui ne porte pas d'index de
// contrôle.
const IndexDeControleAbsent int8 = -1

// EntreeVueC est UN tour de la boucle de la vue C : le sélecteur qu'il annonce et son étendue.
//
// Douze octets : sa taille est gelée par `tailles_test.go`.
type EntreeVueC struct {
	// Debut est le premier bit du tour : le bit de continuation qui l'annonce.
	Debut uint32
	// Bits est sa longueur, sélecteur et charge compris ; pour un tour qui arrête la marche,
	// jusqu'à la position d'arrêt.
	Bits uint32
	// Kind est le sélecteur `R(2)` : 0 l'entrée de contrôle d'un participant, 1 et 2 des charges
	// non portées, 3 aucune charge.
	Kind uint8
	// Index est l'index de contrôle `R(5)` d'une entrée `kind 0` — la place du joueur dans le film ;
	// [IndexDeControleAbsent] sinon.
	Index int8
}

// VueC est la vue de contrôle (rang 2) d'une trame delta, telle que la marche l'a lue.
type VueC struct {
	// Debut et Bits sont son étendue ; zéro bit pour une vue non lue.
	Debut, Bits uint32
	// Etat dit jusqu'où la marche l'a lue.
	Etat EtatDeVue
	// Entrees sont ses tours, dans l'ordre du flux.
	Entrees []EntreeVueC
}

// Paquet est UN paquet du film tel que la marche l'a lu : son en-tête, ses vues, ses records et
// leurs composants, et son verdict de fermeture.
//
// IL EST RÉUTILISÉ D'UN TOUR À L'AUTRE (cf. la documentation du paquet) : il n'est valide que le
// temps du tour d'itération qui le rend.
type Paquet struct {
	// Chunk est le numéro du chunk, celui que `FilmContext.ChunkNumbers` énumère.
	Chunk int
	// Index est le rang du paquet dans son chunk.
	Index int
	// Type est le type du paquet (0 une trame delta, 2 une image-clé).
	Type uint16
	// TS est l'horodatage du paquet, en microsecondes, horloge du film.
	TS uint64
	// Payload est le payload du paquet, sous-tranche du chunk décompressé : jamais une copie.
	Payload []byte
	// Debut dit comment la marche a trouvé le début de la vue B ; [DebutNonRenseigne] pour une
	// image-clé.
	Debut DebutDeVueB
	// VueA, VueB et VueC sont les trois vues d'une trame delta ; vides pour une image-clé.
	VueA VueA
	VueB VueB
	VueC VueC
	// Fermeture est le verdict de fermeture d'une trame delta.
	Fermeture Fermeture
	// Records sont les records lus, dans l'ordre du flux : ceux de la vue B pour une trame delta,
	// les records d'état complet pour une image-clé.
	Records []Record
	// Comps est l'arène des composants de tous les records du paquet ([Record.Comps]).
	Comps []Composant
	// Entites est la table d'entités de la marche, telle que la lecture de ce paquet l'a laissée
	// (ADR 0037 IR-5) : en lecture seule, valide le temps du tour.
	Entites Entites
}

// Les drapeaux d'un [DegatDeJoueur].
const (
	// DegatVictime : la garde de la référence 0 (l'unité blessée) est ouverte.
	DegatVictime uint8 = 1 << iota
	// DegatResponsable : la garde de la référence 1 (l'unité qui a causé le dégât) est ouverte.
	DegatResponsable
	// DegatTag : l'effet de dégât est nommé.
	DegatTag
	// DegatOs : la porte de l'index d'os est ouverte ([DegatDeJoueur.Os] est lu).
	DegatOs
)

// DecalageDuModificateurDeDegat : le modificateur de rapport de dégât occupe les quatre bits hauts de [DegatDeJoueur.Drapeaux],
// au-dessus des trois gardes (la taille du type est gelée).
const DecalageDuModificateurDeDegat = 4

// DegatDeJoueur est un message `damage_aftermath` (genre 0) de la vue A : un effet de dégât qui touche une
// unité (`FUN_1407f15a4`). Il nomme l'unité blessée et celle qui a causé le dégât (références d'entité du
// même domaine que la référence 0 d'un tir), l'effet de dégât par son identifiant de tag, l'index de
// joueur de l'auteur et le premier des trois petits champs qui suivent la direction (l'échelle, 15 sur un
// coup direct plein).
//
// Vingt octets (les champs de deux octets se suivent pour ne pas ouvrir de remplissage) : sa taille est gelée par `tailles_test.go`.
type DegatDeJoueur struct {
	// Debut est le premier bit du message : le bit de continuation qui l'annonce.
	Debut uint32
	// Tag est l'identifiant de l'effet de dégât (`jpt!`), valable quand [DegatTag] est posé.
	Tag uint32
	// Victime et Responsable sont les index d'unité des deux références, valables quand leur drapeau est
	// posé ; leurs générations suivent.
	Victime, Responsable uint16
	// Os est l'index d'os (le noeud du squelette du modèle de rendu du Spartan) que touche le dégât, valable quand [DegatOs] est
	// posé (la porte de `FUN_1407f1e4c` est à zéro, R(10) suit).
	Os                         uint16
	GenVictime, GenResponsable uint8
	// Joueur est l'index de joueur de l'auteur (`FUN_1407f2058`, cinq bits) ; [RefAbsente] quand le message
	// n'en porte pas (une chute, la carte).
	Joueur int8
	// Echelle est le premier des trois petits champs de cinq, cinq et six bits qui suivent la direction.
	Echelle uint8
	// Zone est la zone du corps touchée (le R(4) de `FUN_1407f1f24`) : 1 bassin, 2 torse, 3 tête, 5 bras gauche, 9 bras droit, 7 jambe
	// gauche, 11 jambe droite ; 0 et toute autre valeur ne nomment aucune zone.
	Zone uint8
	// Sante et Bouclier sont les deux montants du message, en codes signés de -31 à 31 : la santé va de 0 à 16, le bouclier de 0 à 3 (le
	// code 0 vaut zéro, 31 le maximum, un autre (|code|-0,5)/30 du maximum). Le signe est commun aux deux : négatif, le coup rend.
	Sante, Bouclier int8
	// Drapeaux dit quelles gardes sont ouvertes (`Degat*`) ; ses quatre bits hauts portent le modificateur de rapport de dégât
	// ([DegatDeJoueur.Modificateur]).
	Drapeaux uint8
}
