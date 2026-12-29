package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

const (
	armeRoquette = "0x0000000100000000"
	armeFusil    = "0x0000000200000000"
)

// visant pose la visee d'un tir ; le cap 0 se publie 360.
func visant(slot uint32, arme string, cap float32) Shot {
	s := tirDe(10, slot, arme, 0, 0)
	s.H = cap
	return s
}

// volDroit rend un projectile parti le long de l'axe X.
func volDroit() Projectile {
	p := projectileNeA(10, 0, 0)
	pts := make([]types.ProjectileSample, 5)
	for i := range pts {
		dt := uint64(i) * 33_000
		pts[i] = types.ProjectileSample{TimestampUS: dt, X: float32(12 * float64(dt) / 1e6)}
	}
	p.depart = departDuVol(pts)
	return p
}

func TestDepartDuVol(t *testing.T) {
	if d := volDroit().depart; !d.lu || d.dir[0] < 0.999 {
		t.Fatalf("depart = %+v, attendu le long de X", d)
	}
	court := []types.ProjectileSample{{}, {TimestampUS: 17_000, X: 1}}
	if departDuVol(court).lu {
		t.Error("deux echantillons : le depart ne se lit pas")
	}
	saut := []types.ProjectileSample{{}, {TimestampUS: 17_000, X: 40}, {TimestampUS: 33_000, X: 41}}
	if departDuVol(saut).lu {
		t.Error("un pas impossible dans le depart : il ne se lit pas")
	}
	immobile := []types.ProjectileSample{{}, {TimestampUS: 17_000}, {TimestampUS: 33_000}}
	if departDuVol(immobile).lu {
		t.Error("un projectile immobile n'a pas de direction")
	}
}

// TestLienSansRivalRefuseParLaVisee : le lien d'une seule arme et d'un seul tireur tombe quand la visee lue est
// franchement contraire au depart ; dans le doute il reste.
func TestLienSansRivalRefuseParLaVisee(t *testing.T) {
	embarque := visant(1, armeFusil, 180)
	vehicule := uint32(9)
	embarque.Vehicle = &vehicule
	for _, tc := range []struct {
		nom    string
		tirs   []Shot
		vol    Projectile
		refuse bool
	}{
		{"visee opposee", []Shot{visant(1, armeFusil, 180)}, volDroit(), true},
		{"salve entierement opposee", []Shot{visant(1, armeFusil, 180), visant(1, armeFusil, 250)}, volDroit(), true},
		{"un tir de la salve s'accorde", []Shot{visant(1, armeFusil, 180), visant(1, armeFusil, 360)}, volDroit(), false},
		{"sous le seuil", []Shot{visant(1, armeFusil, projLaunchAimRefusalDeg-1)}, volDroit(), false},
		{"au-dela du seuil", []Shot{visant(1, armeFusil, projLaunchAimRefusalDeg+1)}, volDroit(), true},
		{"visee absente", []Shot{visant(1, armeFusil, 0)}, volDroit(), false},
		{"tir embarque", []Shot{embarque}, volDroit(), false},
		{"depart non lu", []Shot{visant(1, armeFusil, 180)}, projectileNeA(10, 0, 0), false},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			a := &assemblage{projCov: &ProjectileCoverage{}}
			a.opt.Fallbacks = fallback.NouveauCompteur()
			a.doc.Shots = tc.tirs
			a.doc.Projectiles = []Projectile{tc.vol}
			a.lierLesProjectilesAuxTirs()
			veut := ProjectileCoverage{ShotLinked: 1}
			if tc.refuse {
				veut = ProjectileCoverage{ShotRejectedByAim: 1}
			}
			if *a.projCov != veut || (a.doc.Projectiles[0].Shot == nil) != tc.refuse {
				t.Errorf("couverture %+v", *a.projCov)
			}
			if got := a.opt.Fallbacks.Compte(fallback.NomLienDuTirRefuseParLaVisee); got != veut.ShotRejectedByAim {
				t.Errorf("repli compte %d fois", got)
			}
		})
	}
}

// TestLienParLeCreateur : un createur lu qui tient une piste de bipede restreint les candidats a ses tirs, avant
// toute estimation ; un createur non lu, sans piste, ou d'une autre vie du slot, laisse les estimations.
func TestLienParLeCreateur(t *testing.T) {
	const moi, autre, engin, mort = 600, 601, 900, 602
	vie := types.LifeKey{Slot: 40, Gen: 1}
	creation := func(createur uint32, us uint64) types.ProjectileCreation {
		return types.ProjectileCreation{TimestampUS: us, Life: vie, Creator: types.LifeKey{Slot: createur}, HasCreator: createur != 0}
	}
	t0 := uint64(10) * pasDesFixtures
	finie := creation(autre, t0-200_000)
	finie.EndUS, finie.HasEnd = t0-100_000, true
	moiOppose := []Shot{visant(moi, armeFusil, 180)}
	for _, tc := range []struct {
		nom       string
		tirs      []Shot
		creations []types.ProjectileCreation
		lien      int
		veut      ProjectileCoverage
	}{
		{"le createur departage", []Shot{visant(autre, armeRoquette, 360), visant(moi, armeFusil, 180)},
			[]types.ProjectileCreation{creation(moi, t0)}, 1, ProjectileCoverage{ShotLinked: 1, ShotByCreator: 1}},
		{"il prime sur la visee", moiOppose, []types.ProjectileCreation{creation(moi, t0)}, 0,
			ProjectileCoverage{ShotLinked: 1, ShotByCreator: 1}},
		{"aucun tir de lui", []Shot{visant(autre, armeRoquette, 360)}, []types.ProjectileCreation{creation(moi, t0)}, -1,
			ProjectileCoverage{ShotRejectedByCreator: 1}},
		{"deux armes de lui", []Shot{visant(moi, armeFusil, 180), visant(moi, armeRoquette, 360)},
			[]types.ProjectileCreation{creation(moi, t0)}, -1, ProjectileCoverage{ShotAmbiguous: 1}},
		{"createur vehicule", moiOppose, []types.ProjectileCreation{creation(engin, t0)}, -1,
			ProjectileCoverage{ShotRejectedByAim: 1}},
		{"createur mort juste avant le vol", []Shot{visant(autre, armeRoquette, 360)},
			[]types.ProjectileCreation{creation(mort, t0)}, -1, ProjectileCoverage{ShotRejectedByCreator: 1}},
		{"type qui ne nait d'aucun tir", []Shot{visant(moi, armeRoquette, 360)},
			[]types.ProjectileCreation{{TimestampUS: t0, Life: vie, Tag: tagProjectileHorsTir, HasTag: true}}, -1,
			ProjectileCoverage{ShotRejectedByType: 1}},
		{"createur non lu", moiOppose, []types.ProjectileCreation{creation(0, t0)}, -1, ProjectileCoverage{ShotRejectedByAim: 1}},
		{"vie finie avant le vol", moiOppose, []types.ProjectileCreation{finie}, -1, ProjectileCoverage{ShotRejectedByAim: 1}},
		{"derniere creation de la cle", moiOppose, []types.ProjectileCreation{creation(autre, t0-300_000), creation(moi, t0)}, 0,
			ProjectileCoverage{ShotLinked: 1, ShotByCreator: 1}},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			a := &assemblage{projCov: &ProjectileCoverage{}}
			a.opt.ProjectileCreations.Reads = tc.creations
			a.doc.Tracks = []Track{{Slot: moi}, {Slot: autre}, {Slot: mort, StartFrame: 1, EndFrame: 7}}
			a.doc.Shots = tc.tirs
			p := volDroit()
			p.vie = vie
			a.doc.Projectiles = []Projectile{p}
			a.lierLesProjectilesAuxTirs()
			if got := lienDe(a.doc.Projectiles[0]); got != tc.lien || *a.projCov != tc.veut {
				t.Errorf("lien %d (attendu %d), couverture %+v", got, tc.lien, *a.projCov)
			}
		})
	}
}
