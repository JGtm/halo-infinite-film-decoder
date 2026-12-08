package replay

import (
	"fmt"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// filmfacts_emplacements.go — LES EMPLACEMENTS DES ARMES DES IMAGES-CLES DANS LE COMPLEMENT DE LA SECTION 1 (schema des faits
// 35) : le blob des entrees porte les familles de chaque releve, le complement leur emplacement ([types.KeyframeLoadout.
// Emplacements]). Le nombre de releves, puis pour chacun, dans l ordre du blob, le nombre de ses emplacements et chaque rang ;
// un releve de la fenetre de bits en porte zero et se relit nil.

func encodeEmplacementsDesImagesCles(w *gwriter, ls []types.KeyframeLoadout) {
	w.u(uint64(len(ls)))
	for _, l := range ls {
		w.u(uint64(len(l.Emplacements)))
		for _, e := range l.Emplacements {
			w.u(uint64(e)) //nolint:gosec // rang d emplacement, 0..3
		}
	}
}

// decodeEmplacementsDesImagesCles relit les emplacements sur les releves deja relus du blob ; un nombre de releves different
// de celui du blob est une erreur du flux.
func decodeEmplacementsDesImagesCles(r *greader, ls []types.KeyframeLoadout) {
	n := r.compte(1)
	if r.err == nil && n != len(ls) {
		r.err = fmt.Errorf("keyframe loadout emplacements: %d record(s), %d in the input blob", n, len(ls))
	}
	for k := 0; k < n && r.err == nil; k++ {
		ne := r.compte(1)
		for j := 0; j < ne && r.err == nil; j++ {
			ls[k].Emplacements = append(ls[k].Emplacements, int(r.u())) //nolint:gosec // rang ecrit depuis un int
		}
	}
}
