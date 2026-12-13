package replay

// Tout enregistrement de tir est un tir (shots_remplissage.go).

import (
	"context"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// tirsDuPipeline rejoue les trois poses de la cuisson, dans son ordre : la porte à pied (buildShots),
// la porte du véhicule (attachVehicleShots), le remplissage (remplirLesTirs).
func tirsDuPipeline(t *testing.T, pos []grammar.BipedPosition, events []grammar.FireEvent,
	occ occupantsDesSlots, vies []lifeSpan,
) *ReplayDocument {
	t.Helper()
	return tirsDuPipelineEtendu(t, pos, events, occ, vies, nil, nil)
}

// tirsDuPipelineEtendu est [tirsDuPipeline] avec les créations de corps lues et, quand `fenetres` n'est pas
// nil, les pistes publiées de l'appelant (la vie publiée peut dépasser le dernier échantillon).
func tirsDuPipelineEtendu(t *testing.T, pos []grammar.BipedPosition, events []grammar.FireEvent,
	occ occupantsDesSlots, vies []lifeSpan, fenetres []Track, creations []grammar.BipedCreation,
) *ReplayDocument {
	t.Helper()
	return tirsDuPipelineCompte(t, nil, pos, events, occ, vies, fenetres, creations)
}

// tirsDuPipelineCompte est [tirsDuPipelineEtendu] avec le compteur de replis `fb` de la cuisson.
func tirsDuPipelineCompte(t *testing.T, fb *fallback.Compteur, pos []grammar.BipedPosition, events []grammar.FireEvent,
	occ occupantsDesSlots, vies []lifeSpan, fenetres []Track, creations []grammar.BipedCreation,
) *ReplayDocument {
	t.Helper()
	viseur := nouveauViseur(pos, nil, fb)
	pistes := indexBySlot(pos)
	shots, orphelins, cov := buildShots(pistes, events, grilleDeTest, occ, viseur)
	cov.Attached = len(shots)
	doc := &ReplayDocument{Shots: shots, Coverage: &Coverage{Shots: cov, Verdict: map[string]string{}}}
	for slot, tr := range pistes {
		doc.Tracks = append(doc.Tracks, Track{Slot: slot, StartFrame: frameDeTest(tr.ts(0)), EndFrame: frameDeTest(tr.ts(tr.n() - 1))})
	}
	if fenetres != nil {
		doc.Tracks = fenetres
	}
	restants := attachVehicleShots(context.Background(), doc, orphelinsDesTirs{tirs: orphelins, viseur: viseur},
		IdentityRegistry{}, grilleDeTest)
	remplirLesTirs(context.Background(), doc, restants, remplissage{
		tracks: pistes, occ: occ, vies: vies, creations: creations,
		pose: poseurDeTirs{origin: grilleDeTest.origin, step: grilleDeTest.step, viseur: viseur},
	})
	return doc
}

// exigerAucunePerte est l'invariant : chaque enregistrement de tir est un tir publié, et chaque tir a
// une source de position comptée. Il échoue à la moindre perte.
func exigerAucunePerte(t *testing.T, doc *ReplayDocument, events int) {
	t.Helper()
	c := doc.Coverage.Shots
	if len(doc.Shots) != events || c.Available != events || c.Attached != events {
		t.Fatalf("publiés %d, disponibles %d, rattachés %d : attendu %d partout (aucun tir ne doit se perdre)",
			len(doc.Shots), c.Available, c.Attached, events)
	}
	if c.NoSlot != 0 || c.Ambiguous != 0 || c.OutOfWindow != 0 || c.Unpublished != 0 || !c.Balanced() {
		t.Errorf("compteurs de rejet restants : %+v", c)
	}
	if c.Position == nil || c.Position.Total() != events {
		t.Errorf("les sources de position %+v ne somment pas à %d", c.Position, events)
	}
	if doc.Coverage.Verdict["shots"] != VerdictNominal {
		t.Errorf("verdict = %q", doc.Coverage.Verdict["shots"])
	}
}

// quantifie donne à un échantillon les quanta de sa position (un par centimètre), comme le film les
// écrit : deux échantillons à deux endroits ne portent jamais les mêmes quanta.
func quantifie(p grammar.BipedPosition) grammar.BipedPosition {
	p.Q = [3]uint32{uint32(int32(p.X*100) + 1<<12), uint32(int32(p.Y*100) + 1<<12), 0} //nolint:gosec // test
	return p
}

func avecQuanta(p grammar.BipedPosition, q [3]uint32) grammar.BipedPosition {
	p.Q = q
	return p
}

// TestAucunTirPerdu_TireurImmobile : le tir du Fusil à chocs tombe à 134 ms de l'échantillon le plus
// proche, entre deux échantillons de mêmes quanta : position tenue.
func TestAucunTirPerdu_TireurImmobile(t *testing.T) {
	q := [3]uint32{98590, 132097, 16529}
	pos := []grammar.BipedPosition{immobileA(512, 1_000_000, q), immobileA(512, 1_300_000, q)}
	e := surUnite(fireAt(1_134_000, 0, 0), 512)
	doc := tirsDuPipeline(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{512: 0}), nil)
	exigerAucunePerte(t, doc, 1)
	if s := doc.Shots[0]; s.Slot != 512 || s.X != 19.5 || s.Y != 10 || s.Pos != SourceTenue {
		t.Errorf("tir = %+v, attendu tenu à (19,5 ; 10) sur 512", s)
	}
}

// TestAucunTirPerdu_TireurLent : un tir à 8 ms d'une frame pendant que le joueur avance de 7 cm en
// une demi-seconde : ses échantillons sont à 239 et 256 ms et diffèrent. Il était écarté
// (`outOfWindow`) ; il est interpolé entre les deux.
func TestAucunTirPerdu_TireurLent(t *testing.T) {
	pos := []grammar.BipedPosition{
		avecQuanta(posAt(526, 1_000_000, -5.36, 30.03, 90), [3]uint32{1, 2, 3}),
		avecQuanta(posAt(526, 1_495_000, -5.29, 30.06, 90), [3]uint32{2, 2, 3}),
	}
	e := surUnite(fireAt(1_239_000, 4, 90), 526)
	doc := tirsDuPipeline(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{526: 4}),
		[]lifeSpan{{slot: 526, from: 1_000_000, to: 1_495_000}})
	exigerAucunePerte(t, doc, 1)
	if s := doc.Shots[0]; s.Slot != 526 || s.X != -5.33 || s.Y != 30.04 || s.Pos != SourceInterpolee {
		t.Errorf("tir = %+v, attendu interpolé à (-5,33 ; 30,04) sur 526", s)
	}
}

// TestAucunTirPerdu_AuTraversDUneReapparition : la vie du slot 512 finit par une mort à 2,0 s (au bout
// de la carte), le même joueur réapparaît sur le slot 513 à 9,0 s ; il tire à 8,5 s, avant le premier
// échantillon de son nouveau corps. Le tir va sur le premier échantillon du nouveau corps, jamais
// interpolé à travers la mort (ce qui le mettrait à mi-chemin de la carte).
func TestAucunTirPerdu_AuTraversDUneReapparition(t *testing.T) {
	pos := []grammar.BipedPosition{
		quantifie(posAt(512, 1_500_000, -40, -40, 0)), quantifie(posAt(512, 2_000_000, -41, -40, 0)),
		quantifie(posAt(513, 9_000_000, 15.51, 43.22, 0)), quantifie(posAt(513, 9_500_000, 15.6, 43.2, 0)),
	}
	vies := []lifeSpan{
		{slot: 512, from: 1_500_000, to: 2_000_000, cause: CauseVieMort},
		{slot: 513, from: 9_000_000, to: 9_500_000, cause: CauseVieFinFilm},
	}
	e := surUnite(fireAt(8_500_000, 0, 0), 513)
	doc := tirsDuPipeline(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{512: 0, 513: 0}), vies)
	exigerAucunePerte(t, doc, 1)
	if s := doc.Shots[0]; s.Slot != 513 || s.X != 15.51 || s.Y != 43.22 || s.Pos != SourceVoisine {
		t.Errorf("tir = %+v, attendu le premier échantillon du nouveau corps (15,51 ; 43,22) sur 513", s)
	}
}

// TestAucunTirPerdu_RecycleSurLeMemeSlot : pareil à travers une réapparition sur un slot RECYCLÉ : une
// piste, deux vies. Le tir entre les deux va sur la seconde vie, pas entre les deux.
func TestAucunTirPerdu_RecycleSurLeMemeSlot(t *testing.T) {
	pos := []grammar.BipedPosition{
		quantifie(posAt(512, 1_500_000, -40, -40, 0)), quantifie(posAt(512, 2_000_000, -41, -40, 0)),
		quantifie(posAt(512, 9_000_000, 15.51, 43.22, 0)), quantifie(posAt(512, 9_500_000, 15.6, 43.2, 0)),
	}
	vies := []lifeSpan{
		{slot: 512, from: 1_500_000, to: 2_000_000, cause: CauseVieMort},
		{slot: 512, from: 9_000_000, to: 9_500_000, cause: CauseVieFinFilm},
	}
	e := surUnite(fireAt(8_500_000, 0, 0), 512)
	doc := tirsDuPipeline(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{512: 0}), vies)
	exigerAucunePerte(t, doc, 1)
	if s := doc.Shots[0]; s.X != 15.51 || s.Y != 43.22 || s.Pos != SourceVoisine {
		t.Errorf("tir = %+v, attendu le premier échantillon de la seconde vie (15,51 ; 43,22)", s)
	}
}

// TestAucunTirPerdu_ApresLaDerniereMort : l'unique vie du tireur a fini par une mort et aucune ne suit :
// sa dernière position connue porte le tir.
func TestAucunTirPerdu_ApresLaDerniereMort(t *testing.T) {
	pos := []grammar.BipedPosition{quantifie(posAt(512, 1_500_000, -40, -40, 0)), quantifie(posAt(512, 2_000_000, -41, -40, 0))}
	vies := []lifeSpan{{slot: 512, from: 1_500_000, to: 2_000_000, cause: CauseVieMort}}
	e := surUnite(fireAt(2_400_000, 0, 0), 512)
	doc := tirsDuPipeline(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{512: 0}), vies)
	exigerAucunePerte(t, doc, 1)
	if s := doc.Shots[0]; s.Slot != 512 || s.X != -41 || s.Pos != SourceDerniere {
		t.Errorf("tir = %+v, attendu la dernière position connue (-41 ; -40)", s)
	}
}

// TestAucunTirPerdu_SansAucunEchantillon : l'unité nomme un slot qui n'a aucune piste (objet de classe
// véhicule ou tourelle, ou unité hors table) : l'enregistrement n'est pas un tir de joueur, il est
// compté sous `position.notABody` et n'entre pas dans `shots[]`. Sans unité, il est compté sous
// `position.noUnit`. Dans les deux cas il reste dans `available` et sous une cause de rejet, jamais perdu.
func TestAucunTirPerdu_SansAucunEchantillon(t *testing.T) {
	sansUnite := fireAt(1_200_000, 3, 90)
	horsTable := surUnite(fireAt(1_300_000, -1, 90), 600)
	doc := tirsDuPipeline(t, nil, []grammar.FireEvent{sansUnite, horsTable}, occupantsDesSlots{}, nil)
	c := doc.Coverage.Shots
	if len(doc.Shots) != 0 || c.Available != 2 || c.Attached != 0 || !c.Balanced() {
		t.Fatalf("tirs %+v, couverture %+v : attendu aucun tir publié, 2 disponibles, couverture équilibrée", doc.Shots, c)
	}
	if c.Position.NoUnit != 1 || c.Position.NotABody != 1 || c.Position.Total() != 0 {
		t.Errorf("position %+v, attendu noUnit 1, notABody 1, aucune source", *c.Position)
	}
}

// TestUneUniteSansCorpsNEntrePasDansLesTirs : parmi trois enregistrements, seuls ceux dont l'unité a une
// piste sont publiés ; la piste hors de sa vie compte (elle est placée par le remplissage).
func TestUneUniteSansCorpsNEntrePasDansLesTirs(t *testing.T) {
	pos := []grammar.BipedPosition{quantifie(posAt(512, 1_500_000, -40, -40, 0)), quantifie(posAt(512, 2_000_000, -41, -40, 0))}
	vies := []lifeSpan{{slot: 512, from: 1_500_000, to: 2_000_000, cause: CauseVieMort}}
	events := []grammar.FireEvent{
		surUnite(fireAt(2_400_000, 0, 0), 512),  // corps hors de sa vie : placé
		surUnite(fireAt(2_500_000, 0, 0), 800),  // objet sans piste : pas un tir
		surUnite(fireAt(2_600_000, 0, 0), 1100), // unité hors table : pas un tir
	}
	doc := tirsDuPipeline(t, pos, events, occupantsPlats(map[uint32]int{512: 0}), vies)
	c := doc.Coverage.Shots
	if len(doc.Shots) != 1 || doc.Shots[0].Slot != 512 || c.Position.NotABody != 2 || c.Position.NoUnit != 0 {
		t.Fatalf("tirs %+v, position %+v : attendu 1 tir sur 512 et 2 notABody", doc.Shots, *c.Position)
	}
	if c.Available != 3 || c.Attached != 1 || !c.Balanced() {
		t.Errorf("couverture %+v : attendu 3 disponibles, 1 rattaché, équilibrée", c)
	}
}

// TestAucunTirPerdu_AvantLOrigine : un enregistrement avant l'origine du document tombe sur la frame 0
// (la différence non signée faisait le tour avant).
func TestAucunTirPerdu_AvantLOrigine(t *testing.T) {
	pos := []grammar.BipedPosition{posAt(512, 1_000_000, 1, 1, 0), posAt(512, 1_100_000, 1, 1, 0)}
	e := surUnite(fireAt(400_000, 0, 0), 512)
	doc := tirsDuPipeline(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{512: 0}), nil)
	exigerAucunePerte(t, doc, 1)
	if s := doc.Shots[0]; s.T != 0 || s.O != 0 || s.Pos != SourceVoisine {
		t.Errorf("tir = %+v, attendu la frame 0 sur le premier échantillon", s)
	}
}

// TestAucunTirPerdu_VisieeConnueEnDernierRecours : un tir sans visée lisible dans son record ni
// lecture i21 récente prend la dernière visée connue du slot, comptée à part.
func TestAucunTirPerdu_VisieeConnueEnDernierRecours(t *testing.T) {
	pos := []grammar.BipedPosition{posAt(512, 1_000_000, 1, 1, 90)}
	e := grammar.FireEvent{TimestampUS: 20_000_000, FilmIndex: 0, WeaponID: 1} // bien après la fenêtre de tenue
	e.Unit = grammar.UnitRef{Present: true, Slot: 512, Gen: 1}
	doc := tirsDuPipeline(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{512: 0}), nil)
	exigerAucunePerte(t, doc, 1)
	if doc.Shots[0].H == 0 || doc.Coverage.Shots.Aim.LastKnown != 1 {
		t.Errorf("tir = %+v, visée %+v : attendu la dernière visée connue", doc.Shots[0], doc.Coverage.Shots.Aim)
	}
}

// frameDeTest est la frame de la grille de test où tombe l'instant `tUS`.
func frameDeTest(tUS uint64) int { return int((tUS - grilleDeTest.origin) / grilleDeTest.step) } //nolint:gosec // test

// TestTirDeTourelleVaAuCorpsDeLaViePubliee : l'unité du tir est une pièce de tourelle sans corps ; l'index du
// tireur désigne un joueur dont le corps 675 est publié jusqu'à sa mort écrite, bien après son dernier
// échantillon, et dont le corps suivant (723) naît plus tard. Les vies internes donnaient le tir à 723, plus
// proche dans le temps ; la vie publiée le donne à 675.
func TestTirDeTourelleVaAuCorpsDeLaViePubliee(t *testing.T) {
	pos := []grammar.BipedPosition{
		quantifie(posAt(675, 1_000_000, 10, 0, 0)), quantifie(posAt(675, 1_500_000, 11, 0, 0)), quantifie(posAt(675, 1_900_000, 12, 0, 0)),
		quantifie(posAt(723, 2_400_000, 50, 0, 0)), quantifie(posAt(723, 2_600_000, 51, 0, 0)),
	}
	vies := []lifeSpan{
		{slot: 675, from: 1_000_000, to: 1_900_000, cause: CauseVieFinFilm},
		{slot: 723, from: 2_400_000, to: 2_600_000, cause: CauseVieFinFilm},
	}
	fenetres := []Track{
		{Slot: 675, StartFrame: 0, EndFrame: frameDeTest(2_500_000)},
		{Slot: 723, StartFrame: frameDeTest(2_400_000), EndFrame: frameDeTest(2_600_000)},
	}
	e := surUnite(fireAt(2_200_000, 0, 0), 800)
	doc := tirsDuPipelineEtendu(t, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{675: 0, 723: 0}), vies, fenetres, nil)
	if len(doc.Shots) != 1 || doc.Shots[0].Slot != 675 || doc.Shots[0].X != 12 {
		t.Fatalf("tirs %+v : attendu un tir sur le corps 675 à son dernier échantillon (12)", doc.Shots)
	}
}

// TestTirDeLaMortAppartientAuCorpsMort : l'unité (slot 512, génération 1) est le corps dont la mort écrite tombe
// 5 images plus tôt ; le corps suivant du même slot (génération 2) naît bien après. Le tir reste au corps mort,
// à l'endroit où il est tombé, et non au corps suivant.
func TestTirDeLaMortAppartientAuCorpsMort(t *testing.T) {
	pos := []grammar.BipedPosition{
		quantifie(posAt(512, 1_000_000, -40, 0, 0)), quantifie(posAt(512, 1_500_000, -41, 0, 0)),
		quantifie(posAt(512, 3_000_000, 30, 0, 0)), quantifie(posAt(512, 3_500_000, 31, 0, 0)),
	}
	vies := []lifeSpan{
		{slot: 512, from: 1_000_000, to: 1_500_000, cause: CauseVieMort},
		{slot: 512, from: 3_000_000, to: 3_500_000, cause: CauseVieFinFilm},
	}
	creations := []grammar.BipedCreation{
		{Slot: 512, Generation: 1, TimestampUS: 1_000_000}, {Slot: 512, Generation: 2, TimestampUS: 3_000_000},
	}
	e := fireAt(2_000_000, 0, 0)
	e.Unit = grammar.UnitRef{Present: true, Slot: 512, Gen: 1}
	doc := tirsDuPipelineEtendu(t, pos, []grammar.FireEvent{e}, occupantsDesSlots{}, vies, nil, creations)
	if len(doc.Shots) != 1 || doc.Shots[0].X != -41 {
		t.Fatalf("tirs %+v : attendu un tir sur le corps mort, à (-41, 0)", doc.Shots)
	}
}

// TestUniteSansVieDeCorpsNEstPasUnTir : une création de corps sans aucune position publiée entre elle et la
// suivante n'a pas de vie. Les tirs de cette génération sortent de shots[] et sont comptés ; ceux de la génération
// suivante, qui a des positions, restent.
func TestUniteSansVieDeCorpsNEstPasUnTir(t *testing.T) {
	pos := []grammar.BipedPosition{quantifie(posAt(512, 3_000_000, 30, 0, 0)), quantifie(posAt(512, 3_500_000, 31, 0, 0))}
	creations := []grammar.BipedCreation{
		{Slot: 512, Generation: 1, TimestampUS: 1_000_000}, {Slot: 512, Generation: 2, TimestampUS: 3_000_000},
	}
	sansVie := fireAt(2_000_000, 0, 0)
	sansVie.Unit = grammar.UnitRef{Present: true, Slot: 512, Gen: 1}
	avecVie := fireAt(3_200_000, 0, 0)
	avecVie.Unit = grammar.UnitRef{Present: true, Slot: 512, Gen: 2}
	autreGeneration := fireAt(3_300_000, 0, 0)
	autreGeneration.Unit = grammar.UnitRef{Present: true, Slot: 512, Gen: 3}
	doc := tirsDuPipelineEtendu(t, pos, []grammar.FireEvent{sansVie, avecVie, autreGeneration}, occupantsDesSlots{}, nil, nil, creations)
	if len(doc.Shots) != 1 || doc.Shots[0].T != frameDeTest(3_200_000) || doc.Coverage.Shots.Position.NotABody != 2 {
		t.Fatalf("tirs %+v, position %+v : attendu le seul tir de la génération 2, deux notABody", doc.Shots, *doc.Coverage.Shots.Position)
	}
}

// TestTirDeTourelleSurDeuxViesPublieesDuJoueurEstCompteAmbigu : l'unité du tir est une pièce de tourelle sans
// corps, et deux vies PUBLIÉES du même joueur (675 et 723) couvrent la frame du tir. Le slot le plus proche dans
// le temps (675) le porte, et le choix se compte : `position.ambiguous` et le repli nommé valent 1.
func TestTirDeTourelleSurDeuxViesPublieesDuJoueurEstCompteAmbigu(t *testing.T) {
	pos := []grammar.BipedPosition{
		quantifie(posAt(675, 1_000_000, 10, 0, 0)), quantifie(posAt(675, 1_500_000, 11, 0, 0)), quantifie(posAt(675, 1_900_000, 12, 0, 0)),
		quantifie(posAt(723, 2_900_000, 50, 0, 0)), quantifie(posAt(723, 3_200_000, 51, 0, 0)),
	}
	vies := []lifeSpan{
		{slot: 675, from: 1_000_000, to: 1_900_000, cause: CauseVieFinFilm},
		{slot: 723, from: 2_900_000, to: 3_200_000, cause: CauseVieFinFilm},
	}
	fenetres := []Track{
		{Slot: 675, StartFrame: 0, EndFrame: frameDeTest(2_500_000)},
		{Slot: 723, StartFrame: frameDeTest(1_950_000), EndFrame: frameDeTest(3_200_000)},
	}
	fb := fallback.NouveauCompteur()
	e := surUnite(fireAt(2_300_000, 0, 0), 800)
	doc := tirsDuPipelineCompte(t, fb, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{675: 0, 723: 0}), vies, fenetres, nil)
	if len(doc.Shots) != 1 || doc.Shots[0].Slot != 675 {
		t.Fatalf("tirs %+v : attendu un tir sur le slot 675, le plus proche dans le temps", doc.Shots)
	}
	if n := doc.Coverage.Shots.Position.Ambiguous; n != 1 {
		t.Errorf("position.ambiguous = %d, attendu 1 : deux vies publiées couvraient le tir", n)
	}
	if n := fb.Compte(fallback.NomTirAmbiguAttribueAuSlotLePlusProche); n != 1 {
		t.Errorf("repli compté %d fois, attendu 1", n)
	}
}
