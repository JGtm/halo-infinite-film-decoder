package killsource

import "github.com/JGtm/halo-infinite-film-decoder/damagetag"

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
// LE CATALOGUE SEUL ADMETTAIT TOUS LES TAGS DE LA TABLE ; [tagAdmisAuPaquet] les restreint. Mesure sur un
// parc de 1 462 films : les tags faibles reellement retenus par ces deux chemins sont `0000005f` (INCONNU, 84
// lignes, justifie), `0000d627` (GRENADE, 13, justifie), `0000d57e` (ARME, 10), `00000027` (DEGAT_GLOBAL, 2
// lignes sur 1 film) et `0000b2a5` (INCONNU, 1 ligne). Sous 0x10000, seuls passent donc `0000005f` et les
// classes ARME et GRENADE du catalogue ; un DEGAT_GLOBAL ou un INCONNU faible autre que `0000005f` est refuse
// (au plus 3 lignes du parc perdent ce repli). La ventilation des lignes publiees par tag et par classe se mesure par
// `TestVentilationSourceVictimeParTag` (paquet `replay`, etiquette `research`).

// selfSourceAuPaquet : les discriminants de source de la victime pour un candidat apparie au paquet
// meme de la ligne du fil — multiplicite sous le maximum, et un tag que le catalogue des degats nomme.
func (c *decodeCtx) selfSourceAuPaquet(cd candidate, mult map[multKey]int) bool {
	return multOf(mult, cd) < c.opts.MultiplicityMax && isCatalogued(cd.tag) && tagAdmisAuPaquet(cd.tag)
}

// tagInconnuJustifie : le seul tag INCONNU sous 0x10000 qu une mesure a justifie.
const tagInconnuJustifie uint32 = 0x0000005f

// tagAdmisAuPaquet est LE point de decision des tags faibles pour la source de la victime au paquet et le
// temps 3b : un tag fort passe, un tag faible passe s il est `0000005f` ou de classe ARME ou GRENADE.
func tagAdmisAuPaquet(tag uint32) bool {
	if damagetag.Strong(tag) || tag == tagInconnuJustifie {
		return true
	}
	l, ok := damagetag.Lookup(tag)
	return ok && (l.Class == damagetag.ClassArme || l.Class == damagetag.ClassGrenade)
}
