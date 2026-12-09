package replay

import (
	"fmt"
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Armes du jeu, en identifiants du catalogue (le tag en haut, la variante en bas).
const (
	armeEpee       = 0x4ff3937e42c9679f
	armeCalcineur  = 0x2ac9c2ff42c9679f
	armeCremateur  = 0x230447b142c9679f
	armeMangler    = 0x80977ba542c9679f
	armePlasma     = 0xc354294642c9679f
	armeMarteau    = 0x841ac5e542c9679f
	armeRayonBilan = 0xa0955e9e42c9679f
)

// lesTirsDeTest compte les tirs de `fire` sur un axe de `frames` frames de `pas` microsecondes, un roster dont les humains A, B et C
// tiennent les index 0, 1 et 2 tout le film et le bot l'index 3.
func lesTirsDeTest(fire []grammar.FireEvent, in HitInput, frames int, pas uint64) (armesDuBilan, bilanDesTirs) {
	roster := []RosterEntry{
		{XUID: xuidA, FilmIndex: 0, Presence: presenceDesActions(0, frames-1)},
		{XUID: xuidB, FilmIndex: 1, Presence: presenceDesActions(0, frames-1)},
		{XUID: xuidC, FilmIndex: 2, Presence: presenceDesActions(0, frames-1)},
		{FilmIndex: 3, Bot: true, Bid: "bid(7.0)", Presence: presenceDesActions(0, frames-1)},
	}
	r := resolveurDeTouches{humains: humainsParIndex(roster), bots: botsDuRoster(roster),
		axe: axeDeFrames{origin: origineDesActions, step: pas, frames: frames}}
	for i := range in.Creations {
		r.tracks = append(r.tracks, Track{Slot: uint32(i) + 900, XUID: xuidA})
	}
	r.tracks = append(r.tracks, Track{Slot: 512, XUID: xuidA, StartFrame: 0, EndFrame: frames})
	armes, bilan := armesDuBilan{}, bilanDesTirs{}
	compterLesTirs(fire, r, in, bilan, armes)
	for cle, m := range armes {
		for tag, a := range m {
			if n := m.tirsJusqua(math.MaxUint64, func(autre uint32) bool { return autre != tag }); n != a.shots {
				panic(fmt.Sprintf("%s, arme %08x : %d tirs dates pour %d tirs (chaque regle date ses tirs)", cle, tag, n, a.shots))
			}
		}
	}
	return armes, bilan
}

func tirsDeLArme(armes armesDuBilan, cle string, id uint64) (tirs, approx int) {
	if a := armes[cle][tagDeLArme(id)]; a != nil {
		return a.shots, a.shotsApprox
	}
	return 0, 0
}

// TestUnTirEcritEstUnTirSousSonArme : chaque tir ecrit compte un tir sous l'arme du tir ; un trou de numerotation de la meme unite (des tirs
// que le film n'ecrit pas) va a l'arme du tir qui le revele ; le total est la somme des sauts.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ranger les tirs sous la derniere arme du joueur ; perdre le trou ; compter les evenements.
func TestUnTirEcritEstUnTirSousSonArme(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDeLaFrame(1), armeMA40), tirDeTest(0, 2, instantDeLaFrame(2), armeMA40),
		tirDeTest(0, 6, instantDeLaFrame(3), armeBR75), // 3 tirs non ecrits (3, 4, 5) revelees par le BR75
	}
	armes, _ := lesTirsDeTest(fire, HitInput{}, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(armes, xuidA, armeMA40); n != 2 || ap != 0 {
		t.Errorf("MA40 : %d tirs (%d approximatifs), attendu 2 et 0", n, ap)
	}
	if n, _ := tirsDeLArme(armes, xuidA, armeBR75); n != 4 {
		t.Errorf("BR75 : %d tirs, attendu 4 (le sien et le trou de 3)", n)
	}
	if armes[xuidA].total() != 6 {
		t.Errorf("total %d, attendu 6 : la numerotation", armes[xuidA].total())
	}
}

// TestLEpeeNAAucunTir : un tir ecrit de l'Epee ne compte ni tir ni evenement de tir.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter le tir de l'Epee.
func TestLEpeeNAAucunTir(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(0, 1, instantDeLaFrame(1), armeEpee), tirDeTest(0, 2, instantDeLaFrame(2), armeMA40)}
	armes, bilan := lesTirsDeTest(fire, HitInput{}, finDesActions, pasDesActions)
	if n, _ := tirsDeLArme(armes, xuidA, armeEpee); n != 0 {
		t.Errorf("Epee : %d tirs, attendu 0", n)
	}
	if bilan[xuidA].ShotEvents != 1 {
		t.Errorf("%d evenements de tir, attendu 1 (celui du MA40)", bilan[xuidA].ShotEvents)
	}
}

// TestLeCalcineurCompteSesProjectiles : un tir ecrit du Calcineur compte les projectiles par tir du canon (6) ; une arme a un projectile
// compte ses tirs.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne pas multiplier ; multiplier toutes les armes.
func TestLeCalcineurCompteSesProjectiles(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDeLaFrame(1), armeCalcineur), tirDeTest(0, 2, instantDeLaFrame(2), armeCalcineur), tirDeTest(0, 3, instantDeLaFrame(3), armeMA40),
	}
	armes, _ := lesTirsDeTest(fire, HitInput{}, finDesActions, pasDesActions)
	if n, _ := tirsDeLArme(armes, xuidA, armeCalcineur); n != 12 {
		t.Errorf("Calcineur : %d tirs, attendu 12 (2 tirs ecrits, 6 projectiles)", n)
	}
	if n, _ := tirsDeLArme(armes, xuidA, armeMA40); n != 1 {
		t.Errorf("MA40 : %d tirs, attendu 1", n)
	}
}

// TestLesTirsDeLaQueueDuFilmNeComptentPas : un tir ecrit a partir de la fin du film moins la queue (7,557 s) n'est ni un tir ni un
// evenement de tir, quel que soit le mode ; un film aussi court que la queue n'en retranche rien.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne pas couper ; couper un film court ; couper un tir d'avant la queue.
func TestLesTirsDeLaQueueDuFilmNeComptentPas(t *testing.T) {
	const frames, pas = 1000, 33_000 // 33 s : la queue commence a 25,443 s, soit la frame 771
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, origineDesActions+770*pas, armeMA40), tirDeTest(0, 2, origineDesActions+772*pas, armeMA40), tirDeTest(0, 3, origineDesActions+990*pas, armeMA40),
	}
	armes, bilan := lesTirsDeTest(fire, HitInput{}, frames, pas)
	if n, _ := tirsDeLArme(armes, xuidA, armeMA40); n != 1 || bilan[xuidA].ShotEvents != 1 {
		t.Errorf("%d tir(s), %d evenement(s) : attendu 1 et 1 (seul le tir d'avant la queue)", n, bilan[xuidA].ShotEvents)
	}
	court, _ := lesTirsDeTest(fire[:1], HitInput{}, 100, 16_000)
	if n, _ := tirsDeLArme(court, xuidA, armeMA40); n != 1 {
		t.Errorf("film court : %d tir(s), attendu 1", n)
	}
}

// TestLeRayonReprendLeSautQueSaRafaleRecouvre : le saut de numerotation que les evenements d'une autre arme revelent passe au Rayon quand
// une rafale du Rayon recouvre l'intervalle ; sans rafale, il reste a l'arme qui le revele. Le tir du Rayon est approximatif tant que le
// chargeur ne l'a pas confirme.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : laisser le saut a l'arme tenue ; deplacer un saut qu'aucune rafale ne recouvre.
func TestLeRayonReprendLeSautQueSaRafaleRecouvre(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDeLaFrame(1), armeMA40), tirDeTest(0, 21, instantDeLaFrame(30), armeMA40), // 19 tirs non ecrits entre les deux
		tirDeTest(1, 1, instantDeLaFrame(1), armeMA40), tirDeTest(1, 21, instantDeLaFrame(30), armeMA40), // pareil pour B, sans rafale
	}
	in := HitInput{Bursts: []FireBurst{{T0: 5, T1: 20, Slot: 512, Weapon: "0xA0955E9E"}}}
	armes, _ := lesTirsDeTest(fire, in, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(armes, xuidA, armeRayonBilan); n != 19 || ap != 19 {
		t.Errorf("Rayon de A : %d tirs (%d approximatifs), attendu 19 et 19", n, ap)
	}
	if n, _ := tirsDeLArme(armes, xuidA, armeMA40); n != 2 {
		t.Errorf("MA40 de A : %d tirs, attendu 2", n)
	}
	if n, _ := tirsDeLArme(armes, xuidB, armeMA40); n != 21 {
		t.Errorf("MA40 de B : %d tirs, attendu 21 : aucune rafale ne recouvre son saut", n)
	}
}

func creationDocDeTest(t int, tag, createur string) ProjectileCreation {
	return ProjectileCreation{T: t, Tag: tag, Attacker: createur, By: 512}
}

// TestLeMarteauCompteSesProjectilesSecondaires : un tir du Marteau par projectile secondaire cree ; les tetes ne comptent pas ; un secondaire
// sans createur se rattache a l'unique tete en vol, et reste a personne quand deux tetes de createurs differents volent.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter les tetes ; perdre le secondaire sans createur ; le rattacher quand deux createurs sont possibles.
func TestLeMarteauCompteSesProjectilesSecondaires(t *testing.T) {
	fin := func(n int) *int { return &n }
	tete := creationDocDeTest(10, "8f27d0e1", xuidA)
	tete.End = fin(20)
	in := HitInput{CreationsLues: true, Creations: []ProjectileCreation{
		tete,
		creationDocDeTest(12, "7d4f5d49", xuidA), creationDocDeTest(12, "3ada37b4", xuidA), creationDocDeTest(13, "f412c759", xuidA),
		creationDocDeTest(14, "35e3733d", ""),    // sans createur : la tete de A vole encore
		creationDocDeTest(15, "572976be", xuidA), // une balle : aucun role
	}}
	armes, _ := lesTirsDeTest(nil, in, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(armes, xuidA, armeMarteau); n != 4 || ap != 0 {
		t.Errorf("Marteau de A : %d tirs (%d approximatifs), attendu 4 et 0", n, ap)
	}
	deux := HitInput{CreationsLues: true, Creations: []ProjectileCreation{
		creationDocDeTest(10, "8f27d0e1", xuidA), creationDocDeTest(10, "8f27d0e1", xuidB), creationDocDeTest(12, "7d4f5d49", ""),
	}}
	armes, _ = lesTirsDeTest(nil, deux, finDesActions, pasDesActions)
	nA, _ := tirsDeLArme(armes, xuidA, armeMarteau)
	nB, _ := tirsDeLArme(armes, xuidB, armeMarteau)
	if nA+nB != 0 {
		t.Errorf("deux tetes de createurs differents : %d tir(s) rattache(s), attendu 0", nA+nB)
	}
}

// TestLeCrematorEtLeDechiqueteurCompteSesProjectiles : un tir par projectile cree, a la place des tirs ecrits ; sans couche lue, ou sans
// creation alors que des tirs sont ecrits, les tirs ecrits restent et sont approximatifs.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : garder les tirs ecrits en plus des projectiles ; ne pas marquer le repli ; compter une creation
// d'un autre joueur.
func TestLeCrematorEtLeDechiqueteurCompteSesProjectiles(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDeLaFrame(1), armeCremateur), tirDeTest(0, 2, instantDeLaFrame(2), armeCremateur),
		tirDeTest(0, 3, instantDeLaFrame(3), armeMangler), tirDeTest(0, 4, instantDeLaFrame(4), armeMangler),
		tirDeTest(1, 1, instantDeLaFrame(1), armeMangler),
	}
	in := HitInput{CreationsLues: true, Creations: []ProjectileCreation{
		creationDocDeTest(1, "218acc87", xuidA), creationDocDeTest(5, "95c04ef6", xuidA), creationDocDeTest(6, "95c04ef6", xuidA), creationDocDeTest(7, "83314c19", xuidB),
		creationDocDeTest(3, "8e6cdd9c", xuidA), creationDocDeTest(3, "8e6cdd9c", xuidA), creationDocDeTest(3, "3ca42f5d", xuidA),
	}}
	armes, _ := lesTirsDeTest(fire, in, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(armes, xuidA, armeCremateur); n != 3 || ap != 0 {
		t.Errorf("Cremateur de A : %d tirs (%d approximatifs), attendu 3 (un primaire, deux secondaires)", n, ap)
	}
	if n, _ := tirsDeLArme(armes, xuidA, armeMangler); n != 3 {
		t.Errorf("Dechiqueteur de A : %d tirs, attendu 3 projectiles (et non 2 tirs ecrits)", n)
	}
	if n, ap := tirsDeLArme(armes, xuidB, armeMangler); n != 1 || ap != 1 {
		t.Errorf("Dechiqueteur de B : %d tirs (%d approximatifs), attendu 1 et 1 : un tir ecrit, aucun projectile lu", n, ap)
	}
	if n, ap := tirsDeLArme(armes, xuidB, armeCremateur); n != 1 || ap != 0 {
		t.Errorf("Cremateur de B : %d tirs (%d approximatifs), attendu 1 et 0 : un primaire cree, aucun tir ecrit", n, ap)
	}
	sans, _ := lesTirsDeTest(fire, HitInput{}, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(sans, xuidA, armeCremateur); n != 2 || ap != 2 {
		t.Errorf("sans couche : Cremateur %d tirs (%d approximatifs), attendu 2 et 2", n, ap)
	}
}

// TestLePlasmaCompteUnTirParProjectileCree : un tir isole qui cree 8 projectiles compte 8 tirs, un tir de rafale qui n'en cree aucun en compte 1,
// un projectile sans tir ecrit proche compte un tir.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter les tirs ecrits seuls ; rattacher les projectiles a un tir trop loin ; perdre le projectile
// sans tir.
func TestLePlasmaCompteUnTirParProjectileCree(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDeLaFrame(10), armePlasma),                                                    // isole : 8 projectiles
		tirDeTest(0, 2, instantDeLaFrame(50), armePlasma), tirDeTest(0, 3, instantDeLaFrame(54), armePlasma), // rafale : aucun projectile
	}
	var creations []ProjectileCreation
	for range 8 {
		creations = append(creations, creationDocDeTest(10, "8940e23c", xuidA))
	}
	creations = append(creations, creationDocDeTest(90, "8940e23c", xuidA)) // aucun tir ecrit a cote
	armes, _ := lesTirsDeTest(fire, HitInput{CreationsLues: true, Creations: creations}, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(armes, xuidA, armePlasma); n != 8+1+1+1 || ap != 0 {
		t.Errorf("Plasma : %d tirs (%d approximatifs), attendu 11 : 8 + 1 + 1 pour la rafale, +1 pour le projectile sans tir", n, ap)
	}
}

// TestLesTirsDUnBotSontApproximatifsEtAPart : un bot du roster a sa fiche, sans identifiant de joueur, et tous ses tirs sont approximatifs.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ignorer les tirs d'un index sans humain ; ne pas marquer le bot.
func TestLesTirsDUnBotSontApproximatifsEtAPart(t *testing.T) {
	fire := []grammar.FireEvent{tirDeTest(3, 1, instantDeLaFrame(1), armeMA40), tirDeTest(3, 2, instantDeLaFrame(2), armeMA40)}
	armes, bilan := lesTirsDeTest(fire, HitInput{}, finDesActions, pasDesActions)
	cle := "bot:bid(7.0)"
	if s := bilan[cle]; s == nil || !s.Bot || s.Bid != "bid(7.0)" || s.XUID != "" || s.ShotEvents != 2 {
		t.Fatalf("fiche du bot %+v", s)
	}
	if n, _ := tirsDeLArme(armes, cle, armeMA40); n != 2 {
		t.Errorf("tirs du bot : %d, attendu 2", n)
	}
	stats := arreterLesBilans(bilan, armes, true, &HitCoverage{}, nil)
	if len(stats) != 1 || stats[0].Sufficient || stats[0].Weapons[0].ShotsApprox != 2 {
		t.Errorf("bilan %+v : un bot est approximatif en entier et jamais suffisant", stats)
	}
}

// TestLaCouvertureIgnoreLeRayonEtLesArmesACompteParRole : la couverture se mesure sur les armes dont le film ecrit chaque tir. Un joueur au
// Rayon (19 coups sans tir ecrit) et au MA40 (2 tirs ecrits, tous ecrits) a une couverture de 1 et reste suffisant ; un joueur qui ne tire
// qu'au Calcineur n'a aucune arme ordinaire : couverture 0, jamais suffisant.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : diviser les evenements de tir par tous les tirs (le Rayon fait tomber la couverture) ; compter le
// Calcineur parmi les armes ordinaires ; juger suffisant un joueur sans arme ordinaire.
func TestLaCouvertureIgnoreLeRayonEtLesArmesACompteParRole(t *testing.T) {
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDeLaFrame(1), armeMA40), tirDeTest(0, 21, instantDeLaFrame(30), armeMA40), // 19 tirs non ecrits : le Rayon
		tirDeTest(1, 1, instantDeLaFrame(1), armeCalcineur), tirDeTest(1, 2, instantDeLaFrame(2), armeCalcineur),
	}
	in := HitInput{Bursts: []FireBurst{{T0: 5, T1: 20, Slot: 512, Weapon: "0xA0955E9E"}}}
	armes, bilan := lesTirsDeTest(fire, in, finDesActions, pasDesActions)
	for _, cle := range []string{xuidA, xuidB} {
		bilan[cle].Messages = 2
		for _, a := range armes[cle] {
			a.hits = 1
		}
	}
	armes[xuidA][tagDeLArme(armeRayonBilan)].hits = 1 // un joueur a deux touches : MA40 et Rayon
	stats := arreterLesBilans(bilan, armes, true, &HitCoverage{}, nil)
	var a, b *ShotStat
	for i := range stats {
		switch stats[i].XUID {
		case xuidA:
			a = &stats[i]
		case xuidB:
			b = &stats[i]
		}
	}
	if a == nil || b == nil {
		t.Fatalf("bilan %+v : fiches A et B attendues", stats)
	}
	if a.Coverage != 1 || !a.Sufficient {
		t.Errorf("A (Rayon et MA40) : couverture %.3f, suffisant %v, attendu 1 et vrai : le Rayon ne compte pas dans la couverture", a.Coverage, a.Sufficient)
	}
	if b.Coverage != 0 || b.Sufficient {
		t.Errorf("B (Calcineur seul) : couverture %.3f, suffisant %v, attendu 0 et faux : aucune arme ordinaire", b.Coverage, b.Sufficient)
	}
}

// TestTotalDesTouchesNeDependPasDeLOrdreDeLaTable : le total des touches d'un joueur se somme dans l'ordre des tags, donc ne change pas d'un
// passage a l'autre (l'arrondi du total decide de la suffisance).
func TestTotalDesTouchesNeDependPasDeLOrdreDeLaTable(t *testing.T) {
	m := armesDuJoueur{}
	attendu := 0.0
	for tag := uint32(1); tag <= 40; tag++ {
		h := 0.1*float64(tag) + 1e-9*float64(tag*tag%7)
		if tag%5 == 0 {
			h = 1e8 * float64(tag)
		}
		m[tag] = &armeDuBilan{hits: h}
		attendu += h
	}
	for i := 0; i < 200; i++ {
		if got := m.totalDesTouches(); got != attendu {
			t.Fatalf("passage %d : %v, attendu %v (somme dans l'ordre des tags)", i, got, attendu)
		}
	}
}

// TestUneTeteDeBotEnVolRendLeSecondaireAPersonne : la tete d'un bot (creation sans xuid) ou d'un lanceur inconnu, encore en vol, rend le
// rattachement ambigu : le secondaire sans createur n'est a personne, meme quand la tete d'un humain vole aussi. Sans autre tete que la
// sienne, un secondaire sans createur reste a l'humain.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ignorer une tete sans xuid ; rattacher a l'humain parce qu'il est le seul a avoir un xuid ; compter
// une tete de bot terminee comme en vol.
func TestUneTeteDeBotEnVolRendLeSecondaireAPersonne(t *testing.T) {
	fin := func(n int) *int { return &n }
	teteHumain := creationDocDeTest(10, "8f27d0e1", xuidA)
	teteHumain.End = fin(20)
	teteBot := creationDocDeTest(11, "8f27d0e1", "") // un bot : un slot, aucun xuid
	teteBot.End = fin(20)
	teteInconnue := ProjectileCreation{T: 11, Tag: "8f27d0e1", End: fin(20)} // aucun lanceur nomme
	secondaire := creationDocDeTest(14, "35e3733d", "")
	for nom, autre := range map[string]ProjectileCreation{"bot": teteBot, "lanceur inconnu": teteInconnue} {
		in := HitInput{CreationsLues: true, Creations: []ProjectileCreation{teteHumain, autre, secondaire}}
		armes, _ := lesTirsDeTest(nil, in, finDesActions, pasDesActions)
		if n, _ := tirsDeLArme(armes, xuidA, armeMarteau); n != 0 {
			t.Errorf("%s : %d tir(s) du Marteau a A, attendu 0 : la tete de l'autre vole encore", nom, n)
		}
	}
	// la tete du bot est finie quand le secondaire sort : celle de l'humain vole seule
	teteBot.End = fin(12)
	in := HitInput{CreationsLues: true, Creations: []ProjectileCreation{teteHumain, teteBot, secondaire}}
	armes, _ := lesTirsDeTest(nil, in, finDesActions, pasDesActions)
	if n, _ := tirsDeLArme(armes, xuidA, armeMarteau); n != 1 {
		t.Errorf("tete du bot finie : %d tir(s) a A, attendu 1", n)
	}
	// la seule tete en vol est celle du bot : le secondaire n'est a personne, et aucun joueur fantome n'est cree
	seule := HitInput{CreationsLues: true, Creations: []ProjectileCreation{teteBot, secondaire}}
	seule.Creations[0].End = fin(20)
	armes, _ = lesTirsDeTest(nil, seule, finDesActions, pasDesActions)
	if len(armes) != 0 {
		t.Errorf("tete de bot seule : armes %v, attendu aucun joueur", armes)
	}
}

// TestLePlasmaSansTirEcritACaLigneDArme : un joueur dont les projectiles de plasma n'ont aucun tir ecrit a sa ligne d'arme, un tir par
// projectile cree ; un joueur qui a un tir ecrit garde le compte du test precedent.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne pas creer la ligne de l'arme ; la creer avec un tir par joueur et non par projectile.
func TestLePlasmaSansTirEcritACaLigneDArme(t *testing.T) {
	var creations []ProjectileCreation
	for range 3 {
		creations = append(creations, creationDocDeTest(10, "8940e23c", xuidB))
	}
	creations = append(creations, creationDocDeTest(30, "8940e23c", xuidB))
	fire := []grammar.FireEvent{tirDeTest(0, 1, instantDeLaFrame(10), armePlasma)} // A tire du plasma ; B n'a aucun tir ecrit
	armes, _ := lesTirsDeTest(fire, HitInput{CreationsLues: true, Creations: creations}, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(armes, xuidB, armePlasma); n != 4 || ap != 0 {
		t.Errorf("Plasma de B sans tir ecrit : %d tirs (%d approximatifs), attendu 4 et 0", n, ap)
	}
	if n, _ := tirsDeLArme(armes, xuidA, armePlasma); n != 1 {
		t.Errorf("Plasma de A : %d tirs, attendu 1 (son tir ecrit)", n)
	}
}

// TestUnMessageDeTirSansUniteNEstPasUnTir : un message de tir qui ne nomme pas d'unite n'est pas un tir. Son numero ne vient pas de la
// numerotation du tireur (film temoin du 2026-12-09 : +37 puis +222 pour trois tirs reels) : il ne compte ni tir, ni saut, et ne deplace pas
// la tete de la numerotation.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter le message sans unite ; lui laisser deplacer la numerotation.
func TestUnMessageDeTirSansUniteNEstPasUnTir(t *testing.T) {
	sansUnite := tirDeTest(0, 40, instantDeLaFrame(2), armeBR75)
	sansUnite.Unit = grammar.UnitRef{}
	fire := []grammar.FireEvent{
		tirDeTest(0, 1, instantDeLaFrame(1), armeMA40), tirDeTest(0, 2, instantDeLaFrame(2), armeMA40), sansUnite,
		tirDeTest(0, 3, instantDeLaFrame(3), armeMA40),
	}
	armes, _ := lesTirsDeTest(fire, HitInput{}, finDesActions, pasDesActions)
	if n, ap := tirsDeLArme(armes, xuidA, armeMA40); n != 3 || ap != 0 {
		t.Errorf("MA40 : %d tirs (%d approximatifs), attendu 3 (0)", n, ap)
	}
	if n, _ := tirsDeLArme(armes, xuidA, armeBR75); n != 0 {
		t.Errorf("BR75 : %d tirs, attendu 0 (le message sans unite)", n)
	}
}

// TestUnMessageDeTirDOuneArmeInconnueNEstPasUnTir : un message de tir dont l'arme n'est pas une arme du jeu (son tag `weap`, le haut de
// l'identifiant, absent du catalogue des canons ; haut a zero quand le film n'ecrit pas l'arme) n'est pas un tir, meme s'il nomme une unite.
// Film temoin du 2026-12-09 : un numero 80 entre les tirs 42 et 43 d'un fusil, la tete y saute, puis le tir 44 se lit comme un tour (+256).
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter le message ; lui laisser deplacer la numerotation ; ne regarder que le haut a zero.
func TestUnMessageDeTirDUneArmeInconnueNEstPasUnTir(t *testing.T) {
	for _, c := range []struct {
		nom  string
		arme uint64
	}{{"haut a zero", 0x000000000badf00d}, {"tag inconnu", 0x123456789abcdef0}} {
		inconnue := tirDeTest(0, 40, instantDeLaFrame(2), c.arme)
		fire := []grammar.FireEvent{
			tirDeTest(0, 1, instantDeLaFrame(1), armeMA40), tirDeTest(0, 2, instantDeLaFrame(2), armeMA40), inconnue,
			tirDeTest(0, 3, instantDeLaFrame(3), armeMA40), tirDeTest(0, 4, instantDeLaFrame(80), armeMA40),
		}
		armes, _ := lesTirsDeTest(fire, HitInput{}, finDesActions, pasDesActions)
		if n, ap := tirsDeLArme(armes, xuidA, armeMA40); n != 4 || ap != 0 {
			t.Errorf("%s : MA40 %d tirs (%d approximatifs), attendu 4 (0)", c.nom, n, ap)
		}
		if n, _ := tirsDeLArme(armes, xuidA, c.arme); n != 0 {
			t.Errorf("%s : arme inconnue %d tirs, attendu 0", c.nom, n)
		}
	}
}
