package objectives

import "strings"

// flagfilm.go — LE FILM EST-IL UNE PARTIE DE CTF ? La reponse par le SEUL film.
//
// # Pourquoi cette question se pose, alors que la base y repond
//
// [ObjectiveTypeOf] classe un match par son `game_variant_name`, qui vient du registre. Mais
// l'artefact de rejeu 2D est construit HORS LIGNE, a partir des seuls chunks du film : il ne
// connait ni la carte, ni le mode, ni le moindre champ de la base (cf. `replay`,
// en-tete de document.go). Publier le portage du drapeau exige pourtant de savoir qu'on est en
// CTF — la table d'emplacements de statistiques du drapeau ([namedStatSlots]), appliquee au film
// d'un AUTRE mode, rend des « prises » qui n'en sont pas : sur un film Oddball elle compte 1 470
// prises et 994 vols, sur un film de Bastion 27 prises.
//
// # La regle, et les quatre comptes qui la portent
//
// Trois signaux, tous lus dans le film, et leur ACCORD :
//
//	bursts   > 0            l'evenement de score a 6 tiers d'une capture de drapeau
//	captures > 0            `comp 21 A` de la table drapeau
//	captures <= bursts      les deux chaines comptent LA MEME CHOSE
//	steals   > 0            `comp 24 A` — on ne vole un drapeau qu'en CTF
//
// L'INEGALITE EST DANS CE SENS-LA POUR UNE RAISON MESUREE : un film que le Theater rend TRONQUE
// arrete ses compteurs avant la fin, donc `captures` peut etre INFERIEUR au nombre de bursts
// (`64e8adfa` : 4 contre 5), jamais superieur. Exiger l'egalite rejetterait les films tronques —
// exactement ceux que le pont par instants de mort vient de rendre exploitables.
//
// # Ce que la regle rend sur un corpus de mode CONNU (2026-08-18, plan objectifs vivants,
// item 1.1 ; seuil ecrit avant mesure : ZERO faux positif)
//
//	mode      films   bursts / captures / steals                        verdict
//	flag        6     3-5 / 3-5 / 4-17                                  6 retenus
//	skull       1     2 / 6 / 994      -> captures > bursts             ecarte
//	zone        2     0 / 12-16 / 0    -> aucun burst                   ecartes
//	hill        4     0-4 / 0-3 / 0-55 -> aucun burst, ou 0 capture     ecartes
//	slayer      2     0-2 / 0 / 0      -> 0 capture                     ecartes
//
// 15 films, 15 verdicts justes. La regle est gelee par [TestFlagFilmVerdictSurCorpusMesure],
// qui rejoue ces quinze lignes SANS film.
//
// CE QU'ELLE NE DIT PAS : une partie de CTF ou personne ne capture ne produit aucun burst et
// sera ECARTEE. Le rejeu publie alors un calque de drapeau vide, et sa couverture le dit — un
// silence, jamais un calque invente.
//
// # La regle par les scripts du film, quand ils sont lus
//
// Le chunk 0 du film declare les scripts de mode que la partie a charges (`grammar.ScanScriptsDuFilm`).
// Une partie de drapeau charge un script d'evenements de drapeau (`arenaflagevents.lua`,
// `btbflagevents.lua`) et aucune autre n'en charge : c'est un fait du film, qui ne suppose rien des
// compteurs. [FlagFilmSignals.WithScripts] le pose, et le verdict devient ce fait seul : un film de drapeau
// dont la table de score retransmet ses paliers par rafales periodiques, ou n'en emet aucune, est reconnu comme
// les autres, et aucun film d'un autre mode ne declare ce script.

// FlagFilmSignals porte les comptes qui fondent le verdict. Ils se publient AVEC lui : un
// « ce film n'est pas du CTF » sans ses comptes ne se verifie pas.
type FlagFilmSignals struct {
	// Bursts : nombre de bursts de capture (cf. `signaux.CaptureBurstTimes`).
	Bursts int
	// Captures / Steals / Grabs : les comptes de la table DRAPEAU appliquee au film, quel que
	// soit son vrai mode. Hors CTF ils n'ont aucun sens — c'est tout l'objet du verdict.
	Captures, Steals, Grabs int
	// ScriptsRead dit que les scripts du film sont connus ([FlagFilmSignals.WithScripts]) ; FlagScript dit que
	// l'un est un script d'evenements de drapeau. Sans scripts lus, le verdict reste celui des trois signaux.
	ScriptsRead, FlagScript bool
}

// FlagFilmSignalsFrom compte les signaux a partir de deux lectures deja faites : les instants
// de burst (`signaux.CaptureBurstTimes`) et les evenements nommes de la table DRAPEAU
// ([NamedEvents] avec [ObjectiveTypeFlag]).
//
// Prendre les lectures en ENTREE plutot que la source evite de rebalayer le film : l'appelant
// qui publie le portage a besoin des deux de toute facon.
func FlagFilmSignalsFrom(bursts []int, evs []NamedEvent) FlagFilmSignals {
	s := FlagFilmSignals{Bursts: len(bursts)}
	for _, e := range evs {
		switch e.Stat {
		case StatFlagCaptures:
			s.Captures++
		case StatFlagSteals:
			s.Steals++
		case StatFlagGrabs:
			s.Grabs++
		}
	}
	return s
}

// suffixeDeScriptDeDrapeau termine le nom de fichier des scripts d'evenements de drapeau du jeu
// (`arenaflagevents.lua`, `btbflagevents.lua`) ; `flageventstubs.lua` n'est pas du nombre.
const suffixeDeScriptDeDrapeau = "flagevents.lua"

// WithScripts rend les signaux avec les scripts de mode que le film declare ([grammar.ScanScriptsDuFilm]).
// Une liste vide ne dit rien du film (il n'a pas de chunk 0 lisible) : les signaux restent ceux des trois comptes.
func (s FlagFilmSignals) WithScripts(scripts []string) FlagFilmSignals {
	if len(scripts) == 0 {
		return s
	}
	s.ScriptsRead = true
	for _, nom := range scripts {
		if strings.HasSuffix(nom, suffixeDeScriptDeDrapeau) {
			s.FlagScript = true
		}
	}
	return s
}

// IsFlagFilm rend le verdict : le script d'evenements de drapeau que le film declare quand ses scripts sont lus,
// sinon la regle des trois comptes (cf. en-tete de fichier).
func (s FlagFilmSignals) IsFlagFilm() bool {
	if s.ScriptsRead {
		return s.FlagScript
	}
	return s.Bursts > 0 && s.Captures > 0 && s.Captures <= s.Bursts && s.Steals > 0
}

// FlagFilmStats rend les statistiques que le verdict compte ([FlagFilmSignalsFrom]) : une lecture du verdict sur un film
// dont la famille n'est pas celle du Drapeau ne lit que leurs emplacements ([NamedEventsFromAutreFamille]).
func FlagFilmStats() []string {
	return []string{StatFlagCaptures, StatFlagSteals, StatFlagGrabs}
}
