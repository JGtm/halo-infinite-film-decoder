package replay

// surbouclier_valeur.go — la valeur du surbouclier pendant son épisode (`equipmentEpisodes[].q`).

import "github.com/JGtm/halo-infinite-film-decoder/internal/grammar"

// sampleQuantum est le chemin du surbouclier : [episodeAccum.sample] sur la règle du dépassement, qui retient
// en plus chaque quantum distinct de l'épisode, une paire par frame au plus : la dernière valeur de la frame.
// Une lecture sous le seuil le ferme et n'y entre pas.
func (a *episodeAccum) sampleQuantum(frame, q int) {
	switch {
	case q <= grammar.OvershieldFullQ:
		a.sample(frame, false)
	case !a.open:
		a.q = [][2]int{{frame, q}}
		a.sample(frame, true)
	default:
		if n := len(a.q) - 1; a.q[n][0] == frame {
			a.q = a.q[:n]
		}
		if n := len(a.q) - 1; n < 0 || a.q[n][1] != q {
			a.q = append(a.q, [2]int{frame, q})
		}
	}
}

// quantaDansLEpisode garde les paires de [t0, t1]. Quand l'épisode a été ramené à la vie publiée, la valeur
// tenue à t0 est redatée à t0 : un lecteur connaît ainsi le bouclier au début de l'épisode.
func quantaDansLEpisode(paires [][2]int, t0, t1 int) [][2]int {
	var out [][2]int
	tenu := 0
	for _, p := range paires {
		switch {
		case p[0] <= t0:
			tenu = p[1]
		case p[0] <= t1:
			if out == nil && tenu > 0 {
				out = append(out, [2]int{t0, tenu})
			}
			out = append(out, p)
		}
	}
	if out == nil && tenu > 0 {
		out = [][2]int{{t0, tenu}}
	}
	return out
}
