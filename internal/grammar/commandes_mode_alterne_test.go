package grammar

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// TestLeModeAlterneEstLeBitDeValeurHuit : le bit de valeur 8 des drapeaux tient le mode alternatif, seul ou avec d autres ;
// les bits de valeur 2 et 16 ne tiennent rien, et les comptes des commandes de mouvement ne le comptent pas. MUTATIONS : un
// autre bit, le mode compte comme un deplacement, un champ absent lu comme pose -> ROUGE.
func TestLeModeAlterneEstLeBitDeValeurHuit(t *testing.T) {
	hs, st, _ := plierLesCommandes([]paquetTC{
		{ts: 10, entrees: []EntreeDeControle{entreeDeBoutons(3, 0), entreeDeBoutons(5, 2|16)}},
		{ts: 20, entrees: []EntreeDeControle{entreeDeBoutons(3, 8), entreeDeBoutons(5, 0)}},
		{ts: 30, entrees: []EntreeDeControle{entreeDeBoutons(3, 8|1), entreeDeBoutons(5, 0)}},
		{ts: 40, entrees: []EntreeDeControle{entreeDeBoutons(3, ChampDeControleAbsent), entreeDeBoutons(5, 0)}},
	})
	mode := commandesDuGenre(hs, types.ControlAltMode)
	if len(mode) != 1 || mode[0].FilmIndex != 3 || mode[0].StartUS != 20 || mode[0].EndUS != 40 || mode[0].Entries != 2 {
		t.Fatalf("mode %+v, attendu la place 3 sur [20, 40), 2 entrees", mode)
	}
	if st.Move.Holds != 0 || st.Jump.Holds != 0 || st.Crouch.Holds != 1 {
		t.Errorf("comptes %+v, attendu le seul accroupi", st)
	}
}
