package replay

// film_scan_mouvement.go — LA MARCHE DU FRAME-PROCESSEUR : les ETATS DE MOUVEMENT (schema 65, lot
// 5.3.6) et, depuis le lot M4b (2026-09-24), le TIR CONTINU de la vue de controle.
//
// SORTI DE `film_scan.go` PAR DEPLACEMENT PUR, dans le commit qui l ajoute : le fichier
// atteignait 504 lignes, et le seuil de CLAUDE.md (regle 5) est de 500.

import (
	"log/slog"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// balayerEtatsDeMouvement lit les ETATS DE MOUVEMENT du Spartan a l'instant — accroupi (i29),
// glissade (i62), action de mobilite (i54) — et le TIR CONTINU (vue C), dans la MEME marche.
//
// C EST LA MARCHE DU FRAME-PROCESSEUR (`grammar.ScanMarcheDesTramesAvec`), et non un chercheur
// d ancres : un chercheur ne retient que les records ressemblant a un en-tete de bipede, et c est
// la population pauvre `{i0,i1,i21,i25}` (detail : l en-tete de `grammar/movement_states.go`). Le
// tir continu y est lu parce que la vue C est le dernier rang de CHAQUE trame que cette marche
// deroule deja. LES MORTS D OBJET ET L OCCUPATION aussi (canal des morts), quand le calque des
// vehicules a ete balaye : il les prend ici ([mortsDeVehicule]). Elle recueille enfin les records
// bipedes que les positions et les huit lecteurs de composants du portage et des capacites lisent
// ensuite, l ancrage d en-tete passant derriere elle : c est pourquoi elle est jouee AVANT les
// positions ([filmScan.lireLaMarcheDesTrames]), et prise ici.
//
// LA MARCHE TOURNE AUX LARGEURS MPP DU CONTEXTE, et non a celles que les socles et les vehicules
// calibrent sur les poses des formats sans largeur relue : une largeur mesuree, et non lue dans le
// jeu, n entre pas dans la lecture de toutes les entites — les corrections de la grammaire sont
// generales et lues dans le jeu.
//
// ABSENCE NON FATALE : le rejeu sort sans intervalles d'etat ni rafales, jamais avec des
// intervalles devines, et les fins de vie de vehicule a la seule borne de recensement.
func (s *filmScan) balayerEtatsDeMouvement() {
	m, err := s.marche, s.errMarche
	st, tc := m.MovementStateStats, m.ContinuousFireStats
	if err != nil {
		slog.WarnContext(s.ctx, "movement states and sustained fire unreadable — replay without state intervals or bursts",
			"err", err, "match_id", s.matchID)
		m, st, tc = grammar.MarcheDesTrames{}, types.MovementStateStats{}, types.ContinuousFireStats{}
	} else {
		s.journaliserLesEtatsDeMouvement(st, tc)
	}
	s.opt.Fallbacks.DeclencheN(fallback.NomLiaisonParAnticipation, m.LiaisonsParRepliDAnticipation)
	s.opt.Fallbacks.DeclencheN(fallback.NomDebutDeListeFermeAuBit, m.DebutsDeListeParRepliFermeAuBit)
	s.in.MovementStates, s.in.MovementStateStats = m.MovementStates, st
	s.in.ContinuousFire, s.in.ContinuousFireStats = m.ContinuousFire, tc
	s.in.ControlHolds, s.in.ControlHoldStats = m.ControlHolds, m.ControlHoldStats
	s.in.UnitControls, s.in.UnitControlStats = m.UnitControls, m.UnitControlStats
	s.in.BipedDeletions, s.in.BipedDeletionStats = m.BipedDeletions, m.BipedDeletionStats
	s.in.Horloges = m.Horloges
	s.in.GameEvents, s.in.GameEventStats, s.in.GameEventsRead = m.EvenementsDeJeu, m.EvenementsDeJeuStats, err == nil
	s.in.Damages, s.in.DamageStats, s.in.DamagesRead = m.Degats, m.DegatsStats, err == nil
	s.in.Reloads, s.in.ReloadStats = m.Reloads, m.ReloadStats
	s.in.Repliques = m.Repliques
	s.in.Gestures, s.in.GestureStats = m.Gestures, m.GestureStats
	s.in.DrawnWeapons, s.in.DrawnWeaponStats = m.DrawnWeapons, m.DrawnWeaponStats
	s.in.ProjectileAttaches, s.in.ProjectileAttachStats = m.ProjectileAttaches, m.ProjectileAttachStats
	s.in.ProjectileCreations, s.in.ProjectileCreationStats = m.ProjectileCreations, m.ProjectileCreationStats
	s.in.ObjectCreations, s.in.ObjectCreationStats = m.ObjectCreations, m.ObjectCreationStats
	s.in.DamageStats.VitalesNonLues = m.Vitalites.Stats.TramesNonLues
	s.in.DamagePoints = calculerLesPointsDeDegats(m.Degats, m.Vitalites)
	s.in.Vitals, s.in.VitalStats = reduireLesVitalites(m.Vitalites.Lectures)
	// LES SCRIPTS NE DEPENDENT QUE DU FILM : la tache de fond les a lus d'avance quand il y en a une
	// (film_scan_fond.go), sinon ils se lisent ici.
	if scripts, lus := s.fond.lesScripts(); lus {
		s.in.Scripts = scripts
	} else {
		s.in.Scripts = grammar.ScanScriptsDuFilm(s.film)
	}
	if s.in.Vehicles.Scanned {
		morts := mortsDeVehicule(s.ctx, s.matchID, m)
		s.in.Vehicles.Deaths, s.in.Vehicles.BipedDeaths = morts.Vehicles, morts.Bipeds
		s.in.Vehicles.Occupancy, s.in.Vehicles.DeathStats = morts.Occupancy, morts.Stats
	}
	s.opt.observe(s.ctx, "movementStates", s.in.MovementStates)
	s.opt.observe(s.ctx, "movementStates.stats", st)
	s.opt.observe(s.ctx, "continuousFire", s.in.ContinuousFire)
	s.opt.observe(s.ctx, "continuousFire.stats", tc)
	s.opt.observe(s.ctx, "controlHolds", s.in.ControlHolds)
	s.opt.observe(s.ctx, "controlHolds.stats", s.in.ControlHoldStats)
	s.opt.observe(s.ctx, "unitControls", s.in.UnitControls)
	s.opt.observe(s.ctx, "unitControls.stats", s.in.UnitControlStats)
	s.opt.observe(s.ctx, "bipedDeletions", s.in.BipedDeletions)
	s.opt.observe(s.ctx, "bipedDeletions.stats", s.in.BipedDeletionStats)
	s.opt.observe(s.ctx, "horloges", s.in.Horloges)
	s.opt.observe(s.ctx, "gameEvents", s.in.GameEvents)
	s.opt.observe(s.ctx, "gameEvents.stats", s.in.GameEventStats)
	s.opt.observe(s.ctx, "damages", s.in.Damages)
	s.opt.observe(s.ctx, "damages.stats", s.in.DamageStats)
	s.opt.observe(s.ctx, "reloads", s.in.Reloads)
	s.opt.observe(s.ctx, "reloads.stats", s.in.ReloadStats)
	s.opt.observe(s.ctx, "repliques", messagesDeDialogue{Repliques: s.in.Repliques.Repliques, Annonces: s.in.Repliques.Annonces})
	s.opt.observe(s.ctx, "repliques.stats", s.in.Repliques.Stats)
	s.opt.observe(s.ctx, "gestures", s.in.Gestures)
	s.opt.observe(s.ctx, "gestures.stats", s.in.GestureStats)
	s.opt.observe(s.ctx, "drawnWeapons", s.in.DrawnWeapons)
	s.opt.observe(s.ctx, "drawnWeapons.stats", s.in.DrawnWeaponStats)
	s.opt.observe(s.ctx, "projectileAttaches", s.in.ProjectileAttaches)
	s.opt.observe(s.ctx, "projectileAttaches.stats", s.in.ProjectileAttachStats)
	s.opt.observe(s.ctx, "projectileCreations", s.in.ProjectileCreations)
	s.opt.observe(s.ctx, "projectileCreations.stats", s.in.ProjectileCreationStats)
	s.opt.observe(s.ctx, "objectCreations", s.in.ObjectCreations)
	s.opt.observe(s.ctx, "objectCreations.stats", s.in.ObjectCreationStats)
	s.opt.observe(s.ctx, "filmScripts", s.in.Scripts)
	s.opt.observe(s.ctx, "vehicleDeaths", mortsEtOccupation{Deaths: s.in.Vehicles.Deaths, Occupancy: s.in.Vehicles.Occupancy})
	s.opt.observe(s.ctx, "vehicleDeaths.stats", s.in.Vehicles.DeathStats)
}

// journaliserLesEtatsDeMouvement ecrit au journal ce que la marche a lu des etats de mouvement et du tir continu.
func (s *filmScan) journaliserLesEtatsDeMouvement(st types.MovementStateStats, tc types.ContinuousFireStats) {
	slog.InfoContext(s.ctx, "movement states read",
		"records", st.Records, "desyncs", st.Desyncs, "lectures", st.Read,
		"paquets", st.Packets, "paquetsEvenements", st.EventPackets,
		"paquetsEvenementsLocalises", st.EventPacketsLocated,
		"paquetsEvenementsNonLocalises", st.EventPacketsUnlocated,
		"slotNonLie", st.SlotUnbound, "doublons", st.Duplicates, "liaisonsOubliees", st.LiaisonsOubliees, "neufsContreUnVivant", st.NeufsContreUnVivant,
		"largeursCarte", st.MapWidths, "absent", st.Absent)
	slog.InfoContext(s.ctx, "sustained fire read (control view)",
		"paquets", tc.Packets, "vueCFermee", tc.Closed, "trous", tc.Holes, "suitesDeTrous", tc.HoleRuns,
		"rafales", tc.Bursts, "rafalesTouchees", tc.BurstsWithHole, "tirTenuTuMs", tc.HeldHoleMS,
		"match_id", s.matchID)
}

// messagesDeDialogue est ce que l etape `repliques` observe : les repliques et les annonces lues, sans leurs comptes.
type messagesDeDialogue struct {
	Repliques []grammar.RepliqueLue
	Annonces  []grammar.AnnonceLue
}

// mortsEtOccupation est ce que l etape `vehicleDeaths` observe : les morts de vehicule et les
// lectures d occupation que le calque des vehicules a pris de la marche des trames.
type mortsEtOccupation struct {
	Deaths    []types.ObjectDeath
	Occupancy []types.VehicleOccupancy
}

// lireLaMarcheDesTrames joue la marche des trames du film, UNE fois, avant les positions : les
// positions et les huit lecteurs de composants lisent les records bipedes qu elle recueille, et les
// etats de mouvement prennent son resultat ([filmScan.balayerEtatsDeMouvement]). Elle lit les morts
// d objet et l occupation quand les images-cles du film portent des slots de vehicule : la premiere
// condition du calque des vehicules, qui ne se balaie qu apres elle et ne les prend que s il a ete
// balaye. Un film sans vehicule ne paie pas leur lecture.
func (s *filmScan) lireLaMarcheDesTrames() {
	s.marche, s.errMarche = grammar.ScanMarcheDesTramesAvec(s.fc, grammar.LecturesDeLaMarche{MortsSiVehicules: true})
}
