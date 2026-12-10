package replay

// shots_replis_test.go — LES ESTIMATIONS DES TIRS SONT DES REPLIS NOMMES, COMPTES UNE FOIS PAR TIR PUBLIE.
//
// Gardes : un nom déclenché hors registre signale `fallback.repli_hors_registre` (le compteur le détecte à
// l'exécution, et le garde-rail `archlint` de l'hôte interdit un nom non déclaré à la compilation des tests) ; la
// table [replisDesSources] ne porte que des noms du registre ; le compte de chaque repli égale le compteur de
// couverture publié, donc un tir publié avec une source estimée sans son repli compté fait rougir le test.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

func TestChaqueSourceEstimeeDesTirsNommeUnRepliDuRegistre(t *testing.T) {
	for source, nom := range replisDesSources {
		if _, ok := fallback.Lire(nom); !ok {
			t.Errorf("source %q : le repli %q n'est pas au registre", source, nom)
		}
	}
	for _, source := range []string{SourceTenue, SourceInterpolee, SourceVoisine, SourceDerniere} {
		if _, ok := replisDesSources[source]; !ok {
			t.Errorf("la source estimée %q n'a aucun repli", source)
		}
	}
	for _, source := range []string{SourceEchantillon, SourceAucune, "vehicle"} {
		if _, ok := replisDesSources[source]; ok {
			t.Errorf("la source lue %q ne doit pas être un repli", source)
		}
	}
}

func TestLeCompteDesReplisDesTirsEgaleLaCouverture(t *testing.T) {
	q := [3]uint32{98590, 132097, 16529}
	pos := []grammar.BipedPosition{
		immobileA(512, 1_000_000, q), immobileA(512, 1_300_000, q), // tenue
		avecQuanta(posAt(526, 1_000_000, -5.36, 30.03, 90), [3]uint32{1, 2, 3}), // interpolée
		avecQuanta(posAt(526, 1_495_000, -5.29, 30.06, 90), [3]uint32{2, 2, 3}),
		quantifie(posAt(540, 1_000_000, 1, 1, 0)), quantifie(posAt(540, 1_100_000, 2, 1, 0)), // voisine (avant l'origine)
		quantifie(posAt(550, 1_500_000, -40, -40, 0)), quantifie(posAt(550, 2_000_000, -41, -40, 0)), // dernière connue
		quantifie(posAt(560, 1_000_000, 3, 3, 90)), quantifie(posAt(560, 1_100_000, 4, 3, 90)), // visée à la dernière lecture
		posAt(570, 90_000_000, 0, 0, 0), // unité de l'ambigu
	}
	for i := range uint64(20) {
		pos = append(pos, posAt(10, 1_000_000+i*50_000, 1, 1, 90), posAt(11, 1_000_000+i*50_000, 5, 5, 90)) // ambigu
	}
	vies := []lifeSpan{
		{slot: 526, from: 1_000_000, to: 1_495_000, cause: CauseVieFinFilm},
		{slot: 550, from: 1_500_000, to: 2_000_000, cause: CauseVieMort},
	}
	sansVisee := func(t uint64, slot uint32) grammar.FireEvent {
		e := grammar.FireEvent{TimestampUS: t, WeaponID: 1, FilmIndex: -1}
		e.Unit = grammar.UnitRef{Present: true, Slot: slot, Gen: 1}
		return e
	}
	events := []grammar.FireEvent{
		surUnite(fireAt(1_134_000, 0, 0), 512),
		surUnite(fireAt(1_239_000, 4, 90), 526),
		surUnite(fireAt(400_000, 1, 0), 540),
		surUnite(fireAt(2_400_000, 7, 0), 550),
		sansVisee(20_000_000, 560),
		surUnite(fireAt(1_200_000, 3, 90), 570),
	}
	occ := occupantsPlats(map[uint32]int{512: 0, 526: 4, 540: 1, 550: 7, 10: 3, 11: 3})
	fb := fallback.NouveauCompteur()
	doc := tirsDuPipelineCompte(t, fb, pos, events, occ, vies, nil, nil)
	c := doc.Coverage.Shots
	if len(doc.Shots) != len(events) {
		t.Fatalf("%d tirs publiés, attendu %d : %+v", len(doc.Shots), len(events), doc.Shots)
	}
	p := c.Position
	for nom, want := range map[fallback.Nom]int{
		fallback.NomPositionDuTirTenueParLImmobilite:    p.Held,
		fallback.NomPositionDuTirInterpoleeDansLaVie:    p.Interpolated,
		fallback.NomPositionDuTirSurLEchantillonVoisin:  p.Nearest,
		fallback.NomPositionDuTirALaDerniereConnue:      p.LastKnown,
		fallback.NomTirAmbiguAttribueAuSlotLePlusProche: p.Ambiguous,
		fallback.NomViseeDuTirALaDerniereLectureDuSlot:  c.Aim.LastKnown,
	} {
		if want == 0 {
			t.Errorf("%s : le scénario ne produit aucune estimation de ce genre (couverture %+v, visée %+v)", nom, *p, *c.Aim)
		}
		if got := fb.Compte(nom); got != want {
			t.Errorf("%s : compté %d fois, la couverture publie %d", nom, got, want)
		}
	}
	for _, d := range fb.Diagnostics().Relever() {
		if d.Code == fallback.DiagRepliHorsRegistre {
			t.Errorf("repli déclenché hors registre : %+v", d)
		}
	}
}

// TestUnTirAmbiguNEstComptePasDeuxFois : le tir devient orphelin `outOfWindow` après avoir été compté ambigu par la porte
// du bipède, puis le remplissage le place par l'index du tireur, où deux slots le portent. Il compte une fois.
func TestUnTirAmbiguNEstComptePasDeuxFois(t *testing.T) {
	pos := []grammar.BipedPosition{
		quantifie(posAt(20, 1_500_000, 0, 0, 0)), posAt(20, 2_000_000, 1, 0, 0), quantifie(posAt(20, 2_500_000, 2, 0, 0)),
		quantifie(posAt(21, 1_500_000, 50, 0, 0)), quantifie(posAt(21, 2_000_000, 51, 0, 0)), quantifie(posAt(21, 2_500_000, 52, 0, 0)),
		quantifie(posAt(22, 1_000_000, 80, 0, 0)), quantifie(posAt(22, 1_200_000, 81, 0, 0)),
	}
	pos[1].HasWorld = false // le slot 20 n'a aucune position au tir : le tir sort de la porte du bipède
	vies := []lifeSpan{
		{slot: 20, from: 1_500_000, to: 2_500_000, cause: CauseVieFinFilm},
		{slot: 21, from: 1_500_000, to: 2_500_000, cause: CauseVieFinFilm},
		{slot: 22, from: 1_000_000, to: 1_200_000, cause: CauseVieMort},
	}
	loin := []Track{{Slot: 20, StartFrame: 900, EndFrame: 950}, {Slot: 21, StartFrame: 900, EndFrame: 950}, {Slot: 22, StartFrame: 0, EndFrame: 2}}
	fb := fallback.NouveauCompteur()
	e := surUnite(fireAt(2_000_000, 4, 0), 22)
	doc := tirsDuPipelineCompte(t, fb, pos, []grammar.FireEvent{e}, occupantsPlats(map[uint32]int{20: 4, 21: 4}), vies, loin, nil)
	if len(doc.Shots) != 1 {
		t.Fatalf("tirs %+v, attendu 1", doc.Shots)
	}
	if n := doc.Coverage.Shots.Position.Ambiguous; n != 1 {
		t.Errorf("position.ambiguous = %d, attendu 1 : le tir ne compte qu'une fois", n)
	}
	if n := fb.Compte(fallback.NomTirAmbiguAttribueAuSlotLePlusProche); n != 1 {
		t.Errorf("repli compté %d fois, attendu 1", n)
	}
}
