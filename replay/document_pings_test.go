package replay

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Chaque ping lu finit dans UNE case, publié ou avant l'origine, et la somme rend les messages lus. Aucun
// seuil d'identité : un ping sans référence ni position est publié quand même ; `coverage.pings` dit combien
// en portent une. MUTATIONS : un ping incomplet écarté, une référence ou une liste relabelisée : ROUGE.
func TestLaCouvertureDesPingsSeReferme(t *testing.T) {
	const origin, step = 1_000_000, 100_000
	x, y, z := float32(12.5), float32(-3.25), float32(0.5)
	pings := []types.PlayerCallout{
		{TimestampUS: 500_000, R5: 7, HasPosition: true, X: x, Y: y, Z: z}, // avant l'origine
		{
			TimestampUS: 4_000_000, R5: 3, HasPosition: true, X: x, Y: y, Z: z,
			HasRef0: true, Ref0: types.LifeKey{Slot: 11, Gen: 1},
			HasRef2: true, Ref2: types.LifeKey{Slot: 22, Gen: 2},
			List1: []types.CalloutRef{{Index: 9, Gen: 1}},
		},
		{TimestampUS: 5_000_000}, // aucun champ optionnel
	}
	out, cov := buildPings(pings, origin, step)
	if cov.Read != 3 || cov.Published != 2 || cov.BeforeOrigin != 1 || cov.Published+cov.BeforeOrigin != cov.Read {
		t.Fatalf("couverture %+v : 3 lus, 2 publiés, 1 avant l'origine attendus", cov)
	}
	if cov.WithPosition != 1 || cov.WithRef0 != 1 || cov.WithRef1 != 0 || cov.WithRef2 != 1 {
		t.Fatalf("compteurs par champ %+v", cov)
	}
	if len(out) != 2 {
		t.Fatalf("%d pings publiés, 2 attendus", len(out))
	}
	p0 := out[0]
	if p0.T != 30 || p0.R5 != 3 || p0.X == nil || *p0.X != x || p0.Y == nil || *p0.Y != y || p0.Z == nil || *p0.Z != z {
		t.Errorf("ping 0 : %+v", p0)
	}
	if p0.Ref0 == nil || *p0.Ref0 != (PingRef{Index: 11, Gen: 1}) || p0.Ref1 != nil || p0.Ref2 == nil || *p0.Ref2 != (PingRef{Index: 22, Gen: 2}) {
		t.Errorf("références %+v %+v %+v : {11,1}, absente, {22,2} attendues", p0.Ref0, p0.Ref1, p0.Ref2)
	}
	if !reflect.DeepEqual(p0.List1, []PingRef{{Index: 9, Gen: 1}}) || len(p0.List2) != 0 {
		t.Errorf("listes %+v %+v", p0.List1, p0.List2)
	}
	if p1 := out[1]; p1.X != nil || p1.Ref0 != nil || p1.Ref1 != nil || p1.Ref2 != nil || len(p1.List1) != 0 || len(p1.List2) != 0 {
		t.Errorf("ping sans champ publié avec l'un d'eux : %+v", p1)
	}
}

// Aucun ping lu ne publie rien et ne fait pas rougir le pas (0 pour un film sans origine, comme les autres
// calques datés).
func TestBuildPingsSansPings(t *testing.T) {
	if out, cov := buildPings(nil, 0, 0); out != nil || cov.Read != 0 {
		t.Errorf("pings=%+v cov=%+v : nil et aucun lu attendus", out, cov)
	}
	if out, cov := buildPings([]types.PlayerCallout{{TimestampUS: 1}}, 0, 0); out != nil || cov.Read != 1 {
		t.Errorf("pas nul : pings=%+v cov=%+v : nil et 1 lu attendus (non publiable sans pas)", out, cov)
	}
}

// Un ping lu dans ses événements de jeu publie son pingeur, son lieu, son texte, son drapeau d'ennemi et son genre.
func TestBuildPingsDesEvenements(t *testing.T) {
	in := []types.PlayerCallout{
		{TimestampUS: 1_000_000 + 2*33_000, FromEvent: true, Pinger: 2, Enemy: true, Kind: 2, HasKind: true,
			Location: 7, HasLocation: true, Text: 0x34078605, X: 1, Y: 2, Z: 3, HasPosition: true},
		{TimestampUS: 1_000_000 + 5*33_000, FromEvent: true, Pinger: 4, Enemy: true, Text: 0xfa73402f},
	}
	out, cov := buildPings(in, 1_000_000, 33_000)
	if len(out) != 2 || cov.FromEvents != 2 || cov.WithPosition != 1 {
		t.Fatalf("%d publiés, %d d'événements, %d positions", len(out), cov.FromEvents, cov.WithPosition)
	}
	a, b := out[0], out[1]
	if !a.Event || a.T != 2 || a.Pinger == nil || *a.Pinger != 2 || !a.Enemy || a.Kind == nil || *a.Kind != 2 ||
		a.Location == nil || *a.Location != 7 || a.X == nil || *a.X != 1 {
		t.Fatalf("ping de plusieurs ennemis %+v", a)
	}
	if !b.Event || *b.Pinger != 4 || !b.Enemy || b.Kind != nil || b.Location != nil || b.X != nil || b.Text != 0xfa73402f {
		t.Fatalf("ping d'un ennemi %+v", b)
	}
}

// Le complément des faits porte les pings tels que lus : les deux formes, avec et sans champ optionnel.
func TestLesPingsVoyagentDansLesFaits(t *testing.T) {
	in := []types.PlayerCallout{
		{TimestampUS: 4_000_000, R5: 3, HasPosition: true, X: 1.5, Y: -2, Z: 3,
			HasRef0: true, Ref0: types.LifeKey{Slot: 11, Gen: 1}, HasRef2: true, Ref2: types.LifeKey{Slot: 22, Gen: 2},
			List1: []types.CalloutRef{{Index: 9, Gen: 1}}, List2: []types.CalloutRef{{Index: 4, Gen: 3}, {Index: 5}}},
		{TimestampUS: 4_500_000, FromEvent: true, Pinger: 2, Enemy: true, Kind: 2, HasKind: true, Location: 7, HasLocation: true,
			Text: 0x34078605, X: 1, Y: 2, Z: 3, HasPosition: true},
		{TimestampUS: 5_000_000},
	}
	w := &gwriter{}
	encodePings(w, in)
	r := &greader{b: w.b}
	got := decodePings(r)
	if r.err != nil || r.off != len(r.b) || !reflect.DeepEqual(in, got) {
		t.Fatalf("aller-retour : err %v, %d/%d octets, relu %+v", r.err, r.off, len(r.b), got)
	}
	w = &gwriter{}
	encodePings(w, nil)
	if got := decodePings(&greader{b: w.b}); got != nil {
		t.Errorf("une liste vide se relit %+v, nil attendu", got)
	}
}

// Le nombre d'ennemis d'un ping suit son texte : un, plusieurs (le sous-type 4 quand il est plausible, deux sinon), aucun.
func TestPingEnemyCount(t *testing.T) {
	n := func(v uint64) *uint64 { return &v }
	for _, tc := range []struct {
		p    Ping
		want int
	}{
		{Ping{Text: 0xfa73402f, Enemy: true}, 1},
		{Ping{Text: 0xfa73402f, Enemy: true, Kind: n(5)}, 1},
		{Ping{Text: 0x34078605, Enemy: true, Kind: n(3)}, 3},
		{Ping{Text: 0x34078605, Enemy: true}, 2},
		{Ping{Text: 0x34078605, Enemy: true, Kind: n(1 << 20)}, 2},
		{Ping{Text: 0x5752b16e, Kind: n(3)}, 0},
		{Ping{}, 0},
	} {
		if got := tc.p.EnemyCount(); got != tc.want {
			t.Errorf("%+v : %d ennemi(s), %d attendu(s)", tc.p, got, tc.want)
		}
	}
}
