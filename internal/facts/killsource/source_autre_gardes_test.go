package killsource

// source_autre_gardes_test.go — une garde par test pour le temps 3b ([pass.runOtherSource]). Chaque test
// ne rejoue QUE le temps 3b, sans les temps qui le precedent : sinon un autre temps pourrait publier la
// ligne avant lui et masquer la garde retiree.
//
// Mutations, une par test : retirer `multOf(...) >= MultiplicityMax`, retirer `p.ctx.isBotSide(...)`,
// retirer `estNomDeRemplissage(vic)`, retirer `estNomDeRemplissage(kil)`, retirer `kil == e.killer` ET la garde `matchExact` (voir le dernier test).

import "testing"

// passe3bSeule : le temps 3b seul, sur le roster de [rosterAvecRemplissage] (indice 0 TUEUR, 1 VICTIME,
// 2 le nom de remplissage ?3, 3 le bot de relais) et une ligne du fil `feedKiller -> feedVictim` ecrite
// au paquet (1, 5).
func passe3bSeule(t *testing.T, feedKiller, feedVictim string, walk []candidate) *pass {
	t.Helper()
	pairs := []feedEvent{{timeMS: 1000, killer: feedKiller, victim: feedVictim,
		paquet: paquetID{chunk: 1, pidx: 5, ok: true}}}
	kf := &killFeed{names: []string{"TUEUR", "VICTIME"}, xuidDe: map[string]uint64{}, pairs: pairs}
	c := &decodeCtx{roster: rosterAvecRemplissage(t), feed: kf, opts: DefaultOptions()}
	p := &pass{ctx: c, byTime: map[int]Kill{}, botUsed: map[[3]int]bool{}, fantomes: map[int]bool{}}
	p.population(walk, nil, 0)
	p.runOtherSource()
	return p
}

// etatDeMort : un etat de mort au paquet (1, 5) de la ligne du fil, dont la victime et le tueur sont les
// indices donnes.
func etatDeMort(victime, tueur int) candidate {
	return candidate{chunk: 1, pidx: 5, bit: 10, ms: 1000, victim: victime, killer: tueur, tag: 0xda3b5ba4}
}

func TestSourceAutre_GardeDeMultiplicite(t *testing.T) {
	// Meme position de bit, meme tag, meme victime, dans deux paquets : la multiplicite vaut 2.
	autre := etatDeMort(1, 2)
	autre.pidx, autre.ms = 9, 50_000
	// Tueur = indice 2 (nom de remplissage) interdit ; on prend l indice 0 (TUEUR) comme tiers en
	// faisant crediter un autre tueur au fil.
	p := passe3bSeule(t, "AUTRE", "VICTIME", []candidate{etatDeMort(1, 0), autre})
	if p.otherStats.Published != 0 {
		t.Errorf("publie = %d : une position qui se repete (multiplicite %d) est un faux positif",
			p.otherStats.Published, 2)
	}
}

func TestSourceAutre_GardeDeBot(t *testing.T) {
	// L etat de mort nomme le bot de relais (indice 3) comme source : la population des bots a ses
	// propres temps, le temps 3b ne la prend jamais.
	p := passe3bSeule(t, "TUEUR", "VICTIME", []candidate{etatDeMort(1, 3)})
	if p.otherStats.Published != 0 {
		t.Errorf("publie = %d : un indice de bot est compte aux temps de bot", p.otherStats.Published)
	}
}

func TestSourceAutre_GardeDuNomDeRemplissage(t *testing.T) {
	for _, cas := range []struct {
		nom                  string
		feedKiller, feedVict string
		cd                   candidate
	}{
		{"tueur de l etat de mort sans nom", "TUEUR", "VICTIME", etatDeMort(1, 2)},
		{"victime sans nom", "TUEUR", "?3", etatDeMort(2, 1)},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			p := passe3bSeule(t, cas.feedKiller, cas.feedVict, []candidate{cas.cd})
			if p.otherStats.Published != 0 {
				t.Errorf("publie = %d : un nom de remplissage n est jamais publie", p.otherStats.Published)
			}
		})
	}
}

// La garde `kil == e.killer` et la garde du couple exact (`matchExact`) disent la meme chose ici : au
// paquet de la ligne du fil, un etat de mort qui nomme le tueur du fil apparie toujours EXACTEMENT cette
// ligne. Retirer UNE des deux laisse ce test vert ; il rougit quand on les retire TOUTES LES DEUX.
func TestSourceAutre_GardeDuTueurDuFil(t *testing.T) {
	// L etat de mort nomme comme tueur celui que le fil credite deja : ce n est pas une source
	// d un AUTRE joueur.
	p := passe3bSeule(t, "TUEUR", "VICTIME", []candidate{etatDeMort(1, 0)})
	if p.otherStats.Published != 0 {
		t.Errorf("publie = %d : le tueur de l etat de mort est celui du fil", p.otherStats.Published)
	}
}
