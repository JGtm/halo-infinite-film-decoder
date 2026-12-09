package killsource

// index_motif_deplace.go — un joueur que la replication fait passer d un index a un autre pendant le
// film a DEPLACE, il ne s est pas contredit.
//
// CE QUE LE FILM DIT, MESURE SUR UN FILM A 21 SIEGES DE TABLE, 4 BOTS ET 6 ARRIVANTS EN COURS. Le motif
// de chaque xuid, lu chunk par chunk (35 chunks), donne un seul index pour 24 des 26 xuids nommes. Les
// deux autres changent d index UNE OU DEUX FOIS et ne reviennent jamais : l un lit 4 au chunk 3 puis 27
// du chunk 4 a la fin ; l autre lit 26 au chunk 3, 4 aux chunks 4 a 6, puis 28 du chunk 7 a la fin.
// L index 4 est le siege d un joueur lu aux chunks 1 et 2 seulement et nomme par aucune ligne du fil :
// le jeu a reutilise le siege d un joueur parti. Aucun chunk ne lit deux xuids au meme index. Les
// premieres lignes du fil des deux joueurs viennent apres leur dernier deplacement (117 s et 233 s).
// [indexParMotif.refuserSiElleSeContredit] comptait les deux comme des desaccords et jetait TOUTES les
// lectures du motif du film : il ne restait qu un index libre pour six arrivants, la marge de bijection
// tombait a 0 et les 181 kills du match n etaient plus publiables ligne par ligne.
//
// LA REGLE. Un xuid lu a plusieurs index dont les lectures, dans l ordre des chunks, forment UNE SEULE
// PLAGE CONTIGUE par index (l index ne revient jamais apres avoir change) s est deplace : il garde
// l index de sa DERNIERE plage, celui qu il tient a la fin du film, et le deplacement est compte
// (`deplaces`) au lieu d un desaccord. Un xuid dont les lectures s entrecroisent (A, B, A) reste un
// desaccord, et le refus du film entier s applique toujours a lui, comme la regle de collision de
// [indexParMotif.retenir] (tous les xuids a 0).

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar/weaponv3"
)

// garderLIndexFinalDesDeplaces reecrit, dans `vus`, les lectures de chaque xuid deplace : il ne garde
// que son index final. Rend le nombre de xuids deplaces.
func garderLIndexFinalDesDeplaces(f *film, vus map[uint64]map[int]int) int {
	var plusieurs []uint64
	for x, par := range vus {
		if len(par) > 1 {
			plusieurs = append(plusieurs, x)
		}
	}
	if len(plusieurs) == 0 {
		return 0
	}
	suites := lecturesParChunk(f, plusieurs)
	deplaces := 0
	for _, x := range plusieurs {
		final, ok := indexFinalDUnDeplacement(suites[x])
		if !ok {
			continue
		}
		vus[x] = map[int]int{final: vus[x][final]}
		deplaces++
	}
	return deplaces
}

// lecturesParChunk : l index que chaque chunk de replication donne a chaque xuid, dans l ordre des
// chunks. Memes chunks et meme resolveur que [grammar.LecturesDuMotifDesXUID] : le premier chunk (le
// registre) n y entre pas, le dernier (les temps forts) non plus.
func lecturesParChunk(f *film, xuids []uint64) map[uint64][]int {
	out := make(map[uint64][]int, len(xuids))
	nums := grammar.FilmChunkNumbers(f.src)
	if len(nums) < 2 {
		return out
	}
	for _, n := range nums[:len(nums)-1] {
		raw, _, ok := grammar.FilmChunkAt(f.src, n)
		if !ok {
			continue
		}
		got := weaponv3.ResolveXuidToPI(xuids, raw)
		for _, x := range xuids {
			if pi, ok := got[x]; ok {
				out[x] = append(out[x], pi)
			}
		}
	}
	return out
}

// indexFinalDUnDeplacement : le dernier index d une suite de lectures dont chaque index forme une
// seule plage contigue. Faux quand un index revient apres un autre (lectures entrecroisees).
func indexFinalDUnDeplacement(suite []int) (int, bool) {
	if len(suite) == 0 {
		return 0, false
	}
	vus := map[int]bool{suite[0]: true}
	for i := 1; i < len(suite); i++ {
		if suite[i] == suite[i-1] {
			continue
		}
		if vus[suite[i]] {
			return 0, false
		}
		vus[suite[i]] = true
	}
	return suite[len(suite)-1], true
}
