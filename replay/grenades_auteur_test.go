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

func TestSansAuteurDeuxCandidatesPrendLaPlusProche(t *testing.T) {
	// SANS le biped de l'auteur, rien ne départage deux naissances simultanées. Un lancer que le film
	// enregistre n'est pourtant plus écarté faute de position : il est publié sur la naissance la plus
	// proche dans le temps, et sa source le dit (reprise 11).
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_000_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation},
	}
	proj := []types.ProjectileTrack{
		grenNaissance(11, 2_030_000, 40.4, 0.2),
		grenNaissance(12, 2_040_000, -19.7, 0.1),
	}
	gren, cov := buildGrenades(indexBySlot(nil), throws, 1_000_000, 100_000, occupantsPlats(nil), volsDeGrenades{Tracks: proj})
	if len(gren) != 1 || gren[0].Src != GrenadeSrcProjectileNearest || gren[0].X != 40.4 {
		t.Fatalf("le lancer doit etre publie sur la naissance la plus proche et marque : %+v", gren)
	}
	if !cov.Balanced() || cov.NoSlot != 0 || cov.Attached != 1 {
		t.Errorf("couverture = %+v, attendu 1 lancer rattache", cov)
	}
}

func TestLancerLoinDuLanceurPrendSonEchantillonLePlusProche(t *testing.T) {
	// Le lanceur est immobile : ses deux échantillons de part et d'autre du lancer portent les mêmes
	// quanta, à 200 ms. La porte du slot le nomme (position tenue) mais aucun échantillon n'est à
	// portée de la tolérance, et aucun projectile n'apparie : le lancer se pose sur l'échantillon le
	// plus proche, source `biped_nearest`, au lieu d'être écarté.
	pos := []grammar.BipedPosition{grenPos(1024, 2_000_000, 10, 10), grenPos(1024, 2_400_000, 10, 10)}
	pos[0].Q, pos[1].Q = [3]uint32{1, 1, 1}, [3]uint32{1, 1, 1}
	throws := []grammar.GrenadeThrow{
		{TimestampUS: 2_200_000, FilmIndex: 3, TypeID: grammar.GrenadeFragmentation},
	}
	gren, cov := buildGrenades(indexBySlot(pos), throws, 1_000_000, 100_000,
		occupantsPlats(map[uint32]int{1024: 3}), volsDeGrenades{})
	if len(gren) != 1 || gren[0].Src != GrenadeSrcBipedNearest || gren[0].Slot != 1024 || gren[0].X != 10 {
		t.Fatalf("lancer %+v : attendu posé sur l'échantillon le plus proche du slot 1024, source biped_nearest", gren)
	}
	if !cov.Balanced() || cov.Attached != 1 {
		t.Errorf("couverture = %+v, attendu 1 lancer rattaché", cov)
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
