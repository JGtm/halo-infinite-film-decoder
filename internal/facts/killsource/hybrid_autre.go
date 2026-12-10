package killsource

// hybrid_autre.go — temps 3b : les morts dont la source appartient a UN AUTRE joueur que celui que le
// fil credite.
//
// CE QUE LES FILMS DISENT. Sur 21 films, 23 lignes du fil n etaient jamais publiees alors que le film
// ecrit la mort de la victime au paquet MEME de la ligne du fil (identite de paquet, pas la fenetre de
// 2,5 s) : l etat de mort nomme la bonne victime, un tag de degat catalogue a multiplicite 1, et un
// index de tueur qui n est PAS le tueur du fil. Ce temps ne lit AUCUNE equipe : la source est celle d un
// autre joueur que le tueur du fil, nomme par l etat de mort au paquet. Sur le parc, dans les 23, ce
// tueur etait un COEQUIPIER de la victime (equipes lues dans le registre du match) ; c est une
// observation, pas une condition de la regle. Sources : grenade a fragmentation (11),
// Bandit (5), grenade a plasma (3), roquette (2), Stalker Rifle (1), collision (1), et le fil credite
// l adversaire. Le critere fort (couple exact) ne peut pas les apparier, et le temps de la source de
// la victime (temps 3) ne prend que `victime == tueur`. C est le meme partage des deux verites que le
// temps 3, un pas plus loin : le fil garde son credit, l etat de mort donne la source, et `Diverges`
// dit qu ils different.
//
// LA GARDE EST LE PAQUET. Ce temps ne prend qu un etat de mort trouve au paquet que la ligne du fil
// porte elle-meme ; une ligne appariee par la seule fenetre reste non publiee. Il tourne apres les
// temps de bot, sur des instants que rien d autre n a publies, et un etat de mort qui apparie
// EXACTEMENT une ligne du fil n est jamais pris ici (cette ligne est la sienne).

// OriginOtherSource : la source appartient a un autre joueur que celui que le fil credite (l etat de
// mort nomme un tiers comme tueur). Apparie sur la VICTIME, au paquet de la ligne du fil.
const OriginOtherSource Origin = "source-autre-joueur"

// runOtherSource : temps 3b, voir l en-tete du fichier.
func (p *pass) runOtherSource() {
	for _, cd := range p.all {
		if cd.victim == cd.killer || p.ctx.isBotSide(cd.candidate) || !tagAdmisAuPaquet(cd.tag) {
			continue
		}
		e, parLaFenetre := p.ctx.matchVictim(cd.candidate)
		if e == nil || parLaFenetre {
			continue
		}
		if _, seen := p.byTime[e.timeMS]; seen {
			continue
		}
		if multOf(p.mult, cd.candidate) >= p.ctx.opts.MultiplicityMax {
			continue
		}
		vic, kil := p.ctx.roster.nameOfA(cd.victim, cd.ms), p.ctx.roster.nameOfA(cd.killer, cd.ms)
		if estNomDeRemplissage(vic) || estNomDeRemplissage(kil) || kil == e.killer {
			continue
		}
		if ex, _ := p.ctx.matchExact(cd.candidate); ex != nil {
			continue
		}
		p.otherStats.Population++
		p.otherStats.Matched++
		p.otherStats.Published++
		p.noterLigne(e.timeMS, false, &p.appar.Fenetre)
		p.byTime[e.timeMS] = p.ctx.buildKill(killDraft{timeMS: e.timeMS, victim: e.victim,
			killer: e.killer, inFeed: true, origin: OriginOtherSource, diverges: true}, cd)
	}
}
