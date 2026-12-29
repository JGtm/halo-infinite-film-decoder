package objectives

// named_series.go — DES ENREGISTREMENTS AUX SERIES CUMULEES.
//
// Extrait de `named.go` le 2026-09-03 (lot 4) : le regroupement en une passe y avait porte le
// fichier au-dela du seuil de 500 lignes. La coupe suit la RESPONSABILITE, pas la ligne — ici
// vit tout ce qui va d'une liste d'enregistrements d'entite a une suite de valeurs
// exploitable (groupement par emplacement / slot / manche, rejet des ancrages parasites,
// cumul des manches) ; `named.go` garde la table des emplacements, le type d'evenement et la
// publication, et `named_bounds.go` la derivation unique des increments filtres (correctif 6.R,
// 2026-09-11 — le seuil de 500 lignes etait de nouveau atteint).

// L ordre de ces imports entre dans l empreinte de la couche (revision/cadre.go) : ne pas regrouper.
import (
	"cmp"

	"github.com/JGtm/halo-infinite-film-decoder/internal/constat"
	"github.com/JGtm/halo-infinite-film-decoder/types"

	"slices"
	"sort"
)

// rawSeriesByKey est [rawSeriesByRound] pour TOUS les emplacements NON REDONDANTS d'une table
// a la fois, en une seule marche de `recs` — memes filtres, meme ordre d'insertion par
// (emplacement, slot, manche), donc memes series.
//
// Les emplacements redondants sont ecartes ICI : ils n'emettent aucun evenement, et les
// grouper serait du travail jete.
//
// SITE DE `repli_emission_hors_domaine_jetee` (lot J8.7-bis, 2026-09-28) : meme filtre
// ([emissionHorsDomaine]), meme repli, meme enregistreur que [rawSeriesByRound] — une emission que
// les deux marches jettent compte une fois.
//
// La table de la famille JUGE les emissions : c'est la lecture d'un film dont la famille est celle de `table`.
func rawSeriesByKey(recs []types.StatRecord, table map[statSlotKey]statSlot,
	cons *ReplisALaConsultation) map[statSlotKey]map[int]map[int][]types.ScorePoint {
	return rawSeriesJugees(recs, table, table, cons)
}

// rawSeriesJugees est [rawSeriesByKey] quand la table des emplacements lus (`table`) n'est pas forcement celle qui
// juge les emissions (`juge`). `juge` nil : la table lue n'est pas celle de la famille du film, aucun canal frere
// n'est juge et seules les valeurs negatives (et le score de mode) sont jetees, comme une lecture hors de toute famille.
func rawSeriesJugees(recs []types.StatRecord, table, juge map[statSlotKey]statSlot,
	cons *ReplisALaConsultation) map[statSlotKey]map[int]map[int][]types.ScorePoint {
	bornes := ResolveRoundBounds(recs)
	recs = withoutDepartures(recs)
	out := make(map[statSlotKey]map[int]map[int][]types.ScorePoint, len(table))
	for key, slot := range table {
		if !slot.Redundant {
			out[key] = map[int]map[int][]types.ScorePoint{}
		}
	}
	for _, r := range recs {
		// Seuls les slots de JOUEUR nomment des evenements ; et la manche declaree doit
		// s'accorder au temps, comme dans [rawSeriesByRound] (les deux marches rendent les
		// memes series, `named_onepass_test.go` en est le garde-rail).
		if IsTeamSlot(r.Slot) || bornes.Excludes(r) {
			continue
		}
		for key, raw := range out {
			v, ok := r.Comps[key.Comp]
			if !ok {
				continue
			}
			val := canalDe(v, key.Side)
			// Memes rejets que [rawSeriesByRound], et pour les memes raisons : une
			// emission negative est un ancrage parasite, et un canal hors domaine que la table
			// du mode nomme comme compteur denonce une emission mal alignee sur ses deux canaux.
			if emissionHorsDomaine(key, r.Slot, v, juge) {
				cons.noterEmissionJetee(key, r)
				continue
			}
			if raw[r.Slot] == nil {
				raw[r.Slot] = map[int][]types.ScorePoint{}
			}
			raw[r.Slot][r.Round] = append(raw[r.Slot][r.Round],
				types.ScorePoint{TimeMS: r.TimeMS, Slot: r.Slot, Value: val})
		}
	}
	return out
}

// seriesBySlot rend, par slot de JOUEUR, la suite chronologique des valeurs d'un
// emplacement, debarrassee des ancrages parasites.
//
// Le filtre est le meme que celui du score de mode et pour la meme raison : un compteur de
// recompense ne recule jamais, donc la plus longue sous-suite NON DECROISSANTE est la vraie
// suite. Non decroissante et non strictement croissante : un composant porte deux valeurs
// et il est reemis des que l'UNE des deux bouge, donc la meme valeur revient legitimement.
// # Les MANCHES, et pourquoi la suite est cumulee (2026-08-18)
//
// Un compteur repart de zero a chaque manche (`types.StatRecord.Round`). Concatener les manches sans
// rien faire donnerait une suite qui RECULE, et le filtre de plus longue sous-suite n'en
// garderait qu'une — c'est exactement ce que faisait la version d'avant, qui ne voyait de toute
// facon que la manche 1. Chaque manche est donc filtree separement, puis DECALEE du total des
// manches precedentes : la suite rendue est croissante sur tout le match et son dernier point
// est le total du match. Mesure : les frags d'un Oddball passent de 48 a 87 sur 88 attendus.
func seriesBySlot(recs []types.StatRecord, key statSlotKey, cons *ReplisALaConsultation) map[int][]types.ScorePoint {
	return cumulateRounds(rawSeriesByRound(recs, key, cons), RealRounds(recs), nil, nil, cons.Diagnostics())
}

// rawSeriesByRound groupe les emissions par slot de JOUEUR puis par manche, en jetant les ancrages
// parasites ([rawSeriesByRoundMarked] choisit aussi les slots d'equipe).
//
// LA MANCHE DECLAREE EST CONFRONTEE AU TEMPS (2026-09-06, cf. round_bounds.go) : les manches
// se jouent dans l'ordre, donc un enregistrement date hors de l'intervalle de la manche qu'il
// declare a une manche mal lue et n'alimente aucune serie. C'est le filtre qui manquait pour
// que [longestRun] ne soit pas trompe — une valeur mal lue mais PLUS GRANDE prolonge la suite
// non decroissante au lieu de la rompre.
//
// Une emission que [emissionHorsDomaine] jette est notee dans `cons`
// (`repli_emission_hors_domaine_jetee`, lot J8.7-bis) ; nil ne note rien.
func rawSeriesByRound(recs []types.StatRecord, key statSlotKey, cons *ReplisALaConsultation) map[int]map[int][]types.ScorePoint {
	return rawSeriesByRoundMarked(recs, key, false, cons, nil)
}

// rawSeriesByRoundMarked est [rawSeriesByRound] pour un emplacement dont les penalites sont lues ([penaltyMarks]) : une
// emission negative qui porte une penalite confirmee est une valeur du score, pas un ancrage parasite. `marks` nil :
// exactement [rawSeriesByRound].
func rawSeriesByRoundMarked(recs []types.StatRecord, key statSlotKey, teams bool,
	cons *ReplisALaConsultation, marks penaltyMarks) map[int]map[int][]types.ScorePoint {
	bornes := ResolveRoundBounds(recs)
	raw := map[int]map[int][]types.ScorePoint{}
	for _, r := range recs {
		if IsTeamSlot(r.Slot) != teams || bornes.Excludes(r) {
			continue
		}
		v, ok := r.Comps[key.Comp]
		if !ok {
			continue
		}
		val := canalDe(v, key.Side)
		if emissionHorsDomaine(key, r.Slot, v, nil) && !marks.confirms(r.Round, r.Slot, r.TimeMS) {
			cons.noterEmissionJetee(key, r)
			continue
		}
		if raw[r.Slot] == nil {
			raw[r.Slot] = map[int][]types.ScorePoint{}
		}
		raw[r.Slot][r.Round] = append(raw[r.Slot][r.Round],
			types.ScorePoint{TimeMS: r.TimeMS, Slot: r.Slot, Value: val})
	}
	return raw
}

// emissionHorsDomaine dit qu une emission de l emplacement `key` (composant `v`, table du mode `table`)
// est jetee avant toute serie — LE filtre des deux marches ([rawSeriesByRound], [rawSeriesByKey]).
//
// Une emission NEGATIVE est un ancrage parasite : un compteur de recompense est positif. Elle est
// jetee ICI, avant le choix de la sous-suite, et pas apres — sinon elle fausse ce choix. Mesure :
// sur la suite (1, -115, 1), la plus longue sous-suite non decroissante retenue devenait (-115, 1),
// ce qui datait l'evenement de la DERNIERE emission au lieu de la premiere.
//
// LE SCORE DE MODE EST BORNE SUR SES DEUX CANAUX, pas seulement sur celui qu'on lit. Les deux
// valeurs d'un composant sortent de la MEME emission : un canal aberrant prouve que l'emission etait
// mal alignee, et la valeur de l'autre ne vaut rien non plus. Mesure du 2026-08-31 sur 65 films
// (3 986 enregistrements joueur porteurs du composant 0) : le canal B vaut ZERO dans 98,3 % des cas,
// et l'enregistrement `ce083875` slot 16 a 219075 ms porte A=66 avec B=16635 — un saut de 66 unites
// que [incrementTimes] transformait en 66 explosions publiees au meme instant. Sa seule marque
// distinctive est ce B hors domaine ; son A passait la borne.
//
// LE CANAL B D'UN SLOT D'EQUIPE EST NUL. Sur les 21 042 emissions d'equipe du composant 0 des 237
// films du cache de faits, 20 997 portent B = 0 ; les 45 autres, dans 35 films, sont des paires
// illisibles (`(0, 5)` seize fois, le reste aberrant) et aucune n'est un score. Elles PASSENT
// pourtant la borne de domaine (0 <= 5 <= 250) et, plus tardives que le dernier point reel, elles
// gagnent le departage de [longestRun] (a longueur egale, la derniere emission) : `26602661` rendait
// 0 pour un camp qui avait marque un point (le registre dit 3-1), `7de0b91d` rendait 0 pour un camp a
// un point (1-2) et le seuil de garde de la colline en sortait faux. La regle est celle du slot
// d'EQUIPE seulement : un JOUEUR re-emet le composant 0 a valeur A egale quand sa valeur B bouge
// ([SkullTicksComponent]), ses canaux B sont des lectures.
//
// LA TABLE DU MODE DIT QUEL CANAL FRERE EST UN COMPTEUR. Les deux canaux d'un composant sortent de la meme emission :
// quand la table du mode ([namedStatSlots], `table`) nomme comme compteur l'emplacement lu ET son frere (meme composant,
// autre cote, redondants compris : les DEUX cotes du composant), un canal negatif ou au-dela de [statMaxModeScore] sur l'un des deux prouve que
// l'emission est mal alignee, et la valeur de l'autre ne vaut rien non plus : elle est jetee en entier, sur les deux
// emplacements. En Drapeau `24 A` et `24 B` sont nommes tous les deux, donc le releve (12, 7034) est jete. Un composant dont la
// table ne nomme qu'un cote (`2 A`, `22 A` en zones, `20 B`) n'est juge que sur la valeur negative du canal lu, et un canal que la
// table ne nomme pas (une duree comme `22 B` en zones, une lecture, un inconnu) n'est JAMAIS juge : il depasse la borne
// de facon reguliere sur des emissions saines, et jeter l'emission retirerait des valeurs justes de son frere. `table`
// nil — une lecture hors de toute famille (morts, frags, assistances du pont d'identite et du tableau des scores) — ne
// nomme aucun frere : seule la valeur negative du canal lu est jugee.
func emissionHorsDomaine(key statSlotKey, slot int, v types.StatValue, table map[statSlotKey]statSlot) bool {
	if canalDe(v, key.Side) < 0 {
		return true
	}
	if key.Comp == modeScoreComp {
		return !modeScoreInDomain(v) || (IsTeamSlot(slot) && v.B != 0)
	}
	_, aNomme := table[statSlotKey{Comp: key.Comp, Side: sideA}]
	_, bNomme := table[statSlotKey{Comp: key.Comp, Side: sideB}]
	if !aNomme || !bNomme {
		return false
	}
	for _, cote := range [...]string{sideA, sideB} {
		if x := canalDe(v, cote); x < 0 || x > statMaxModeScore {
			return true
		}
	}
	return false
}

// canalDe rend la valeur du cote `cote` d'un composant.
func canalDe(v types.StatValue, cote string) int64 {
	if cote == sideB {
		return v.B
	}
	return v.A
}

// cumulateRounds filtre chaque manche par la plus longue sous-suite non decroissante, puis
// decale les manches successives du total des precedentes. Les manches absentes de `real` sont
// IGNOREES : ce sont des ancrages fortuits, et les cumuler ferait exploser les compteurs.
//
// `cuts` donne, par manche et par siege, les instants ou le siege change d'occupant ([seatCuts]) : la suite
// d'une manche est alors la plus longue suite de CHAQUE occupant, mises bout a bout ([longestRunBySeat]). Nil :
// la plus longue suite du siege, pour les lecteurs qui attribuent le siege entier a un joueur.
//
// La suite assemblee passe par [ChronologicalTotal] : le cumul suppose que l'ordre des MANCHES
// est l'ordre du TEMPS, et cette supposition doit etre verifiee, pas presumee.
func cumulateRounds(raw map[int]map[int][]types.ScorePoint, real map[int]bool, cuts seatCuts, pens penaltyMarks,
	diag *constat.Diagnostics) map[int][]types.ScorePoint {
	out := make(map[int][]types.ScorePoint, len(raw))
	for slot, byRound := range raw {
		var offset int64
		var serie []types.ScorePoint
		for _, round := range sortedIntKeys(byRound) {
			if !real[round] {
				continue
			}
			pts := byRound[round]
			slices.SortStableFunc(pts, func(a, b types.ScorePoint) int { return cmp.Compare(a.TimeMS, b.TimeMS) })
			kept := longestRunBySeat(pts, cuts.of(round, slot), false, pens.at(round, slot))
			// `kept` N EST JAMAIS VIDE : `pts` porte au moins l emission qui a cree sa manche, et
			// [longestRun] rend au moins un point d une suite non vide. La branche « manche sautee »
			// qui le testait etait morte (constat FO-4, retiree au lot J8.6, 2026-09-27).
			for _, p := range kept {
				serie = append(serie, types.ScorePoint{
					TimeMS: p.TimeMS, Slot: slot, Value: p.Value + offset})
			}
			offset += kept[len(kept)-1].Value
		}
		if serie = ChronologicalTotal(serie, diag); len(serie) > 0 {
			out[slot] = serie
		}
	}
	return out
}

// ChronologicalTotal ecarte d'une suite CUMULEE tout point date avant le dernier point retenu,
// et rend le nombre d'ecartes.
//
// # POURQUOI CE CONTROLE EXISTE
//
// Un total de match est construit en concatenant les manches DANS L'ORDRE DES MANCHES, chacune
// decalee du total des precedentes. Cela ne donne une suite chronologique que si l'ordre des
// manches EST celui du temps — c'est-a-dire si la decoupe par manche est juste. Elle ne l'etait
// pas : un enregistrement de la manche 1 range en manche 0 faisait rendre `{3167, 60}` puis
// `{3057, 61}` sur `51ebbc0f`, une courbe qui RECULE dans le temps (mesure du 2026-09-06). La
// cause est corrigee a la source (cf. round_bounds.go) ; ce controle est le filet qui interdit
// a une courbe non chronologique d'etre publiee en silence si une autre cause apparait.
//
// Le point ecarte est le point TARDIF-DANS-LA-LISTE mais PRECOCE-DANS-LE-TEMPS : il vient
// forcement d'une manche rangee apres celle dont il porte l'instant, donc c'est lui qui est mal
// range, pas ceux qui le precedent.
//
// L'ECART EST SIGNALE ICI, une fois, avec le slot et le premier recul : c'est un defaut, pas
// un cas nominal, et il ne doit jamais etre avale. Le diagnostic nait dans la fonction plutot que
// chez ses appelants pour que les DEUX cumuls (par slot ici, par joueur dans `replay`)
// le rendent de la meme facon, sans dupliquer ni le message ni la decision ; il tombe dans `diag`
// (lot J12.3, ADR 0034 D-4) et l orchestrateur le journalise.
func ChronologicalTotal(pts []types.ScorePoint, diag *constat.Diagnostics) []types.ScorePoint {
	out := make([]types.ScorePoint, 0, len(pts))
	last, dropped, recul := 0, 0, 0
	for i, p := range pts {
		if i > 0 && p.TimeMS < last {
			if dropped == 0 {
				recul = p.TimeMS
			}
			dropped++
			continue
		}
		out = append(out, p)
		last = p.TimeMS
	}
	if dropped > 0 {
		diag.Signaler(constat.Diagnostic{Code: DiagSerieNonChronologique, Niveau: constat.NiveauWarn,
			Message: "objectives: cumulative series NOT CHRONOLOGICAL — points discarded",
			Attrs:   []any{"slot", pts[0].Slot, "ecartes", dropped, "retenus", len(out), "premierRecul", recul}})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// sortedIntKeys rend les cles entieres d'un groupe de series, dans l'ordre. Elle sert aux
// MANCHES d'un slot (l'ordre du cumul en depend) et aux SLOTS d'entite d'un emplacement
// (depuis le lot 4b, l'ordre de consommation du budget d'evenements en depend : deux slots
// qui se disputent la fin du solde doivent le faire toujours dans le meme ordre, sinon la
// sortie d'un film tronque changerait a chaque execution).
//
// Anciennement `sortedRounds` : le nom disait la premiere des deux, ce qui aurait fait
// ecrire une seconde copie identique pour la seconde.
func sortedIntKeys(bySlot map[int][]types.ScorePoint) []int {
	out := make([]int, 0, len(bySlot))
	for r := range bySlot {
		out = append(out, r)
	}
	sort.Ints(out)
	return out
}

// sortedSlotKeys rend les emplacements d'une table, dans un ordre TOTAL (composant puis
// cote). Meme raison que ci-dessus : le budget d'evenements rend l'ordre de parcours
// OBSERVABLE sur un film tronque, et un parcours de map ne se rejoue pas a l'identique.
func sortedSlotKeys(table map[statSlotKey]statSlot) []statSlotKey {
	out := make([]statSlotKey, 0, len(table))
	for k := range table {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b statSlotKey) int { // cles d une map : uniques
		return cmp.Or(cmp.Compare(a.Comp, b.Comp), cmp.Compare(a.Side, b.Side))
	})
	return out
}
