package replay

import (
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

var (
	uniteA = types.LifeKey{Slot: 515, Gen: 1}
	uniteB = types.LifeKey{Slot: 518, Gen: 3}
)

// primaireDeTest est la creation d un projectile primaire du Cremateur par `u`, qui vit jusqu a `finUS` (0 : fin non lue).
func primaireDeTest(us uint64, u types.LifeKey, finUS uint64) types.ProjectileCreation {
	return creationDeTest(us, tagCrematorPrimaire, &u, finUS)
}

// secondaireDeTest est la creation d un secondaire du Cremateur, de createur `u` (nil : le film ne le nomme pas).
func secondaireDeTest(us uint64, u *types.LifeKey) types.ProjectileCreation {
	return creationDeTest(us, tagCrematorSecondaire, u, 0)
}

func creationDeTest(us uint64, tag uint32, u *types.LifeKey, finUS uint64) types.ProjectileCreation {
	c := types.ProjectileCreation{TimestampUS: us, Tag: tag, HasTag: true, Life: types.LifeKey{Slot: uint32(2000 + us/1000)}}
	if u != nil {
		c.Creator, c.HasCreator = *u, true
	}
	c.EndUS, c.HasEnd = finUS, finUS != 0
	return c
}

func origines(cs []createurDeCreation) []origineDuCreateur {
	out := make([]origineDuCreateur, len(cs))
	for i, c := range cs {
		out[i] = c.origine
	}
	return out
}

// TestUnSecondaireSansCreateurSeRattacheAuPrimaireVivantDeLUnite : la chaine d une unite (le primaire, puis chaque secondaire lu ou rattache)
// recoit le secondaire sans createur qui suit son dernier maillon de 0,2 a 0,3 s ou, quand le primaire vit encore, de plus de 0,2 s. MUTATIONS :
// le plancher de cadence retire, la vie du primaire ignoree, le maillon rattache non compte dans la chaine -> ROUGE.
func TestUnSecondaireSansCreateurSeRattacheAuPrimaireVivantDeLUnite(t *testing.T) {
	cs := []types.ProjectileCreation{
		primaireDeTest(1_000_000, uniteA, 4_000_000),
		secondaireDeTest(1_800_000, &uniteA), // lu : prolonge la chaine
		secondaireDeTest(2_050_000, nil),     // 0,25 s apres : rattache
		secondaireDeTest(2_310_000, nil),     // 0,26 s apres un maillon rattache : rattache
		secondaireDeTest(2_400_000, nil),     // 0,09 s apres : plus vite que la cadence, pas de createur
		secondaireDeTest(3_500_000, nil),     // 1,19 s apres, primaire vivant : rattache
		secondaireDeTest(4_500_000, nil),     // le primaire est fini : pas de createur
	}
	got := attribuerLesCreateurs(cs)
	want := []origineDuCreateur{createurLu, createurLu, createurParCadence, createurParCadence, createurAbsent, createurParCadence,
		createurAbsent}
	if !slices.Equal(origines(got), want) {
		t.Errorf("origines %v, attendues %v", origines(got), want)
	}
	for _, i := range []int{2, 3, 5} {
		if got[i].unite != uniteA {
			t.Errorf("creation %d : unite %+v, attendue %+v", i, got[i].unite, uniteA)
		}
	}
}

// TestSansFinLueLaChaineNeSeContinueQuALaCadence : un primaire dont la fin n est pas lue ne couvre pas un secondaire tardif ; une chaine nee d un
// secondaire lu, sans primaire, de meme.
func TestSansFinLueLaChaineNeSeContinueQuALaCadence(t *testing.T) {
	cs := []types.ProjectileCreation{
		primaireDeTest(1_000_000, uniteA, 0),
		secondaireDeTest(1_250_000, nil), // cadence : rattache
		secondaireDeTest(2_500_000, nil), // 1,25 s sans fin lue : pas de createur
		secondaireDeTest(5_000_000, &uniteB),
		secondaireDeTest(5_240_000, nil), // la chaine du secondaire lu : rattache
	}
	got := attribuerLesCreateurs(cs)
	want := []origineDuCreateur{createurLu, createurParCadence, createurAbsent, createurLu, createurParCadence}
	if !slices.Equal(origines(got), want) {
		t.Errorf("origines %v, attendues %v", origines(got), want)
	}
	if got[4].unite != uniteB {
		t.Errorf("unite %+v, attendue %+v", got[4].unite, uniteB)
	}
}

// TestDeuxChainesPossiblesNeRattachentPersonne : deux unites dont le primaire vit et dont la cadence permet le secondaire : le film ne tranche
// pas, il n y a pas de createur (distinct d une absence de chaine).
func TestDeuxChainesPossiblesNeRattachentPersonne(t *testing.T) {
	cs := []types.ProjectileCreation{
		primaireDeTest(1_000_000, uniteA, 5_000_000),
		primaireDeTest(1_010_000, uniteB, 5_000_000),
		secondaireDeTest(1_500_000, nil),
	}
	got := attribuerLesCreateurs(cs)
	if got[2].origine != createurAmbigu {
		t.Errorf("origine %v, attendue ambigue", got[2].origine)
	}
}

// TestSeulUnSecondaireDuCrematorSeRattache : un autre type sans createur n est jamais rattache, meme dans la chaine d une unite ; un primaire sans
// createur non plus ; un secondaire sans chaine reste sans createur.
func TestSeulUnSecondaireDuCrematorSeRattache(t *testing.T) {
	cs := []types.ProjectileCreation{
		secondaireDeTest(500_000, nil), // aucune chaine
		primaireDeTest(1_000_000, uniteA, 5_000_000),
		creationDeTest(1_250_000, 0x7d4f5d49, nil, 0),
		creationDeTest(1_500_000, tagCrematorPrimaire, nil, 0),
	}
	got := attribuerLesCreateurs(cs)
	want := []origineDuCreateur{createurAbsent, createurLu, createurAbsent, createurAbsent}
	if !slices.Equal(origines(got), want) {
		t.Errorf("origines %v, attendues %v", origines(got), want)
	}
}

// TestLePrimaireSansTagEtLeSecondaireSansTagNeFontPasDeChaine : une creation dont le type n est pas lu n entre dans aucune chaine.
func TestLePrimaireSansTagEtLeSecondaireSansTagNeFontPasDeChaine(t *testing.T) {
	sansTag := primaireDeTest(1_000_000, uniteA, 5_000_000)
	sansTag.HasTag = false
	got := attribuerLesCreateurs([]types.ProjectileCreation{sansTag, secondaireDeTest(1_300_000, nil)})
	if want := []origineDuCreateur{createurLu, createurAbsent}; !slices.Equal(origines(got), want) {
		t.Errorf("origines %v, attendues %v", origines(got), want)
	}
}
