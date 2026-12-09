package replay

import "math"

// shot_charge.go — marque un tir comme le RELÂCHEMENT d'une charge tenue, lu sur la même jauge de
// batterie que la bille de charge du client (`batteryGauge.ts` : `heldCharges` / `chargeHeldAt` ; ce
// fichier en est le jumeau Go, exécuté à la cuisson au lieu du rendu, pour que le signal voyage dans
// le document et qu'un test du décodeur le tienne aux faits).
//
// POURQUOI LA JAUGE ET PAS UN NOUVEAU DÉCODAGE : le film n'écrit ni bouton de charge ni index de
// canon ou de mode de tir sur l'événement de tir (fire_events.go n'en porte aucun) ; le SEUL signal par
// instant que laisse une charge tenue est la descente d'un quantum de la jauge de batterie, déjà lue
// pour AmmoRead.Gauge (ammo_reads.go). Le RELÂCHEMENT d'un tir chargé est la lecture qui clôt une
// série de montées d'un quantum par un saut de plus d'un quantum, le coût du tir chargé. L'en-tête de
// `batteryGauge.ts` le documente sur un film réel (Pistolet à plasma) : la jauge monte d'un quantum
// toutes les ~16,7 ms pendant la charge tenue, puis saute au relâchement, à la même frame que le tir
// du film et de son projectile. Ce fait est CONFIRMÉ (lecture documentée par le client sur un film
// réel) ; le test de shot_charge_test.go le reproduit.
//
// CE QUE CELA NE COUVRE PAS : la montée en charge avant que la série ne commence (le temps de charge
// du tag) n'est pas non plus dans le film, même limite que `chargeHeldAt`. Une arme sans batterie
// (aucun AmmoRead.Gauge) ne pose jamais Charged : il n'y a rien à lire.

// gaugeQuantumF32 est GAUGE_QUANTUM (batteryGauge.ts) : un pas de la jauge à 4096 niveaux du film.
const gaugeQuantumF32 = float32(1.0 / quantumDeJaugeDelta)

// drainReadGapMs reprend DRAIN_READ_GAP_MS (batteryGauge.ts) : une lecture de série suit la
// précédente de moins de ce nombre de millisecondes (les paquets delta du film sont à ~16,7 ms).
const drainReadGapMs = 50

// minDrainSteps reprend MIN_DRAIN_STEPS (batteryGauge.ts) : le moins de pas consécutifs d'un quantum
// qui font une charge tenue (environ 0,1 s au rythme des paquets du film).
const minDrainSteps = 6

// shotChargeToleranceMs borne l'écart entre l'instant d'un tir et un relâchement de jauge au-delà
// duquel ce n'est plus le tir qui l'a dépensé : deux intervalles de frame à la cadence de la grille,
// assez large pour que l'événement de tir et le paquet de munitions (deux types d'enregistrement)
// tombent sur des paquets voisins du même tick, jamais assez pour atteindre le tir suivant.
const shotChargeToleranceMs = 50

// heldChargeRelease est un relâchement de jauge : la lecture qui a clos la série d'une charge tenue
// par un saut de plus d'un quantum, sur le slot d'une vie et l'emplacement d'arme.
type heldChargeRelease struct {
	slot uint32
	w    int
	ms   int64
}

// openDrain suit la série en cours d'un couple (slot, w), jumeau de l'entrée `open` de batteryGauge.ts.
type openDrain struct {
	startMs, lastMs int64
	steps           int
}

// buildHeldChargeReleases lit tous les relâchements de jauge dans `reads` (triées par instant, comme
// doc.AmmoReads l'est déjà) : un par série d'au moins [minDrainSteps] pas d'un quantum d'un couple
// (slot, w), close par un saut. Port de `heldCharges` de batteryGauge.ts, réduit à l'instant du
// relâchement : la cuisson n'a pas besoin du début ni de la fin de la charge tenue.
func buildHeldChargeReleases(reads []AmmoRead) []heldChargeRelease {
	type key struct {
		slot uint32
		w    int
	}
	type lastRead struct {
		ms    int64
		gauge float32
	}
	open := map[key]*openDrain{}
	last := map[key]lastRead{}
	var out []heldChargeRelease
	for _, r := range reads {
		if r.Gauge == nil {
			continue
		}
		k := key{r.Slot, r.W}
		prev, hasPrev := last[k]
		last[k] = lastRead{int64(r.Ms), *r.Gauge}
		if !hasPrev {
			continue
		}
		step := int(math.Round(float64(*r.Gauge-prev.gauge) / float64(gaugeQuantumF32)))
		near := int64(r.Ms)-prev.ms <= drainReadGapMs
		o, hasOpen := open[k]
		if near && step == 1 {
			if hasOpen && o.lastMs == prev.ms {
				o.steps++
				o.lastMs = int64(r.Ms)
			} else {
				open[k] = &openDrain{startMs: prev.ms, lastMs: int64(r.Ms), steps: 1}
			}
			continue
		}
		if hasOpen && o.lastMs == prev.ms && near && step > 1 && o.steps >= minDrainSteps {
			out = append(out, heldChargeRelease{slot: k.slot, w: k.w, ms: int64(r.Ms)})
		}
		delete(open, k)
	}
	return out
}

// markChargedShots pose Shot.Charged sur chaque tir de `shots` dont le slot a un relâchement de jauge
// ([buildHeldChargeReleases]) à moins de [shotChargeToleranceMs] de son propre instant. `origin` est
// l'origine de la grille du document (la même horloge que celle d'[AmmoRead.Ms], cf. ammo_reads.go),
// qui ramène Shot.tUS sur cet axe.
func markChargedShots(shots []Shot, reads []AmmoRead, origin uint64) {
	releases := buildHeldChargeReleases(reads)
	if len(releases) == 0 {
		return
	}
	for i := range shots {
		s := &shots[i]
		if s.tUS < origin {
			continue
		}
		shotMs := int64((s.tUS - origin) / fullRateTimeUnitUS)
		for _, rel := range releases {
			if rel.slot != s.Slot {
				continue
			}
			if absDiffI64(shotMs, rel.ms) <= shotChargeToleranceMs {
				s.Charged = true
				break
			}
		}
	}
}

func absDiffI64(a, b int64) int64 {
	if a > b {
		return a - b
	}
	return b - a
}
