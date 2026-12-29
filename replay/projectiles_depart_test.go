package replay

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

const (
	armeRoquette    = "0x0000000100000000" // 12 u/s
	armeFusil       = "0x0000000200000000" // 480 u/s
	armeDeuxTubes   = "0x0000000300000000" // 50 u/s au premier canon, 13 au second
	armeSansVitesse = "0x0000000400000000"
)

func catalogueDeDepart() LabelCatalog {
	return LabelCatalog{
		Keys:         map[uint32]string{1: "roquette", 2: "fusil", 3: "deux_tubes", 4: "inconnue"},
		LaunchSpeeds: map[string][2]float32{"roquette": {12}, "fusil": {480}, "deux_tubes": {50, 13}},
	}
}

// visant pose la visee d'un tir ; le cap 0 se publie 360.
func visant(slot uint32, arme string, cap float32) Shot {
	s := tirDe(10, slot, arme, 0, 0)
	s.H = cap
	return s
}

// volDroit rend un projectile parti le long de l'axe X a `v` unites par seconde.
func volDroit(v float64) Projectile {
	p := projectileNeA(10, 0, 0)
	pts := make([]types.ProjectileSample, 5)
	for i := range pts {
		dt := uint64(i) * 33_000
		pts[i] = types.ProjectileSample{TimestampUS: dt, X: float32(v * float64(dt) / 1e6)}
	}
	p.depart = departDuVol(pts)
	return p
}

func TestDepartDuVol(t *testing.T) {
	d := volDroit(12).depart
	if !d.lu || math.Abs(d.vitesse-12) > 0.01 || d.dir[0] < 0.999 {
		t.Fatalf("depart = %+v, attendu 12 u/s le long de X", d)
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

func TestLienDeDepart(t *testing.T) {
	roquette := visant(2, armeRoquette, 360)
	fusil := visant(1, armeFusil, 180)
	autreRoquette := visant(3, armeRoquette, 360)
	roquetteAilleurs := visant(3, armeRoquette, 90)
	fusilParallele := visant(1, armeFusil, 360)
	sansVisee := visant(2, armeRoquette, 0)
	sansVitesse := visant(4, armeSansVitesse, 360)
	sansVitesseContraire := visant(4, armeSansVitesse, 180)
	embarque := visant(5, armeRoquette, 360)
	vehicule := uint32(9)
	embarque.Vehicle = &vehicule
	secondTube := visant(6, armeDeuxTubes, 360)
	secondTube.SecondBarrel = true
	premierTube := visant(6, armeDeuxTubes, 360)
	for _, tc := range []struct {
		nom                      string
		tirs                     []Shot
		lien                     int
		departages, amb, ecartes int
	}{
		{"un rival a l'oppose", []Shot{fusil, roquette}, 1, 1, 0, 0},
		{"l'ordre ne compte pas", []Shot{roquette, fusil}, 0, 1, 0, 0},
		{"meme visee, arme trop rapide", []Shot{fusilParallele, roquette}, 1, 1, 0, 0},
		{"meme arme, visee ailleurs", []Shot{roquetteAilleurs, roquette}, 1, 1, 0, 0},
		{"deux lanceurs possibles", []Shot{roquette, autreRoquette}, -1, 0, 1, 0},
		{"tous ecartes", []Shot{fusil, fusilParallele, roquetteAilleurs}, -1, 0, 1, 1},
		{"survivant sans visee", []Shot{sansVisee, fusil}, -1, 0, 1, 0},
		{"survivant sans vitesse", []Shot{sansVitesse, fusil}, -1, 0, 1, 0},
		{"rival sans vitesse, visee contraire", []Shot{sansVitesseContraire, roquette}, 1, 1, 0, 0},
		{"rival sans vitesse, meme visee", []Shot{sansVitesse, roquette}, -1, 0, 1, 0},
		{"rival embarque", []Shot{embarque, roquette}, -1, 0, 1, 0},
		{"second canon", []Shot{secondTube, fusil}, 0, 1, 0, 0},
		{"premier canon trop rapide", []Shot{premierTube, fusil}, -1, 0, 1, 1},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			a := &assemblage{projCov: &ProjectileCoverage{}}
			a.opt.Labels = catalogueDeDepart()
			a.opt.Fallbacks = fallback.NouveauCompteur()
			a.doc.Shots = tc.tirs
			a.doc.Projectiles = []Projectile{volDroit(12)}
			a.lierLesProjectilesAuxTirs()
			c := a.projCov
			if got := lienDe(a.doc.Projectiles[0]); got != tc.lien {
				t.Errorf("lien = %d, attendu %d", got, tc.lien)
			}
			if c.ShotResolved != tc.departages || c.ShotAmbiguous != tc.amb || c.ShotAllRejected != tc.ecartes || c.ShotLinked != tc.departages {
				t.Errorf("couverture = %+v", *c)
			}
			if got := a.opt.Fallbacks.Compte(fallback.NomTirDuProjectileParLeDepart); got != tc.departages {
				t.Errorf("repli compte %d fois, attendu %d", got, tc.departages)
			}
		})
	}
}

// TestLienDeDepartSansVitesses : un catalogue sans vitesses laisse le verdict et la couverture d'origine.
func TestLienDeDepartSansVitesses(t *testing.T) {
	a := &assemblage{projCov: &ProjectileCoverage{}}
	a.opt.Labels = catalogueDeDepart()
	a.opt.Labels.LaunchSpeeds = nil
	a.doc.Shots = []Shot{visant(1, armeFusil, 180), visant(2, armeRoquette, 360)}
	a.doc.Projectiles = []Projectile{volDroit(12)}
	a.lierLesProjectilesAuxTirs()
	if a.doc.Projectiles[0].Shot != nil || *a.projCov != (ProjectileCoverage{ShotAmbiguous: 1}) {
		t.Errorf("sans vitesses : %+v, lien %d", *a.projCov, lienDe(a.doc.Projectiles[0]))
	}
}

// TestLienSansRivalRefuseParLaVisee : le lien d'une seule arme et d'un seul tireur tombe quand la visee lue est
// franchement contraire au depart, avec ou sans vitesses au catalogue ; dans le doute il reste.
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
		{"visee opposee", []Shot{visant(1, armeFusil, 180)}, volDroit(12), true},
		{"salve entierement opposee", []Shot{visant(1, armeFusil, 180), visant(1, armeFusil, 250)}, volDroit(12), true},
		{"un tir de la salve s'accorde", []Shot{visant(1, armeFusil, 180), visant(1, armeFusil, 360)}, volDroit(12), false},
		{"sous le seuil", []Shot{visant(1, armeFusil, projLaunchAimRefusalDeg-1)}, volDroit(12), false},
		{"au-dela du seuil", []Shot{visant(1, armeFusil, projLaunchAimRefusalDeg+1)}, volDroit(12), true},
		{"visee absente", []Shot{visant(1, armeFusil, 0)}, volDroit(12), false},
		{"tir embarque", []Shot{embarque}, volDroit(12), false},
		{"depart non lu", []Shot{visant(1, armeFusil, 180)}, projectileNeA(10, 0, 0), false},
	} {
		for _, vitesses := range []bool{true, false} {
			a := &assemblage{projCov: &ProjectileCoverage{}}
			a.opt.Labels = catalogueDeDepart()
			if !vitesses {
				a.opt.Labels.LaunchSpeeds = nil
			}
			a.opt.Fallbacks = fallback.NouveauCompteur()
			a.doc.Shots = tc.tirs
			a.doc.Projectiles = []Projectile{tc.vol}
			a.lierLesProjectilesAuxTirs()
			veut := ProjectileCoverage{ShotLinked: 1}
			if tc.refuse {
				veut = ProjectileCoverage{ShotRejectedByAim: 1}
			}
			if *a.projCov != veut || (a.doc.Projectiles[0].Shot == nil) != tc.refuse {
				t.Errorf("%s (vitesses %v) : couverture %+v", tc.nom, vitesses, *a.projCov)
			}
			if got := a.opt.Fallbacks.Compte(fallback.NomLienDuTirRefuseParLaVisee); got != veut.ShotRejectedByAim {
				t.Errorf("%s : repli compte %d fois", tc.nom, got)
			}
		}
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
		{"deux armes de lui : le depart", []Shot{visant(moi, armeFusil, 180), visant(moi, armeRoquette, 360)},
			[]types.ProjectileCreation{creation(moi, t0)}, 1, ProjectileCoverage{ShotLinked: 1, ShotResolved: 1, ShotByCreator: 1}},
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
			a.opt.Labels = catalogueDeDepart()
			a.opt.ProjectileCreations.Reads = tc.creations
			a.doc.Tracks = []Track{{Slot: moi}, {Slot: autre}, {Slot: mort, StartFrame: 1, EndFrame: 7}}
			a.doc.Shots = tc.tirs
			p := volDroit(12)
			p.vie = vie
			a.doc.Projectiles = []Projectile{p}
			a.lierLesProjectilesAuxTirs()
			if got := lienDe(a.doc.Projectiles[0]); got != tc.lien || *a.projCov != tc.veut {
				t.Errorf("lien %d (attendu %d), couverture %+v", got, tc.lien, *a.projCov)
			}
		})
	}
}
