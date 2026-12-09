package replay

// film_inputs.go — CE QUE L'ETAGE DE BALAYAGE REND, ET RIEN D'AUTRE.
//
// # POURQUOI CE TYPE EXISTE (lot 1.0, decouverte D7 du PLAN_DECODEUR_FILM)
//
// `BuildFromFilm` enchaine une trentaine de balayages puis assemble. Jusqu'au 2026-09-14, cette
// SEQUENCE ne vivait qu'a un endroit — le corps de `BuildFromFilm` — et le fixture d'entrees
// (`golden_inputs_film_test.go`) la RECOPIAIT a la main pour figer les memes entrees. Les deux
// copies ont diverge : cinq canaux que la production cable n'existaient pas du tout au fixture
// (`WeaponChanges`, `Pickups`, `EquipmentChanges`, `Vehicles`, `BipedCreations`), la lunette non
// plus, et les largeurs d'axe du chemin world-object s'installaient par un AUTRE geste — sans la
// largeur d'index de region ni la region cataloguee.
//
// Le decoupage est donc : `scanFilmInputs` BALAIE et rend un `FilmInputs` ; `BuildFromFilm` =
// cet etage, puis `BuildFromPositions`. Le fixture appelle le MEME etage. Il n'y a plus de
// sequence a recopier.
//
// # CE QUE `FilmInputs` PORTE, ET POURQUOI PAS PLUS
//
// Exactement les champs que l'assemblage CONSOMME : les positions et les tirs (les deux
// parametres de `BuildFromPositions`) plus les champs d'`Options` que les balayages remplissent.
// Les STATISTIQUES qui ne servent qu'a l'observateur ou au journal n'y sont pas : elles restent
// locales au balayage qui les produit, et l'observateur les voit passer la.
//
// # LA FRONTIERE AVEC `Options`
//
// `Options` melange du REGLAGE (pas de temps, seuil de publication), des entrees fournies par
// l'APPELANT (catalogues de zones, roster, faits de la base) et des entrees LUES DANS LE FILM.
// `FilmInputs` est exactement le troisieme tiers. `applyTo` les repose sur les `Options` que
// l'assemblage recoit — c'est la seule ecriture, et elle est ecrite une fois.

import (
	"github.com/JGtm/halo-infinite-film-decoder/highlightevent"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// FilmInputs porte ce que l'etage de balayage d'un film rend a l'assemblage.
//
// L'ORDRE DES CHAMPS SUIT L'ORDRE DES BALAYAGES (cf. build_from_film.go) : c'est la seule facon
// de lire le type et la sequence cote a cote sans se demander ce qui manque.
type FilmInputs struct {
	// FilmMajorVersion est la version du film, lue dans l'en-tete de son registre. nil = le film
	// ne porte pas son registre (le fil des morts retombe alors sur le decoupage historique du
	// gamertag).
	FilmMajorVersion *int
	// Translocations sont les teleportations du translocateur (evenements type 117). Elles
	// servent DEUX fois : le calque du document, et l'exemption du filtre de vitesse des
	// positions (decision D2) — d'ou leur lecture AVANT les positions.
	Translocations []types.TranslocatorTeleport
	// Knockbacks / KnockbackStats sont les POUSSEES d equipement de la vue A et leurs denominateurs.
	Knockbacks     []types.Knockback
	KnockbackStats types.KnockbackStats
	// ObjectKnockbacks sont les poussees des objets qui ne sont pas des joueurs (tout 105 sans 104).
	ObjectKnockbacks []grammar.ObjectKnockback
	// Pings sont les pings lus dans la vue A (genre 120 et evenements de jeu), publies tels que lus
	// (`grammar.ScanPlayerCallouts`).
	Pings []types.PlayerCallout
	// CarriedEquipment / CarriedEquipmentStats sont les lectures de l EQUIPEMENT PORTE (objets ti=37 crees
	// attaches : energie, activations, signal, poignees) et leurs denominateurs.
	CarriedEquipment      []types.CarriedEquipmentRead
	CarriedEquipmentStats types.CarriedEquipmentStats
	// Positions est le nuage NON decime des positions de bipede : le premier parametre de
	// `BuildFromPositions`.
	Positions []grammar.BipedPosition
	// BipedCreations sont les records de CREATION de bipede — le lien direct corps -> joueur.
	BipedCreations []grammar.BipedCreation
	// Fire sont les evenements de tir : le second parametre de `BuildFromPositions`.
	Fire []grammar.FireEvent
	// Loadouts sont les armes portees relevees aux images-cles.
	Loadouts []types.KeyframeLoadout
	// KeyframeWalk est la sante de la marche d image-cle du film (lot M3.1) : ses decisions et
	// les bipedes qu elle a manques entre deux images-cles qui les portaient.
	KeyframeWalk grammar.KeyframeWalkCoverage
	// BirthLoadouts / BirthLoadoutStats sont les DOTATIONS DE NAISSANCE (lot M3.2) : les armes de
	// chaque corps lues dans son record NEW de creation, et les refus comptes par cause.
	BirthLoadouts     []types.BirthLoadout
	BirthLoadoutStats types.BirthLoadoutStats
	// WeaponChanges sont les prises et lachers d'arme lus dans le flux delta.
	WeaponChanges []types.HeldWeaponChange
	// Pickups / PickupStats sont les ramassages NATIFS (evenement `biped_pickup`) et la mesure
	// de ce que ce canal ne peut PAS voir (listes multiples, refus).
	Pickups     []types.BipedPickup
	PickupStats types.BipedPickupStats
	// Inventory est l'inventaire complet lu aux memes images-cles que les armes portees.
	Inventory []types.KeyframeInventory
	// InventoryDeltas sont les lectures d'inventaire des paquets DELTA (grenades, jeu
	// selectionne) ; InventoryDeltaAmmoRefused est le VERDICT de la porte du canal munitions,
	// publie tel quel dans la couverture.
	InventoryDeltas           []types.InventoryDelta
	InventoryDeltaAmmoRefused bool
	// AbilityRanks sont les identites de capacite portees (i48).
	AbilityRanks []types.AbilityRank
	// EquipmentChanges / EquipmentChangeStats sont les ramassages et consommations d'equipement,
	// avec le TEMOIN DE COMPLETUDE (compteur de rotation) que la couverture publie.
	EquipmentChanges     []types.EquipmentChange
	EquipmentChangeStats types.EquipmentChangeStats
	// CamoStates sont les transmissions de la voie d'etat du camouflage (i28 queue[1]).
	CamoStates []types.CamoRead
	// GrappleReads sont les evenements de grappin (corps tag==3 d'i59).
	GrappleReads []types.GrappleRead
	// AbilityImpulses / AbilityImpulseStats sont les impulsions de capacite (tag==1 d'i57/i59).
	AbilityImpulses     []types.AbilityImpulse
	AbilityImpulseStats types.AbilityImpulseStats
	// AbilityCharges / AbilityChargeStats sont les charges d'equipement restantes (i56).
	AbilityCharges     []types.AbilityCharge
	AbilityChargeStats types.AbilityChargeStats
	// MovementStates / MovementStateStats sont les ETATS DE MOUVEMENT du Spartan a l instant
	// (accroupi i29, glissade i62, action de mobilite i54 — lot 5.3.6). Ce sont des LECTURES,
	// c'est-a-dire des TRANSITIONS : c'est l'assemblage qui les replie en intervalles.
	MovementStates     []types.MovementStateRead
	MovementStateStats types.MovementStateStats
	// ContinuousFire / ContinuousFireStats sont le TIR CONTINU (lot M4b), lu par la MEME marche que
	// les etats de mouvement : les rafales de la vue de controle, et ce que sa lecture n a pas atteint.
	ContinuousFire      []types.ContinuousFireBurst
	ContinuousFireStats types.ContinuousFireStats
	// Horloges sont l HORLOGE DE MANCHE et les COMPTES A REBOURS de reapparition (ti=0 i5, ti=5 i1), lus par
	// la MEME marche que les etats de mouvement : les lectures brutes, que la publication replie en series.
	Horloges grammar.HorlogesLues
	// ZoomEvents sont les bascules de LUNETTE lues dans la liste d'evenements. Elles entrent ici
	// BRUTES, et non deja reduites en `Options.Scoped` : c'est `applyTo` qui reconstruit le
	// palier a l'instant (cf. sa note), pour qu'un fixture n'ait qu'une LISTE a serialiser la ou
	// `Options.Scoped` est une fermeture, qui ne se fige pas.
	ZoomEvents []grammar.ZoomEvent
	// Placements / PlacementStats sont les POSES d'equipement (creations ti=37) et la CALIBRATION
	// du bloc de replication mesuree sur ce film — celle dont les socles et les vehicules
	// heritent leurs largeurs MPP.
	Placements     []types.EquipmentPlacement
	PlacementStats grammar.EquipmentPlacementStats
	// SpawnEvents / SpawnStats sont les evenements de liste type 103 `EquipmentSpawnedObject`
	// — « une PIECE a ete engendree » — et les denominateurs de leur balayage. C'est LE SIGNAL
	// ECRIT de l'origine d'une pose de panneau (lot 1.9.1, D13).
	SpawnEvents []types.EquipmentSpawnEvent
	SpawnStats  types.EquipmentSpawnStats
	// Pads sont les deux voies des SOCLES (armes au sol ti=42, power-ups ti=37).
	Pads PadScans
	// Vehicles est le calque des VEHICULES (ti=40) : recensement, creations, nuage de positions,
	// evenements d'embarquement et visees des occupants.
	Vehicles VehicleScan
	// FlagMarks est le CONTROLE independant du calque du drapeau. Vide hors CTF : le balayage est
	// garde par ce que l'appelant a fourni (`Options.Flag`).
	FlagMarks grammar.CarrierMarkScan
	// FlagGauge / FlagGaugeScanned sont LA JAUGE DE RETOUR du drapeau (`ti=13 i1` tag 3), lue
	// dans les paquets delta par la marche des trames ([grammar.ProprietesGereesLues]) sur les
	// SEULS films de CTF — meme garde que `FlagMarks`. Le meme composant porte l'etat des zones,
	// que la passe de `ScanManagedProperties` lit sous une autre garde.
	FlagGauge        []grammar.ManagedPropertyRead
	FlagGaugeScanned bool
	// FlagGaugeWalk est la MEME jauge, lue par la marche des trames ([grammar.ProprietesGereesLues]) : la publication en
	// prend la serie de chaque lacher qui en porte une, et celle de la passe pour les autres.
	FlagGaugeWalk []grammar.ManagedPropertyRead
	// ZoneReads / ZoneScanned sont l'etat des zones (ti=13). Le CATALOGUE de zones vient de
	// l'appelant et commande le balayage : sans zones, rien n'est lu et `ZoneScanned` est faux.
	ZoneReads   []grammar.ManagedPropertyRead
	ZoneScanned bool
	// ZoneKeyReads sont les valeurs de ti=13 lues dans les IMAGES-CLES (records fermes seuls),
	// sous la meme garde que `ZoneReads` : l etat d une zone avant son premier changement, que
	// les trames delta n emettent pas (cf. grammar.ManagedPropertyScan.KeyReads).
	ZoneKeyReads []grammar.ManagedPropertyRead
	// ZoneMarkers sont les groupes d etats visuels des marqueurs d ecran (ti=12) que la marche des trames lit, sous la
	// meme garde que `ZoneReads` : la lettre et l equipe de chaque marqueur de zone, matiere du controle de la lettre
	// (zone_lettres_lecture.go).
	ZoneMarkers grammar.MarqueursLus
	// BombReads est l'anneau d'armement de la bombe (ti=12), sur les seuls matchs que l'appelant
	// reconnait Assaut armable.
	BombReads []types.NavpointRadialRead
	// Grenades sont les lancers de grenade des paquets delta.
	Grenades []grammar.GrenadeThrow
	// Projectiles sont les trajectoires de projectile.
	Projectiles []types.ProjectileTrack
	// Detonations sont les messages de detonation/impact de projectile lus dans la vue A.
	Detonations []types.ProjectileDetonation
	// Deaths est le fil des morts : il NOMME les vies et fonde tout le rattachement.
	Deaths []types.Death
	// DeathsFeed est le VERDICT de la lecture du fil des morts et sa cause (lot M8 des retours
	// rejeu) : une entree comme les autres, pour que le rejeu depuis les faits publie le meme
	// `coverage.bridge.deathsFeed` que le decodage (cf. fil_des_morts_verdict.go).
	DeathsFeed VerdictDuFilDesMorts
	// Medals sont les medailles du MEME morceau des temps forts que le fil des morts, et MedalsRead dit
	// qu il a ete lu : sans lui une liste vide ne se distingue pas d un morceau qui ne s est pas lu.
	Medals     []highlightevent.MedalAward
	MedalsRead bool
	// GameEvents sont les messages de jeu des trames delta, sans les copies renvoyees ; GameEventsRead dit que la
	// marche des trames les a lus, GameEventStats ce que son canal a vu, Scripts les noms de fichier de script du
	// chunk 0 (cf. `grammar.ScanScriptsDuFilm`) qui fixent le sens du rang d un message.
	GameEvents     []grammar.EvenementDeJeuLu
	GameEventStats grammar.StatsEvenementsDeJeu
	GameEventsRead bool
	Scripts        []string
	// Damages sont les messages `damage_aftermath` des trames delta, DamageStats ce que leur canal a vu.
	Damages     []grammar.DegatLu
	DamagesRead bool
	// DamagePoints : ce que chaque message de `Damages` retire a son unite blessee (meme ordre), calcule dans la marche depuis la vie lue des
	// bipedes (`calculerLesPointsDeDegats`) : la vie elle-meme n est pas persistee.
	DamagePoints []PointsDeDegat
	DamageStats  grammar.StatsDegats
	// ControlHolds sont les commandes de deplacement tenues de la vue de controle et ControlHoldStats leurs
	// denominateurs.
	ControlHolds     []types.ControlHold
	ControlHoldStats types.ControlHoldStats
	// Reloads sont les rechargements d arme des trames delta (genre 38 de la vue A) et ReloadStats ce que leur
	// canal a vu.
	Reloads     []types.ReloadRead
	ReloadStats types.ReloadStats
	// Repliques sont les repliques des Spartans (genre 75 de la vue A) et les annonces (genre 76) des trames delta, avec ce que
	// leur canal a vu.
	Repliques grammar.RepliquesLues
	// Gestures sont les lancers amorces et les coups de melee des trames delta (genres 39 et 40 de la vue A) et
	// GestureStats ce que leur canal a vu.
	Gestures     []types.GestureRead
	GestureStats types.GestureStats
	// DrawnWeapons sont les changements du jeu d armes desire du bipede (`i42`) des trames delta et
	// DrawnWeaponStats ce que leur canal a vu.
	DrawnWeapons     []types.DrawnWeaponRead
	DrawnWeaponStats types.DrawnWeaponStats
	// ProjectileAttaches sont les projectiles qui se collent (`i10` ouvert sur la branche attache) des records de
	// creation et des trames delta, dans l ordre du flux, et ProjectileAttachStats ce que leur canal a vu.
	ProjectileAttaches    []types.ProjectileAttachRead
	ProjectileAttachStats types.ProjectileAttachStats
	// ProjectileCreations sont les creations de TOUS les projectiles (record NEW de l archetype projectile : instant, type, createur, fin de vie), dans
	// l ordre du flux, et ProjectileCreationStats ce que leur canal a vu.
	ProjectileCreations     []types.ProjectileCreation
	ProjectileCreationStats types.ProjectileCreationStats
	// ObjectCreations sont les creations des objets du monde (record NEW des archetypes a mot de type : instant, cle, archetype, type), dans l ordre
	// du flux, et ObjectCreationStats ce que leur canal a vu.
	ObjectCreations     []types.ObjectCreation
	ObjectCreationStats types.ObjectCreationStats
	// Vitals sont les changements de sante et de bouclier par vie, reduits des lectures du canal des vitalites
	// ([reduireLesVitalites]) : les lectures entieres ne sont pas persistees, les points de degat qu elles chiffrent le sont.
	// VitalStats ce que le canal a lu.
	Vitals     []VitalRead
	VitalStats VitalStats
	// PlayerIndices est la table identite -> index de joueur, LUE dans le film.
	//
	// ELLE N'EST LUE QUE SI LE FIL DES MORTS EST NON VIDE (sans roster, il n'y a rien a
	// chercher) ; sinon elle reste vide. Avant le lot 1.0, `BuildFromFilm` laissait dans ce cas
	// `Options.PlayerIndices` INTACT — ce qui revient au meme : aucun appelant de `BuildFromFilm`
	// ne la fournit (verifie le 2026-09-14 ; les seuls remplisseurs de ce champ passent par
	// `BuildFromPositions`, cf. `killcollector/positions_identity_entree.go`).
	PlayerIndices types.PlayerIndexTable
	// FilmTable est la TABLE DES JOUEURS QUE LE FILM ECRIT (`chunk_00`, section 2 et corps) :
	// le lien DIRECT `index <-> xuid <-> gamertag`, lu par [grammar.ScanFilmPlayerTable].
	//
	// ELLE NE REMPLACE PAS `PlayerIndices`, ELLE LA PRECEDE : la table du film est celle du
	// DEBUT du film, et un joueur qui rejoint en cours de partie n'y a pas de siege (mesure du
	// 2026-09-14 : jusqu'a 5 sur un BTB). Le registre d'identite pose les sieges du film, puis
	// COMPLETE par la lecture des chunks pour les xuids dont la table est muette.
	FilmTable grammar.FilmPlayerTable
	// PlayerTeams est l'EQUIPE DE CHAQUE JOUEUR, lue dans la trame d'etat par
	// [grammar.ScanPlayerTeams] : `index de joueur -> designateur` (`-1` = aucune equipe).
	// C'est la SEULE source d'equipe du document (V4) ; la base ne fait que controler.
	PlayerTeams map[int]int
	// TeamScan est le rapport de cette lecture. Il voyage avec la table parce qu'une table vide
	// et une lecture refusee ne disent pas la meme chose.
	TeamScan grammar.TeamScanReport
	// PlayerEntities sont les OCCUPANTS du match, un par entite ti=9, lus dans la MEME passe
	// que `PlayerTeams` (lot M2.1, 2026-09-23) : slot, index, designateur, premiere et derniere
	// image-cle porteuse. C'est la source de la PRESENCE et de l'EQUIPE PAR ENTREE du roster ;
	// `PlayerTeams` n'en est plus que le controle par index.
	PlayerEntities grammar.PlayerEntityScan
	// RosterListings / RosterListingStats sont les PLAGES DE LISTAGE des humains dans la population de la
	// session que les paquets de type 8 rafraichissent : arrivee et depart de chacun, et le siege moteur sous
	// lequel il est liste. Les statistiques voyagent avec la liste : `Scanned` faux (film sans table des
	// joueurs lisible) ne se confond pas avec un film sans arrivee ni depart.
	RosterListings     []types.RosterListing
	RosterListingStats types.RosterListingStats
	// UnitControls / UnitControlStats sont les lectures du joueur aux commandes de chaque bipede
	// (`unit-control`), lues par la marche des trames sur le meme crochet que les etats de mouvement.
	UnitControls     []types.UnitControlRead
	UnitControlStats types.UnitControlStats
	// StatborgEntries / StatborgEntryStats sont les ENTREES des entites du tableau des scores aux images-cles : de
	// qui est chaque ligne (identifiant moteur du joueur). Avec les plages de listage, elles nomment le joueur
	// d'un enregistrement du tableau a son instant ([objectives.EntryResolver]).
	StatborgEntries    []types.StatborgEntry
	StatborgEntryStats types.StatborgEntryStats
	// Appearances / AppearanceStats sont l'apparence des humains (bloc de personnalisation des paquets de type 8, codes
	// bruts) et ce que sa lecture a rencontre ; `AppearanceStats.Scanned` faux = lecture non faite.
	Appearances     []types.PlayerAppearance
	AppearanceStats types.AppearanceStats
	// BipedDeletions / BipedDeletionStats sont les suppressions de bipede (records DEL des trames delta), lues par la
	// marche des trames dans les records qu elle range, avec leurs denominateurs.
	BipedDeletions     []types.BipedDeletion
	BipedDeletionStats types.BipedDeletionStats
	// FilmClockOriginUS est l'horodatage moteur du PREMIER paquet du film. Zero = origine
	// incalculable : le document sort sans origine.
	FilmClockOriginUS uint64
}

// applyTo repose les entrees lues dans le film sur les `Options` de l'assemblage.
//
// C'EST LA SEULE ECRITURE, et c'est le point : tant que `BuildFromFilm` remplissait `opt` champ
// par champ au fil des balayages, tout autre chemin qui voulait les MEMES entrees devait
// recopier la liste — et l'a fait, incompletement (cf. l'en-tete du fichier). Un champ ajoute a
// `FilmInputs` sans ligne ici ne parvient a l'assemblage par AUCUN chemin, ni en production ni au
// fixture : l'oubli se voit des le premier golden.
//
// LES CHAMPS IMBRIQUES SE POSENT UN A UN (`Flag.Marks`, `Zone.Reads`, `Bomb.Reads`) : ces trois
// structures portent AUSSI des entrees de l'appelant (catalogue de zones, garde de mode), qu'un
// remplacement en bloc effacerait.
//
// LA LUNETTE SE RECONSTRUIT ICI, et non au balayage : `buildScopedLookup` est une reduction PURE
// des evenements de lunette et des vies lues dans les positions — les deux sont dans
// `FilmInputs`. La faire ici est ce qui permet a un fixture de porter une liste la ou
// `Options.Scoped` est une fermeture. Cout deplace, pas ajoute : la reduction ne lit aucun octet
// de film (elle etait auparavant imputee a l'etape `zoomEvents`, cf. build_from_film.go).
func (in FilmInputs) applyTo(opt *Options) {
	opt.FilmMajorVersion = in.FilmMajorVersion
	opt.Translocations = in.Translocations
	opt.Knockbacks, opt.KnockbackStats = in.Knockbacks, in.KnockbackStats
	opt.ObjectKnockbacks = in.ObjectKnockbacks
	opt.Pings = in.Pings
	opt.CarriedEquipment, opt.CarriedEquipmentStats = in.CarriedEquipment, in.CarriedEquipmentStats
	opt.BipedCreations = in.BipedCreations
	opt.Loadouts = in.Loadouts
	opt.KeyframeWalk = in.KeyframeWalk
	opt.BirthLoadouts, opt.BirthLoadoutStats = in.BirthLoadouts, in.BirthLoadoutStats
	opt.WeaponChanges = in.WeaponChanges
	opt.Pickups, opt.PickupStats = in.Pickups, in.PickupStats
	opt.Inventory = in.Inventory
	opt.InventoryDeltas = in.InventoryDeltas
	opt.InventoryDeltaAmmoRefused = in.InventoryDeltaAmmoRefused
	opt.AbilityRanks = in.AbilityRanks
	opt.EquipmentChanges, opt.EquipmentChangeStats = in.EquipmentChanges, in.EquipmentChangeStats
	opt.CamoStates = in.CamoStates
	opt.GrappleReads = in.GrappleReads
	opt.AbilityImpulses, opt.AbilityImpulseStats = in.AbilityImpulses, in.AbilityImpulseStats
	opt.AbilityCharges, opt.AbilityChargeStats = in.AbilityCharges, in.AbilityChargeStats
	opt.MovementStates, opt.MovementStateStats = in.MovementStates, in.MovementStateStats
	opt.ContinuousFire, opt.ContinuousFireStats = in.ContinuousFire, in.ContinuousFireStats
	opt.Horloges = in.Horloges
	opt.Scoped = buildScopedLookup(in.ZoomEvents,
		buildLifeSpans(indexBySlot(in.Positions)), zoomHoldUS)
	opt.Placements, opt.PlacementStats = in.Placements, in.PlacementStats
	opt.SpawnEvents, opt.SpawnStats = in.SpawnEvents, in.SpawnStats
	opt.Pads = in.Pads
	opt.Vehicles = in.Vehicles
	opt.Flag.Marks = in.FlagMarks
	opt.Flag.Scripts = in.Scripts
	opt.Flag.Gauge, opt.Flag.GaugeScanned = in.FlagGauge, in.FlagGaugeScanned
	opt.Flag.GaugeWalk = in.FlagGaugeWalk
	opt.Zone.Reads, opt.Zone.Scanned = in.ZoneReads, in.ZoneScanned
	opt.Zone.KeyReads = in.ZoneKeyReads
	opt.Zone.Markers = in.ZoneMarkers.Lectures
	opt.Bomb.Reads = in.BombReads
	opt.Grenades = in.Grenades
	opt.Projectiles = in.Projectiles
	opt.Detonations = in.Detonations
	opt.Deaths = in.Deaths
	opt.DeathsFeed = in.DeathsFeed.Verdict
	opt.Medals = MedalInput{Read: in.MedalsRead, Awards: in.Medals}
	opt.ScoreActions = ScoreActionInput{Read: in.GameEventsRead, Events: in.GameEvents, Stats: in.GameEventStats, Scripts: in.Scripts}
	opt.Damages = HitInput{Read: in.DamagesRead, Messages: in.Damages, Points: in.DamagePoints, Stats: in.DamageStats,
		Objects: in.ObjectCreations, ObjectStats: in.ObjectCreationStats}
	opt.Reloads, opt.ReloadStats = in.Reloads, in.ReloadStats
	opt.Repliques = in.Repliques
	opt.Gestures = GestureInput{Reads: in.Gestures, Stats: in.GestureStats}
	opt.DrawnWeapons = DrawnWeaponInput{Reads: in.DrawnWeapons, Stats: in.DrawnWeaponStats}
	opt.ProjectileAttaches = ProjectileAttachInput{Reads: in.ProjectileAttaches, Stats: in.ProjectileAttachStats}
	opt.ProjectileCreations = ProjectileCreationInput{Reads: in.ProjectileCreations, Stats: in.ProjectileCreationStats}
	opt.Vitals = VitalsInput{Reads: in.Vitals, Stats: in.VitalStats}
	opt.ControlHolds, opt.ControlHoldStats = in.ControlHolds, in.ControlHoldStats
	opt.PlayerIndices = in.PlayerIndices
	opt.FilmTable = in.FilmTable
	opt.PlayerTeams, opt.TeamScan = in.PlayerTeams, in.TeamScan
	opt.PlayerEntities = in.PlayerEntities
	opt.Presences = LecturesDePresence{Listings: in.RosterListings, ListingStats: in.RosterListingStats,
		Controls: in.UnitControls, ControlStats: in.UnitControlStats,
		Deletions: in.BipedDeletions, DeletionStats: in.BipedDeletionStats}
	opt.StatborgEntries, opt.StatborgEntryStats = in.StatborgEntries, in.StatborgEntryStats
	opt.Appearances, opt.AppearanceStats = in.Appearances, in.AppearanceStats
	opt.FilmClockOriginUS = in.FilmClockOriginUS
}
