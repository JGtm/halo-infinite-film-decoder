package replay

// grenades_auteur_test.go — LE LANCER REVIENT A SON LANCEUR.
//
// LE DEFAUT QUE CES TESTS VERROUILLENT. `locateThrow` choisissait la naissance de projectile la
// plus proche DANS LE TEMPS, et le departage des naissances simultanees venait du tri — donc de
// X. Deux joueurs qui lancent dans la meme fenetre de 200 ms, et le lancer recevait la position
// du projectile de l'AUTRE. Mesure du banc `grenade_ecart_research_test.go` le 2026-09-11, avant
// correctif : 2 lancers sur 64 a plus de 4 m de leur lanceur sur `000d5950` (pire cas 14,46 m),
// et 100 % des lancers sur les deux films Live Fire (mediane 25 a 27 m).
//
// LA REGLE POSEE. L'auteur est resolu D'ABORD ; parmi TOUTES les naissances de la fenetre, on
// garde celle qui est a portee de sa main, et aucune si elle n'y est pas. Sans auteur, une seule
// candidate reste une lecture — plusieurs sont un tirage au sort, et on s'abstient.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// grenPos fabrique un echantillon de position de biped exploitable (HasWorld).
func grenPos(slot uint32, tsUS uint64, x, y float32) grammar.BipedPosition {
	return grammar.BipedPosition{Slot: slot, TimestampUS: tsUS, X: x, Y: y, HasWorld: true}
}

// grenNaissance fabrique une piste de projectile d'UN point : seule sa naissance compte ici.
func grenNaissance(slot uint32, tsUS uint64, x, y float32) types.ProjectileTrack {
	return types.ProjectileTrack{Slot: slot, Gen: 1, Pts: []types.ProjectileSample{
		{TimestampUS: tsUS, X: x, Y: y},
	}}
}

func TestLancerUneSeuleNaissanceEtUnAuteurConnu(t *testing.T) {
	// UNE candidate, un auteur a portee : lecture par projectile, et le SLOT est publie.
	// Il ne l'etait pas — la branche projectile rendait un Grenade sans Slot, donc a zero,
	// et zero RESSEMBLE a un slot.
	pos := []grammar.BipedPosition{grenPos(1024, 2_000_000, 10, 10)}
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation},
	}
	proj := []types.ProjectileTrack{grenNaissance(2048, 2_050_000, 10.3, 10.2)}
	gren, cov := buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3}), volsDeGrenades{Tracks: proj})
	if len(gren) != 1 {
		t.Fatalf("un lancer attendu, obtenu %d : %+v", len(gren), gren)
	}
	if gren[0].Src != GrenadeSrcProjectile {
		t.Errorf("la position doit venir du projectile, obtenu %q", gren[0].Src)
	}
	if gren[0].Slot != 1024 {
		t.Errorf("le slot du lanceur doit etre publie (1024), obtenu %d", gren[0].Slot)
	}
	if gren[0].X != 10.3 || gren[0].Y != 10.2 {
		t.Errorf("position attendue (10.3,10.2), obtenue (%v,%v)", gren[0].X, gren[0].Y)
	}
	if !cov.Balanced() || cov.Attached != 1 {
		t.Errorf("couverture incoherente : %+v", cov)
	}
}

func TestDeuxLanceursDansLaMemeFenetreRecoiventChacunLaLeur(t *testing.T) {
	// LE CAS QUI A COUTE LE DEFAUT. Deux joueurs lancent a 20 ms d'intervalle, aux deux bouts
	// de la carte. Sur le temps seul, les deux naissances tombent dans les deux fenetres et le
	// departage venait du tri par X — donc le lanceur de gauche recevait le projectile de
	// droite une fois sur deux.
	pos := []grammar.BipedPosition{
		grenPos(1024, 2_000_000, -20, 0),
		grenPos(2048, 2_000_000, 40, 0),
	}
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation},
		{TimestampUS: 2_020_000, FilmIndex: 7, TypeID: grammar.GrenadeFragmentation},
	}
	proj := []types.ProjectileTrack{
		grenNaissance(11, 2_030_000, 40.4, 0.2),  // celle du joueur 7 (slot 2048)
		grenNaissance(12, 2_040_000, -19.7, 0.1), // celle du joueur 3 (slot 1024)
	}
	gren, _ := buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3, 2048: 7}), volsDeGrenades{Tracks: proj})
	if len(gren) != 2 {
		t.Fatalf("deux lancers attendus, obtenu %d : %+v", len(gren), gren)
	}
	parIdx := map[int]Grenade{}
	for _, g := range gren {
		parIdx[g.Idx] = g
	}
	if g := parIdx[3]; g.Slot != 1024 || g.X != -19.7 {
		t.Errorf("le joueur 3 (slot 1024) doit recevoir SA naissance (-19.7), obtenu %+v", g)
	}
	if g := parIdx[7]; g.Slot != 2048 || g.X != 40.4 {
		t.Errorf("le joueur 7 (slot 2048) doit recevoir SA naissance (40.4), obtenu %+v", g)
	}
}

func TestNaissanceTropLoinDeSonAuteurReplieSurLeBiped(t *testing.T) {
	// UNE naissance a 30 m du lanceur n'est pas la sienne : c'est la signature du repli de
	// quantum mesure sur Live Fire (la moitie de l'etendue Y de la carte). On refuse, et on
	// lit la position du biped — la meme grandeur, lue ailleurs.
	pos := []grammar.BipedPosition{grenPos(1024, 2_000_000, 10, 10)}
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation},
	}
	proj := []types.ProjectileTrack{grenNaissance(2048, 2_050_000, 10.2, 41.9)}
	gren, _ := buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3}), volsDeGrenades{Tracks: proj})
	if len(gren) != 1 {
		t.Fatalf("un lancer attendu (repli biped), obtenu %d : %+v", len(gren), gren)
	}
	if gren[0].Src != GrenadeSrcBiped {
		t.Errorf("la naissance est hors du rayon d'auteur : repli biped attendu, obtenu %q", gren[0].Src)
	}
	if gren[0].X != 10 || gren[0].Y != 10 {
		t.Errorf("position du biped attendue (10,10), obtenue (%v,%v)", gren[0].X, gren[0].Y)
	}
	if gren[0].Proj != nil {
		t.Errorf("aucune naissance retenue : le lien doit rester nil, obtenu %d", *gren[0].Proj)
	}
}

func TestSansAuteurDeuxCandidatesSansHandleResteNonPlace(t *testing.T) {
	// SANS le biped de l'auteur, rien ne départage deux naissances simultanées, et le lancer ne porte
	// pas de handle : il n'est pas posé sur la plus proche dans le temps (tirage au sort), il reste
	// non placé et compté.
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation},
	}
	proj := []types.ProjectileTrack{
		grenNaissance(11, 2_030_000, 40.4, 0.2),
		grenNaissance(12, 2_040_000, -19.7, 0.1),
	}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil), volsDeGrenades{Tracks: proj})
	if len(gren) != 0 || cov.NoSlot != 1 || cov.ByHandle != 0 || !cov.Balanced() {
		t.Fatalf("lancer %+v couverture %+v : sans handle ni lanceur, il reste non placé et compté", gren, cov)
	}
}

func TestLancerPlaceParLeHandleDeSonProjectile(t *testing.T) {
	// Deux naissances dans la fenêtre, aucun lanceur connu : seul le handle du lancer (slot, génération)
	// désigne la bonne piste, même quand l'autre naît plus près dans le temps. Le lien `proj` est posé.
	throws := []grammar.GrenadeThrow{{
		TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
		HasLife: true, Life: types.LifeKey{Slot: 12, Gen: 1},
	}}
	proj := []types.ProjectileTrack{
		grenNaissance(11, 2_010_000, 40.4, 0.2),
		grenNaissance(12, 2_090_000, -19.7, 0.1),
	}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil),
		volsDeGrenades{Tracks: proj, PubByRaw: map[int]int{0: 0, 1: 1}})
	// La naissance de la clé du handle est dans la fenêtre, avec une autre : sans lanceur, la fenêtre reste une
	// abstention et le handle tranche.
	if len(gren) != 1 || gren[0].Src != GrenadeSrcProjectileHandle || gren[0].X != -19.7 {
		t.Fatalf("le lancer doit être posé sur la naissance de son handle : %+v", gren)
	}
	if gren[0].Proj == nil || *gren[0].Proj != 1 {
		t.Errorf("le lien proj doit désigner la piste du handle (1), obtenu %v", gren[0].Proj)
	}
	if !cov.Balanced() || cov.Attached != 1 || cov.ByHandle != 1 {
		t.Errorf("couverture = %+v, attendu 1 lancer rattaché, 1 par handle", cov)
	}
}

func TestLancerSurLeBipedNePasseJamaisParLeHandle(t *testing.T) {
	// L'ordre des règles lues est inchangé : un lancer que le biped de son auteur place garde la source
	// `biped`, même s'il porte un handle valide.
	pos := []grammar.BipedPosition{grenPos(1024, 2_000_000, 10, 10)}
	throws := []grammar.GrenadeThrow{{
		TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
		HasLife: true, Life: types.LifeKey{Slot: 2048, Gen: 1},
	}}
	proj := []types.ProjectileTrack{grenNaissance(2048, 2_500_000, 50, 50)}
	gren, cov := buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3}), volsDeGrenades{Tracks: proj})
	if len(gren) != 1 || gren[0].Src != GrenadeSrcBiped || cov.ByHandle != 0 {
		t.Fatalf("lancer %+v couverture %+v : le biped passe avant le handle", gren, cov)
	}
}

func TestLancerLoinDuLanceurPrendSaPisteParLeHandle(t *testing.T) {
	// Le lanceur est immobile mais aucun échantillon n'est à portée de la tolérance, et aucune naissance
	// n'est dans la fenêtre de temps : le handle désigne la piste, le lancer est posé sur sa naissance et
	// le slot du lanceur reste publié.
	pos := []grammar.BipedPosition{grenPos(1024, 2_000_000, 10, 10), grenPos(1024, 2_400_000, 10, 10)}
	pos[0].Q, pos[1].Q = [3]uint32{1, 1, 1}, [3]uint32{1, 1, 1}
	throws := []grammar.GrenadeThrow{{
		TimestampUS: 2_200_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
		HasLife: true, Life: types.LifeKey{Slot: 2048, Gen: 1},
	}}
	proj := []types.ProjectileTrack{grenNaissance(2048, 2_700_000, 10.3, 10.1)}
	gren, cov := buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3}), volsDeGrenades{Tracks: proj})
	if len(gren) != 1 || gren[0].Src != GrenadeSrcProjectileHandle || gren[0].Slot != 1024 || gren[0].X != 10.3 {
		t.Fatalf("lancer %+v : attendu posé sur la naissance du handle, slot 1024 publié", gren)
	}
	if !cov.Balanced() || cov.ByHandle != 1 {
		t.Errorf("couverture = %+v", cov)
	}
}

func TestHandleDUneAutreGenerationNePlacePas(t *testing.T) {
	// La clé est la paire (slot, génération) : un slot réutilisé par un autre projectile n'est pas le
	// projectile du lancer.
	throws := []grammar.GrenadeThrow{{
		TimestampUS: 2_200_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
		HasLife: true, Life: types.LifeKey{Slot: 2048, Gen: 2},
	}}
	proj := []types.ProjectileTrack{grenNaissance(2048, 2_700_000, 10.3, 10.1)}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil), volsDeGrenades{Tracks: proj})
	if len(gren) != 0 || cov.NoSlot != 1 || !cov.Balanced() {
		t.Fatalf("lancer %+v couverture %+v : la génération diffère, le lancer reste non placé", gren, cov)
	}
}

func TestLancerSansLanceurNiNaissanceResteNonPlace(t *testing.T) {
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_200_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation},
	}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil), volsDeGrenades{})
	if len(gren) != 0 || cov.NoSlot != 1 || !cov.Balanced() {
		t.Fatalf("lancer %+v couverture %+v : sans lanceur ni naissance, il reste non placé et compté", gren, cov)
	}
}

func TestUneCleReutiliseDesigneLaPisteNeeApresLeLancer(t *testing.T) {
	// La clé (slot, génération) se réutilise dans un match : deux pistes la portent, l'une née bien avant le
	// lancer, l'autre juste après. Le handle du lancer désigne l'objet que ce lancer crée, donc la seconde.
	throws := []grammar.GrenadeThrow{{
		TimestampUS: 9_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
		HasLife: true, Life: types.LifeKey{Slot: 12, Gen: 1},
	}}
	proj := []types.ProjectileTrack{
		grenNaissance(12, 3_000_000, 40.4, 0.2),  // même clé, née avant
		grenNaissance(12, 9_300_000, -19.7, 0.1), // hors de la fenêtre de temps : seul le handle la désigne
	}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil),
		volsDeGrenades{Tracks: proj, PubByRaw: map[int]int{0: 0, 1: 1}})
	if len(gren) != 1 || gren[0].Src != GrenadeSrcProjectileHandle || gren[0].X != -19.7 {
		t.Fatalf("lancer %+v : attendu posé sur la piste née après lui (-19.7)", gren)
	}
	if gren[0].Proj == nil || *gren[0].Proj != 1 {
		t.Errorf("le lien proj doit désigner la seconde piste, obtenu %v", gren[0].Proj)
	}
	// Seule une piste née avant le lancer : il n'est pas placé par le handle.
	gren, cov = buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil),
		volsDeGrenades{Tracks: proj[:1]})
	if len(gren) != 0 || cov.NoSlot != 1 || cov.ByHandle != 0 {
		t.Errorf("lancer %+v couverture %+v : une piste née avant le lancer ne le place pas", gren, cov)
	}
}

func TestNaissanceDUneAutreCleNeLEmportePasSurLeHandle(t *testing.T) {
	// Le lancer écrit son handle (12, 1). Dans la fenêtre de 200 ms naît la piste (11, 1), l'objet d'un autre
	// lancer, à la main du lanceur ; la piste du handle naît plus tard. Sans lanceur connu, le lancer prend
	// la piste de son handle ; avec lanceur, il ne prend pas la naissance de l'autre clé et se replie sur le biped.
	throws := []grammar.GrenadeThrow{{
		TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
		HasLife: true, Life: types.LifeKey{Slot: 12, Gen: 1},
	}}
	proj := []types.ProjectileTrack{
		grenNaissance(11, 2_050_000, 10.3, 10.2),
		grenNaissance(12, 2_600_000, -19.7, 0.1),
	}
	vols := volsDeGrenades{Tracks: proj, PubByRaw: map[int]int{0: 0, 1: 1}}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil), vols)
	if len(gren) != 1 || gren[0].Src != GrenadeSrcProjectileHandle || gren[0].X != -19.7 || gren[0].Proj == nil || *gren[0].Proj != 1 {
		t.Fatalf("sans lanceur : lancer %+v, attendu posé sur la piste de son handle (-19.7, proj 1)", gren)
	}
	if !cov.Balanced() || cov.ByHandle != 1 {
		t.Errorf("couverture = %+v", cov)
	}
	pos := []grammar.BipedPosition{grenPos(1024, 2_000_000, 10, 10)}
	gren, _ = buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3}), vols)
	if len(gren) != 1 || gren[0].Src != GrenadeSrcBiped || gren[0].Proj != nil {
		t.Fatalf("avec lanceur : lancer %+v, attendu sur le biped sans lien (la naissance de (11, 1) n'est pas la sienne)", gren)
	}
}

func TestNaissanceDeLaCleDuHandleDansLaFenetreResteRetenue(t *testing.T) {
	// La naissance de la clé du handle, dans la fenêtre et à portée du lanceur, est retenue même quand la naissance
	// d'une autre clé est plus proche de sa main.
	pos := []grammar.BipedPosition{grenPos(1024, 2_000_000, 10, 10)}
	throws := []grammar.GrenadeThrow{{
		TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
		HasLife: true, Life: types.LifeKey{Slot: 12, Gen: 1},
	}}
	proj := []types.ProjectileTrack{
		grenNaissance(11, 2_050_000, 10.3, 10.2),
		grenNaissance(12, 2_060_000, 12.0, 10.0),
	}
	gren, _ := buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3}), volsDeGrenades{Tracks: proj, PubByRaw: map[int]int{0: 0, 1: 1}})
	if len(gren) != 1 || gren[0].Src != GrenadeSrcProjectile || gren[0].X != 12 || *gren[0].Proj != 1 {
		t.Fatalf("lancer %+v : attendu la naissance de (12, 1), pas celle de (11, 1)", gren)
	}
}

func TestLancerSansPisteNePrendPasCelleDuLancerSuivantDeLaMemeCle(t *testing.T) {
	// Deux lancers écrivent le même handle (12, 1), à 2 s puis à 4 s ; une seule piste de cette clé existe, née
	// après le second lancer. Elle est l'objet du second : le premier reste non placé et compté.
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
			HasLife: true, Life: types.LifeKey{Slot: 12, Gen: 1}},
		{TimestampUS: 4_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation,
			HasLife: true, Life: types.LifeKey{Slot: 12, Gen: 1}},
	}
	proj := []types.ProjectileTrack{grenNaissance(12, 4_300_000, -19.7, 0.1)}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil),
		volsDeGrenades{Tracks: proj, PubByRaw: map[int]int{0: 0}})
	if len(gren) != 1 || gren[0].T != 30 || gren[0].Src != GrenadeSrcProjectileHandle {
		t.Fatalf("lancers %+v : seul le second (frame 30) doit être posé sur la piste", gren)
	}
	if !cov.Balanced() || cov.NoSlot != 1 || cov.ByHandle != 1 {
		t.Errorf("couverture = %+v : attendu 1 non placé, 1 par handle", cov)
	}
}

func TestProchainLancerDeLaCle(t *testing.T) {
	a, b := types.LifeKey{Slot: 1, Gen: 1}, types.LifeKey{Slot: 2, Gen: 1}
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 300, HasLife: true, Life: a},
		{TimestampUS: 100, HasLife: true, Life: a},
		{TimestampUS: 200, HasLife: true, Life: b},
		{TimestampUS: 100, HasLife: false},
		{TimestampUS: 100, HasLife: true, Life: a},
	}
	got := prochainLancerDeLaCle(throws)
	want := []uint64{aucuneBorneDeLancer, 300, aucuneBorneDeLancer, aucuneBorneDeLancer, 300}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("borne du lancer %d = %d, attendu %d", i, got[i], want[i])
		}
	}
}
