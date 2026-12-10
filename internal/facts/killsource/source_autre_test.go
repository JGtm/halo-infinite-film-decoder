package killsource

// source_autre_test.go — temoins du temps 3b (hybrid_autre.go) et du test de source de la victime au
// paquet de la ligne du fil (match_paquet.go).
//
// Mutations qui doivent les faire rougir : retirer `parLaFenetre` de la garde de
// [pass.runOtherSource] (le cas de la fenetre publie), retirer la branche `||` de
// [pass.runSelfSource] (la ligne de la grenade a plasma reste non publiee), ou donner
// [decodeCtx.selfSourceAuPaquet] au cas de la fenetre.

import "testing"

// passeAutreSource rejoue les temps de la passe sur une ligne du fil, sans film : K credite par le
// fil, V la victime, T un tiers.
func passeAutreSource(t *testing.T, walk []candidate, pairs []feedEvent) *pass {
	t.Helper()
	kf := &killFeed{names: []string{"K", "V", "T"}, xuidDe: map[string]uint64{}, pairs: pairs}
	r := buildRoster(kf, botMeta{}, true, FilmTable{}, indexParMotif{})
	r.perm = []int{0, 1, 2}
	c := &decodeCtx{roster: r, feed: kf, opts: DefaultOptions()}
	p := &pass{ctx: c, byTime: map[int]Kill{}, botUsed: map[[3]int]bool{}, fantomes: map[int]bool{}}
	p.population(walk, nil, 0)
	p.runStrong()
	p.runSelfSource()
	p.runBots()
	p.runBotKillers()
	p.runOtherSource()
	return p
}

// ligneDuFeed : la ligne `K -> V` du fil a 1000 ms, ecrite au paquet (1, 5).
func ligneDuFeed() []feedEvent {
	return []feedEvent{{timeMS: 1000, killer: "K", victim: "V", paquet: paquetID{chunk: 1, pidx: 5, ok: true}}}
}

func TestSourceAutreJoueur_PublieeAuPaquetDeLaLigne(t *testing.T) {
	frag := candidate{chunk: 1, pidx: 5, bit: 10, ms: 1000, victim: 1, killer: 2, tag: 0xda3b5ba4}
	p := passeAutreSource(t, []candidate{frag}, ligneDuFeed())
	k, ok := p.byTime[1000]
	if !ok {
		t.Fatal("la ligne du fil dont l etat de mort nomme un tiers comme source n est pas publiee")
	}
	if k.Read.Origin != OriginOtherSource || !k.Diverges || k.Feed.Killer != "K" || k.Victim != "V" {
		t.Errorf("ligne = origine %q diverge %v tueur %q victime %q ; attendu %q true K V",
			k.Read.Origin, k.Diverges, k.Feed.Killer, k.Victim, OriginOtherSource)
	}
	if k.Source.Tag != 0xda3b5ba4 {
		t.Errorf("tag de la source = %08x ; attendu da3b5ba4, celui de l etat de mort", k.Source.Tag)
	}
	if p.otherStats.Published != 1 {
		t.Errorf("OtherSource.Published = %d ; attendu 1", p.otherStats.Published)
	}
}

func TestSourceAutreJoueur_LaFenetreSeuleNePubliePas(t *testing.T) {
	frag := candidate{chunk: 1, pidx: 6, bit: 10, ms: 1100, victim: 1, killer: 2, tag: 0xda3b5ba4}
	p := passeAutreSource(t, []candidate{frag}, ligneDuFeed())
	if k, ok := p.byTime[1000]; ok {
		t.Errorf("un etat de mort apparie par la fenetre seule a publie %+v", k)
	}
}

func TestSourceAutreJoueur_LeCoupleExactGardeLaPriorite(t *testing.T) {
	exact := candidate{chunk: 1, pidx: 5, bit: 10, ms: 1000, victim: 1, killer: 0, tag: 0xf3c1f9a8}
	tiers := candidate{chunk: 1, pidx: 5, bit: 40, ms: 1000, victim: 1, killer: 2, tag: 0xda3b5ba4}
	p := passeAutreSource(t, []candidate{exact, tiers}, ligneDuFeed())
	if k := p.byTime[1000]; k.Read.Origin != OriginCredit || k.Source.Tag != 0xf3c1f9a8 {
		t.Errorf("ligne = origine %q tag %08x ; attendu le couple exact (%q, f3c1f9a8)",
			k.Read.Origin, k.Source.Tag, OriginCredit)
	}
	if p.otherStats.Published != 0 {
		t.Errorf("OtherSource.Published = %d sur un instant que le couple exact couvrait", p.otherStats.Published)
	}
}

func TestSourceDeLaVictime_TagFaibleCatalogueAuPaquet(t *testing.T) {
	if !isCatalogued(0x0000d627) {
		t.Fatal("temoin sans valeur : 0000d627 (grenade a plasma collee) n est pas au catalogue des degats")
	}
	for _, cas := range []struct {
		nom     string
		cd      candidate
		publiee bool
	}{
		{"au paquet de la ligne du fil", candidate{chunk: 1, pidx: 5, bit: 10, ms: 1000, victim: 1, killer: 1, tag: 0x0000d627}, true},
		{"par la fenetre seule", candidate{chunk: 1, pidx: 7, bit: 10, ms: 1200, victim: 1, killer: 1, tag: 0x0000d627}, false},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			p := passeAutreSource(t, []candidate{cas.cd}, ligneDuFeed())
			k, ok := p.byTime[1000]
			if ok != cas.publiee {
				t.Fatalf("publiee = %v ; attendu %v", ok, cas.publiee)
			}
			if ok && (k.Read.Origin != OriginSelfSource || !k.Diverges) {
				t.Errorf("ligne = origine %q diverge %v ; attendu %q true", k.Read.Origin, k.Diverges, OriginSelfSource)
			}
		})
	}
}

func TestCopierLesXUID_LaCopieEstIndependante(t *testing.T) {
	src := map[string]uint64{"A": 1}
	cp := copierLesXUID(src)
	cp["B"] = 2
	cp["A"] = 9
	if len(src) != 1 || src["A"] != 1 {
		t.Errorf("ecrire dans la copie a modifie la carte du decodage : %v", src)
	}
}
