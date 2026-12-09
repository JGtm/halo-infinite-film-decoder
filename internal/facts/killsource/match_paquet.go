package killsource

// match_paquet.go — le test de source de la victime, au paquet de la ligne du fil.
//
// [decodeCtx.selfSourceOK] refuse tout tag sous 0x10000 dans la population `victime == tueur`
// ([damagetag.Strong]). Sa propre doc dit pourquoi c est un filet et non une mesure de verite : des tags
// reels vivent sous 0x10000 (`damagetag/data/labels.tsv` les liste avec leur classe : armes, degats
// globaux, inconnus). Deux d entre eux ont coute deux lignes du fil sur le parc de
// reference, chacune avec l etat de mort de la victime au paquet de la ligne du fil et rien d autre
// pour cette victime a cet endroit : un degat de collision (le sprite d eclaboussure, deja source de 25
// lignes publiees) et la grenade a plasma collee (72 lignes publiees). Les deux etaient comptees
// inexpliquees et leurs lignes ne sortaient jamais.
//
// Le test assoupli garde le discriminant de multiplicite et remplace la magnitude par le catalogue des
// degats ; il n est offert que lorsque l appariement vient de l identite de paquet : le repli de la
// fenetre garde le test de magnitude.
//
// LIMITE CONNUE : le catalogue admet TOUS les tags de la table, pas seulement les deux qu une mesure a
// justifies (`0000005f`, `0000d627`) ; les degats globaux et les inconnus sous 0x10000 y passent aussi.
// La ventilation des lignes publiees par tag et par classe se mesure par
// `TestVentilationSourceVictimeParTag` (paquet `replay`, etiquette `research`).

// selfSourceAuPaquet : les discriminants de source de la victime pour un candidat apparie au paquet
// meme de la ligne du fil — multiplicite sous le maximum, et un tag que le catalogue des degats nomme.
func (c *decodeCtx) selfSourceAuPaquet(cd candidate, mult map[multKey]int) bool {
	return multOf(mult, cd) < c.opts.MultiplicityMax && isCatalogued(cd.tag)
}
