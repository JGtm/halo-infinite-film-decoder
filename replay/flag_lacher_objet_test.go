package replay

// flag_lacher_objet_test.go — UN LACHER QUE LA PISTE DU PORTEUR NE DIT PAS SE LIT SUR L'OBJET DRAPEAU.
//
// La piste d'un porteur peut s'arreter avant la fin de son portage (le porteur sort de la replication du film) : aucun
// point a la frame de fin. Le drapeau lache, lui, renait en objet libre a l'instant du lacher. Sa naissance, seule dans
// la fenetre du lacher et hors socle, donne la position du lacher ; la position de la prise ne sert plus que si l'objet
// ne la donne pas (`repli_position_lacher_prend_la_prise`).
//
// MUTATIONS QUI DOIVENT LES FAIRE ROUGIR : ne pas lire l'objet quand la piste se tait ; le lire quand deux objets naissent
// dans la fenetre ; compter le repli quand l'objet a donne la position.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// lacherSansPiste : le porteur vole a la frame 10 en (50, 50), sa piste s'arrete a la frame 30, il meurt a la frame 60.
func lacherSansPiste(free []flagFreeLife) (FlagCarryScan, flagCarryCtx) {
	// Un autre joueur tient l axe jusqu a la frame 99 : la fin de l axe n est pas la fin de la piste du porteur.
	tracks := []Track{flagTestTrack(10, "1", 0, 30, 50, 50), flagTestTrack(11, "2", 0, 99, 90, 10)}
	ctx := flagTestCtx(tracks, []types.Death{{XUID: 1, TimeMS: 6000}}, 100)
	ctx.fb = fallback.NouveauCompteur()
	return flagTestClosedScan(free), ctx
}

// positionDuLacher rend la position du premier intervalle `dropped` du drapeau d'equipe 0.
func positionDuLacher(t *testing.T, carries []FlagCarry) (float32, float32) {
	t.Helper()
	for _, s := range flagOfTeam(t, carries, 0).Spans {
		if s.State == FlagStateDropped {
			return s.X, s.Y
		}
	}
	t.Fatal("aucun intervalle dropped publie")
	return 0, 0
}

func TestUnLacherSansPisteSeLitSurLObjetDrapeau(t *testing.T) {
	// TEMOIN : sans objet libre, la position de la prise tient lieu de lacher, et le repli est compte.
	scan, ctx := lacherSansPiste(nil)
	got, _ := buildFlagCarries(scan, ctx)
	if x, y := positionDuLacher(t, got); x != 50 || y != 50 || ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise) != 1 {
		t.Fatalf("temoin : lacher en (%v, %v), repli %d — attendu (50, 50) et 1", x, y,
			ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise))
	}

	// LA REGLE : l'objet renait a la frame 60, a 28 m de la prise, et roule jusqu'en (70, 73).
	scan, ctx = lacherSansPiste([]flagFreeLife{flagTestLife(60, [2]float32{70, 72}, [2]float32{70, 73})})
	got, cov := buildFlagCarries(scan, ctx)
	if x, y := positionDuLacher(t, got); x != 70 || y != 73 {
		t.Errorf("lacher en (%v, %v), attendu (70, 73), la ou l'objet repose", x, y)
	}
	if n := ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise); n != 0 || cov.DropsRepositioned != 1 {
		t.Errorf("repli %d, lachers repositionnes %d — attendu 0 et 1", n, cov.DropsRepositioned)
	}
}

func TestDeuxObjetsNesAuLacherSansPisteNeDonnentRien(t *testing.T) {
	scan, ctx := lacherSansPiste([]flagFreeLife{
		flagTestLife(58, [2]float32{70, 72}), flagTestLife(61, [2]float32{20, 25}),
	})
	got, _ := buildFlagCarries(scan, ctx)
	if x, y := positionDuLacher(t, got); x != 50 || y != 50 || ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise) != 1 {
		t.Errorf("deux objets dans la fenetre : lacher en (%v, %v), repli %d — attendu (50, 50) et 1", x, y,
			ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise))
	}
}

// Le film ecrit parfois deux vies d'une meme naissance (meme instant, meme point) : c'est un seul lacher, et la vie
// repliquee le plus longtemps dit ou l'objet repose.
func TestDeuxViesDUneMemeNaissanceDonnentLeLacher(t *testing.T) {
	scan, ctx := lacherSansPiste([]flagFreeLife{
		flagTestLife(60, [2]float32{70, 72}), flagTestLife(60, [2]float32{70, 72}, [2]float32{70, 74}),
	})
	got, _ := buildFlagCarries(scan, ctx)
	if x, y := positionDuLacher(t, got); x != 70 || y != 74 || ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise) != 0 {
		t.Errorf("lacher en (%v, %v), repli %d — attendu (70, 74) et 0", x, y,
			ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise))
	}
}

// deuxVols : le joueur "1" (slot 12) vole le drapeau d'equipe 0 en (40, 40), le joueur "2" (slot 13) celui d'equipe 1 en
// (80, 80), tous deux a 1 000 ms ; les deux meurent a la frame 60. `fin2` est la derniere frame de la piste du joueur
// "2" ; celle du joueur "1" s'arrete a la frame 30.
func deuxVols(fin2 int, free []flagFreeLife) (FlagCarryScan, flagCarryCtx) {
	tracks := []Track{
		flagTestTrack(10, "1", 0, 30, 40, 40), flagTestTrack(11, "2", 0, fin2, 80, 80),
		flagTestTrack(14, "3", 0, 99, 10, 90),
	}
	ctx := flagTestCtx(tracks, []types.Death{{XUID: 1, TimeMS: 6000}, {XUID: 2, TimeMS: 6000}}, 100)
	ctx.fb = fallback.NouveauCompteur()
	scan := flagTestClosedScan(free)
	scan.Events = []objectives.NamedEvent{
		{TimeMS: 1000, Slot: 12, Stat: objectives.StatFlagSteals},
		{TimeMS: 1000, Slot: 13, Stat: objectives.StatFlagSteals},
	}
	scan.Identity = objectives.FlatRoundIdentity(map[int]string{12: "1", 13: "2"})
	return scan, ctx
}

// lacherDeLEquipe rend la position du premier intervalle `dropped` du drapeau d'equipe `team`.
func lacherDeLEquipe(t *testing.T, carries []FlagCarry, team int) (float32, float32) {
	t.Helper()
	for _, s := range flagOfTeam(t, carries, team).Spans {
		if s.State == FlagStateDropped {
			return s.X, s.Y
		}
	}
	t.Fatalf("aucun intervalle dropped publie pour l'equipe %d", team)
	return 0, 0
}

// La vie libre qui explique un lacher date par la piste de son porteur n'est pas celle d'un lacher que la piste ne date
// pas : le drapeau d'equipe 0 garde la position de la prise, et le repli se compte.
func TestLaVieDUnLacherDateNeDonnePasUnAutreLacher(t *testing.T) {
	vie := flagTestLife(60, [2]float32{80.5, 80.5}, [2]float32{81, 81})
	vie.Key = types.LifeKey{Slot: 8}
	scan, ctx := deuxVols(99, []flagFreeLife{vie})
	got, _ := buildFlagCarries(scan, ctx)
	if x, y := lacherDeLEquipe(t, got, 1); x != 81 || y != 81 {
		t.Errorf("lacher date de l'equipe 1 en (%v, %v), attendu (81, 81)", x, y)
	}
	if x, y := lacherDeLEquipe(t, got, 0); x != 40 || y != 40 || ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise) != 1 {
		t.Errorf("lacher non date de l'equipe 0 en (%v, %v), repli %d — attendu (40, 40) et 1", x, y,
			ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise))
	}
}

// Deux lachers que les pistes ne datent pas, dans la meme fenetre, ne se departagent pas : une seule vie libre n'est
// donnee a aucun des deux.
func TestDeuxLachersNonDatesEnMemeTempsNePrennentRien(t *testing.T) {
	vie := flagTestLife(60, [2]float32{60, 30}, [2]float32{61, 30})
	vie.Key = types.LifeKey{Slot: 8}
	scan, ctx := deuxVols(30, []flagFreeLife{vie})
	got, _ := buildFlagCarries(scan, ctx)
	x0, y0 := lacherDeLEquipe(t, got, 0)
	x1, y1 := lacherDeLEquipe(t, got, 1)
	if x0 != 40 || y0 != 40 || x1 != 80 || y1 != 80 || ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise) != 2 {
		t.Errorf("lachers en (%v, %v) et (%v, %v), repli %d — attendu (40, 40), (80, 80) et 2", x0, y0, x1, y1,
			ctx.fb.Compte(fallback.NomPositionLacherPrendLaPrise))
	}
}
