package replay

import "github.com/JGtm/halo-infinite-film-decoder/damageeffects"

// document_hits_categorie.go — LA CATEGORIE D'UNE TOUCHE.

// categoriesDesTouches rend la categorie de chaque touche : plusieurs messages de degat du meme auteur sur la meme victime au meme
// instant forment UNE touche ([cleDeTouche]), et sa categorie est la PREMIERE non nulle du groupe, dans l'ordre du film. Elle ne
// depend donc pas de l'ordre des messages quand l'un d'eux n'en porte pas ; chaque ligne `damage[]` garde la sienne. Un groupe sans
// categorie n'a pas d'entree.
func categoriesDesTouches(msgs []messageEtPoints) map[cleDeTouche]string {
	out := map[cleDeTouche]string{}
	for _, m := range msgs {
		d := m.d
		if d.Joueur < 0 || !d.ATag || !d.AVictime || !damageeffects.EstUneTouche(d.Tag) {
			continue
		}
		cle := cleDeTouche{int(d.Joueur), d.Victime, d.TS}
		if _, deja := out[cle]; deja {
			continue
		}
		if nom := nomDeLaCategorieDuDegat(d); nom != "" {
			out[cle] = nom
		}
	}
	return out
}
