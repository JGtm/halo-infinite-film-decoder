package replay

// skull_carries_take_test.go — un portage du crane COMMENCE a la prise de l'arme-balle et FINIT
// a son lacher quand le film les enregistre (canal des armes tenues, famille skullHeldFamily) ;
// l'estimation par les tics de score (premier tic moins une demi-fenetre, dernier tic plus une
// demi-fenetre) ne reste que la ou le film n'en dit rien.
//
// Mesure : sur un film Oddball du parc, l'estimation de debut retarde sur la prise de 429 ms
// (prises 446127, 456489, 460746 ms contre 446556, 456918, 461175 ms), et celle de fin retarde
// sur le lacher de 66 a 231 ms (lachers 448305, 457842 ms contre 448536, 457908 ms).

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// TestSkullTakeBeforeSurLeFilmMesure : les trois prises d'un porteur. Chacune se trouve depuis
// le premier tic de son train, sans jamais emprunter le train precedent du meme porteur.
func TestSkullTakeBeforeSurLeFilmMesure(t *testing.T) {
	takes := []int{446127, 456489, 460746}
	cases := []struct{ firstTick, after, want int }{
		{446556 + 467, -1 << 31, 446127},
		{456918 + 467, 448305, 456489},
		{461175 + 467, 457842, 460746},
	}
	for _, c := range cases {
		got, ok := skullTakeBefore(takes, c.firstTick, c.after)
		if !ok || got != c.want {
			t.Errorf("prise avant le tic %d (apres %d) = %d, %v ; attendu %d", c.firstTick, c.after, got, ok, c.want)
		}
	}
	if got, ok := skullTakeBefore(takes, 456918+467, 456489); ok {
		t.Errorf("prise empruntee au portage precedent : %d", got)
	}
	if got, ok := skullTakeBefore([]int{446127}, 446127+skullTickGapMS+1, -1<<31); ok {
		t.Errorf("prise au-dela du trou de fermeture acceptee : %d", got)
	}
}

// TestSkullCarriesCommencentALaPrise : sur la fixture partagee (une frame par ms), un portage dont
// le porteur a pris l'arme-balle commence a cette prise ; sans prise il garde la demi-fenetre ;
// la borne haute ne bouge pas.
func TestSkullCarriesCommencentALaPrise(t *testing.T) {
	recs, deaths := skullFixture()
	scan := skullTestScan(recs, deaths)
	scan.Takes = map[string][]int{
		// A : 571 ouvre le premier train (premier tic 1000) ; 3500 est DANS le premier train, donc
		// le second (premier tic 9000, apres la fin a 4000) prend 8800.
		"A": {571, 3500, 8800},
		// B : 16000 est a plus d'un trou de fermeture de son premier tic (20000) : ignoree.
		"B": {16000},
	}
	carries, _ := buildSkullCarries(scan, matchClock{origin: 0, step: 1000, frames: 100000}, presenceInconnue())
	if len(carries) != 4 {
		t.Fatalf("portages = %d, attendu 4", len(carries))
	}
	want := []struct {
		xuid   string
		t0, t1 int
	}{
		{"A", 571, 4000 + testHalfTickFrames},
		{"C", 5000 - testHalfTickFrames, 7000 + testHalfTickFrames},
		{"A", 8800, 10000 + testHalfTickFrames},
		{"B", 20000 - testHalfTickFrames, 22000 + testHalfTickFrames},
	}
	assertSkullBounds(t, carries, want)
}

// TestSkullDropAfterSurLeFilmMesure : les deux lachers d'un porteur. Le lacher se trouve dans la
// fenetre du train, sans jamais emprunter un portage voisin.
func TestSkullDropAfterSurLeFilmMesure(t *testing.T) {
	drops := []int{448305, 457842}
	cases := []struct{ start, lastTick, nextStart, want int }{
		{447023, 447838, 456956, 448305},
		{457385, 457600, 461213, 457842},
	}
	for _, c := range cases {
		got, ok := skullDropAfter(drops, nil, c.start, c.lastTick, c.nextStart)
		if !ok || got != c.want {
			t.Errorf("lacher apres le train %d..%d (suivant %d) = %d, %v ; attendu %d", c.start, c.lastTick, c.nextStart, got, ok, c.want)
		}
	}
	if got, ok := skullDropAfter([]int{452000, 448305}, nil, 447023, 447838, 456956); !ok || got != 448305 {
		t.Errorf("le lacher le plus precoce n'est pas retenu : %d, %v", got, ok)
	}
	if got, ok := skullDropAfter([]int{448305}, nil, 448306, 447838, 456956); ok {
		t.Errorf("lacher d'avant le debut du portage retenu : %d", got)
	}
	if got, ok := skullDropAfter([]int{447838 - skullTickGapMS - 1}, nil, 440000, 447838, 456956); ok {
		t.Errorf("lacher au-dela du trou de fermeture retenu : %d", got)
	}
	if got, ok := skullDropAfter([]int{447838 - skullTickGapMS}, nil, 440000, 447838, 456956); !ok || got != 447838-skullTickGapMS {
		t.Errorf("lacher au bord du trou refuse : %d, %v", got, ok)
	}
	if got, ok := skullDropAfter([]int{456956}, nil, 447023, 447838, 456956); ok {
		t.Errorf("lacher du portage suivant retenu : %d", got)
	}
	if got, ok := skullDropAfter(nil, nil, 447023, 447838, 456956); ok {
		t.Errorf("aucun lacher enregistre, mais une fin trouvee : %d", got)
	}
}

// TestSkullCarriesFinissentAuLacher : un portage dont le porteur a lache l'arme-balle finit a ce
// lacher ; un lacher d'avant le debut, un lacher du portage suivant et l'absence de lacher gardent
// la demi-fenetre.
func TestSkullCarriesFinissentAuLacher(t *testing.T) {
	recs, deaths := skullFixture()
	scan := skullTestScan(recs, deaths)
	scan.Drops = map[string][]int{
		// A : 4063 finit le premier train (dernier tic 4000, le suivant commence a 9000) ; 9500
		// finit le second et n'est jamais emprunte par le premier.
		"A": {4063, 9500},
		// C : 4999 precede son debut (5000) : lacher d'une autre periode.
		"C": {4999},
		// B : aucun lacher.
	}
	carries, _ := buildSkullCarries(scan, matchClock{origin: 0, step: 1000, frames: 100000}, presenceInconnue())
	if len(carries) != 4 {
		t.Fatalf("portages = %d, attendu 4", len(carries))
	}
	want := []struct {
		xuid   string
		t0, t1 int
	}{
		{"A", 1000 - testHalfTickFrames, 4063},
		{"C", 5000 - testHalfTickFrames, 7000 + testHalfTickFrames},
		{"A", 9000 - testHalfTickFrames, 9500},
		{"B", 20000 - testHalfTickFrames, 22000 + testHalfTickFrames},
	}
	assertSkullBounds(t, carries, want)
}

// TestSkullTakesEtDropsDeLaFamilleDuCrane : le filtre du canal des armes tenues. Une prise est une
// transition VERS la famille du crane, un lacher une transition DEPUIS elle ; une re-annonce
// (avant et apres egaux) n'est ni l'une ni l'autre ; une arme d'une autre famille est ignoree ;
// un siege que le pont ne nomme pas est laisse de cote.
func TestSkullTakesEtDropsDeLaFamilleDuCrane(t *testing.T) {
	const autre = uint32(0x1234abcd)
	changes := []types.HeldWeaponChange{
		{TimestampUS: 5_000_000, Slot: 1, Family: skullHeldFamily, Previous: autre},
		{TimestampUS: 6_000_000, Slot: 1, Family: skullHeldFamily, Previous: skullHeldFamily},
		{TimestampUS: 7_000_000, Slot: 1, Family: autre, Previous: skullHeldFamily},
		{TimestampUS: 8_000_000, Slot: 2, Family: skullHeldFamily, Previous: autre},
		{TimestampUS: 9_000_000, Slot: 1, Family: autre, Previous: autre},
		{TimestampUS: 10_000_000, Slot: 3, Family: skullHeldFamily, Previous: autre},
	}
	occupant := func(slot uint32, _ int) uint64 {
		switch slot {
		case 1:
			return 111
		case 2:
			return 222
		}
		return 0 // le siege 3 n'est pas nomme
	}
	takes := skullTakesOf(changes, occupant, 1000)
	if len(takes["111"]) != 1 || takes["111"][0] != 4000 || len(takes["222"]) != 1 || takes["222"][0] != 7000 || len(takes) != 2 {
		t.Errorf("prises = %v, attendu 111:[4000] et 222:[7000]", takes)
	}
	drops := skullDropsOf(changes, occupant, 1000)
	if len(drops["111"]) != 1 || drops["111"][0] != 6000 || len(drops) != 1 {
		t.Errorf("lachers = %v, attendu 111:[6000]", drops)
	}
}

func assertSkullBounds(t *testing.T, carries []SkullCarry, want []struct {
	xuid   string
	t0, t1 int
}) {
	t.Helper()
	for i, w := range want {
		if carries[i].XUID != w.xuid || carries[i].T0 != w.t0 || carries[i].T1 != w.t1 {
			t.Errorf("portage %d = %+v, attendu {%s %d %d}", i, carries[i], w.xuid, w.t0, w.t1)
		}
	}
}
