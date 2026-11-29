package replay

// film_scan_attente.go — L ATTENTE DE LA CHAINE PRINCIPALE, QUI RENDT SON JETON DE CALCUL.
//
// Le nombre de fils qui calculent est borne par le jeu de jetons du contexte ([grammar.FilmContext.PoserFils]) : la
// chaine principale en detient un. Quand elle attend une valeur de la tache de fond ou d une voie, ou la fin de l une
// d elles, elle ne calcule pas : elle rend son jeton pour qu un fil qui travaille s en serve, et le reprend avant de
// continuer. Sans cela, la chaine endormie ferait perdre un fil au jeu pendant toute l attente.

import "github.com/JGtm/halo-infinite-film-decoder/internal/grammar"

// attendreEnRendantLeJeton attend que `pret` se ferme. Une valeur deja prete se rend sans toucher au jeu ; sinon le fil
// appelant (la chaine principale) rend son jeton pendant l attente et le reprend ensuite.
func attendreEnRendantLeJeton(fc *grammar.FilmContext, pret <-chan struct{}) {
	select {
	case <-pret:
		return
	default:
	}
	fc.SuivreLeCalcul(-1)
	<-pret
	fc.SuivreLeCalcul(1)
}
