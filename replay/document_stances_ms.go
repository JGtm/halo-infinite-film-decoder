package replay

// document_stances_ms.go — LE SPRINT ET L'ESCALADE DATÉS À LA MILLISECONDE. Le film date chaque changement
// d'état par son paquet ; l'intervalle porte cet instant en plus de ses frames.

import "github.com/JGtm/halo-infinite-film-decoder/types"

// bornesPaquet porte les instants des lectures qui ont ouvert et fermé un intervalle ; `fermeeLue` est faux
// quand la fin de la vie l'a fermé.
type bornesPaquet struct {
	de, a     uint64
	fermeeLue bool
}

// plierEtDater déroule le plieur sur les lectures d'une (vie, genre) et rend les bornes de chaque
// intervalle émis, dans son ordre d'émission (le plieur en émet au plus un par lecture).
func plierEtDater(acc *episodeAccum, list []types.MovementStateRead, origin, step uint64) []bornesPaquet {
	var bornes []bornesPaquet
	var ouverteA uint64
	for _, r := range list {
		ouverte, n := acc.open, len(*acc.out)
		acc.sample(frameOf(r.TimestampUS, origin, step), r.On)
		if !ouverte && acc.open {
			ouverteA = r.TimestampUS
		}
		if len(*acc.out) > n {
			bornes = append(bornes, bornesPaquet{de: ouverteA, a: r.TimestampUS, fermeeLue: true})
		}
	}
	n := len(*acc.out)
	acc.finish()
	if len(*acc.out) > n {
		bornes = append(bornes, bornesPaquet{de: ouverteA})
	}
	return bornes
}

// dater pose Ms0 / Ms1 sur un sprint ou une escalade. L'accroupi et la glissade restent à la frame : les
// millisecondes distinguent les postures lues dans la commande.
func dater(s *Stance, b bornesPaquet, origin, step uint64) {
	if s.Kind != types.MovementSprint && s.Kind != types.MovementClamber {
		return
	}
	s.Ms0 = msDuPaquet(b.de, origin, step, s.T0)
	if b.fermeeLue {
		s.Ms1 = msDuPaquet(b.a, origin, step, s.T1)
	}
}

// msDuPaquet rend l'instant `ts` en millisecondes depuis l'origine quand la frame publiée est celle qui le
// contient ; nil quand la borne a été ramenée à la vie publiée ou que le paquet précède l'origine.
func msDuPaquet(ts, origin, step uint64, frame int) *int64 {
	if ts < origin || frameOf(ts, origin, step) != frame {
		return nil
	}
	ms := int64((ts - origin) / fullRateTimeUnitUS) //nolint:gosec // horloge du film
	return &ms
}
