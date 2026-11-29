package grammar

// film_context_fils.go — LE NOMBRE DE FILS PERMIS A UN DECODAGE.
//
// Le contexte porte le nombre de fils que les etapes parallelisables ont le droit d'employer. Il
// vaut 1 a la construction : un contexte que l'hote ne regle pas decode comme avant, dans le fil
// de l'appelant. Le plafond (nombre de coeurs, borne de la brique) n'est pas decide ici : l'hote
// le normalise avant d'appeler [FilmContext.PoserFils].

// PoserFils regle le nombre de fils permis ; une valeur inferieure a 1 se range a 1. A poser avant
// le premier balayage du film, depuis le fil qui possede le contexte.
//
// A deux fils ou plus, `n` est AUSSI LA BORNE DES FILS QUI CALCULENT EN MEME TEMPS, toutes sortes de fils
// confondues : le contexte porte un jeu de `n` jetons, dont la chaine principale (le fil qui pose) detient
// un d'avance. Un fil de calcul prend un jeton quand il commence ([FilmContext.SuivreLeCalcul], delta = 1),
// attend s'il n'y en a plus, et le rend quand il finit ou qu'il attend un autre fil (-1). Les ouvriers
// des pre-passages, la tache de fond et les deux voies du balayage partagent ainsi le MEME jeu, que les
// voies recoivent a leur derivation. A un fil, aucun jeton : aucune goroutine ne se lance.
func (c *FilmContext) PoserFils(n int) {
	if n < 1 {
		n = 1
	}
	c.fils = n
	c.jeu = nil
	if n > 1 {
		c.jeu = make(chan struct{}, n)
		for i := 1; i < n; i++ {
			c.jeu <- struct{}{}
		}
	}
}

// Fils rend le nombre de fils permis, au moins 1.
func (c *FilmContext) Fils() int {
	if c.fils < 1 {
		return 1
	}
	return c.fils
}

// SuivreLeCalcul signale qu'un fil de calcul commence (delta = 1) ou finit (-1). Chaque point de lancement du
// decodeur (l'assistant [executerEnParallele], la tache de fond et les voies du balayage de `replay`) l'appelle :
// +1 quand un fil commence a calculer, -1 quand il s'arrete ; l'appelant d'une jointure se compte -1 pendant
// qu'il attend, et +1 quand il reprend.
//
// C'est ICI que la borne des fils se tient ([FilmContext.PoserFils]) : +1 prend un jeton du jeu et attend
// s'il n'y en a plus, -1 le rend. Le suivi des tests, s'il y en a un, voit le fil compter APRES avoir obtenu
// son jeton et cesser de compter AVANT de le rendre : il mesure donc les fils qui calculent vraiment. Sans
// jeu ni suivi (le cas d'un fil), le cout est deux tests de nullite.
func (c *FilmContext) SuivreLeCalcul(delta int) {
	if c == nil {
		return
	}
	if delta > 0 && c.jeu != nil {
		<-c.jeu
	}
	if c.suivi != nil {
		c.suivi(delta)
	}
	if delta < 0 && c.jeu != nil {
		c.jeu <- struct{}{}
	}
}

// PoserLeSuiviDuCalcul installe `f` comme suivi du contexte (nil le retire). Reserve aux tests, qui
// comptent les fils : a poser avant la cuisson qu'il observe, depuis le fil qui possede le contexte. Les
// voies derivees ([FilmContext.Deriver]) ne le recoivent pas : elles ne lancent aucun fil.
func (c *FilmContext) PoserLeSuiviDuCalcul(f func(delta int)) {
	c.suivi = f
}
