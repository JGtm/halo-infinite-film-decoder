package killsource

// roster_second_indice.go — un joueur que la table du film assoit a un index et que la replication
// ecrit a un autre.
//
// CE QUE LE FILM DIT, MESURE SUR UN FILM A 8 HUMAINS (SIEGES DE TABLE 0..7). La table du premier chunk
// assoit un joueur a l index 2. Le motif de son xuid le lit a l index 8 dans tous les chunks de
// replication qui le portent (0 desaccord sur le film). Aucun etat de mort du film ne nomme l index 2
// (le controle du fil le compte `Silent`), et les 16 lignes du fil qui l impliquent (13 morts, 3 kills)
// ont chacune un etat de mort catalogue a multiplicite 1, a 0 a 3 ms de la ligne, avec l autre joueur du
// fil a l autre bout et l index 8 a son bout. Avant cette regle, la lecture du motif etait refusee comme
// nom en double (`MotifDuplicate`), l index 8 restait hors de la borne du roster (nPlay 8) et les 16
// lignes n etaient pas publiees. Le film ecrit l index que le jeu donne a un joueur qui revient ; la
// table garde le siege avec lequel il a ouvert le match.
//
// LA REGLE. Une lecture unanime du motif (le refus du film entier au moindre desaccord s applique
// d abord, [indexParMotif.refuserSiElleSeContredit]) qui nomme un joueur que la TABLE assoit deja, a un
// index que rien d autre ne tient, donne a ce joueur ce second index. Le siege de la table est garde :
// la table n est pas corrigee, et les deux lectures ne se contredisent plus une fois que les deux
// index portent le meme nom. Seul un siege de la table qualifie : le successeur d un bot ou un autre
// epinglage par le motif reste un doublon refuse, comme avant.

// copierLesXUID : une copie de la carte « gamertag du fil vers xuid » pour [Result.FeedXUIDs], pour
// qu un appelant ne puisse pas ecrire dans la carte du decodage.
func copierLesXUID(m map[string]uint64) map[string]uint64 {
	out := make(map[string]uint64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// epinglerUnSecondIndice donne `idx` au joueur de la position de nom `pos` quand ce joueur tient un
// siege lu dans la table du film. Dit s il l a fait.
func (r *roster) epinglerUnSecondIndice(idx, pos int) bool {
	if _, pris := r.pin[idx]; pris || idx < 0 || idx >= 32 {
		return false
	}
	assis := false
	for i, p := range r.pin {
		if p == pos && r.seatPin[i] {
			assis = true
			break
		}
	}
	if !assis {
		return false
	}
	r.pin[idx] = pos
	r.motifPin[idx] = true
	r.table.MotifSecondIndex++
	if idx+1 > r.nPlay {
		r.nPlay = idx + 1
	}
	return true
}
