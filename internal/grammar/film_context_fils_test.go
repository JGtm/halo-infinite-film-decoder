package grammar

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFilsParDefautVautUn(t *testing.T) {
	if n := NewFilmContext(nil).Fils(); n != 1 {
		t.Fatalf("NewFilmContext : %d fils, 1 attendu", n)
	}
	if n := NewFilmContextForMap(nil, nil, nil).Fils(); n != 1 {
		t.Fatalf("NewFilmContextForMap : %d fils, 1 attendu", n)
	}
	if n := (&FilmContext{}).Fils(); n != 1 {
		t.Fatalf("contexte a zero : %d fils, 1 attendu", n)
	}
}

func TestPoserFilsBorneAuMoinsUn(t *testing.T) {
	c := NewFilmContext(nil)
	for _, cas := range []struct{ pose, attendu int }{{4, 4}, {1, 1}, {0, 1}, {-5, 1}, {8, 8}} {
		c.PoserFils(cas.pose)
		if n := c.Fils(); n != cas.attendu {
			t.Fatalf("PoserFils(%d) : Fils() = %d, %d attendu", cas.pose, n, cas.attendu)
		}
	}
}

// Le jeu de jetons borne les fils qui calculent : la chaine en detient un d'avance, les autres se prennent par
// SuivreLeCalcul(+1), attendent quand il n'y en a plus et se rendent par SuivreLeCalcul(-1).
// MUTATIONS : le jeton non pris a +1, non rendu a -1, le jeu pose a n au lieu de n-1 -> ROUGE.
func TestJeuDeFilsBorneLesFilsQuiCalculent(t *testing.T) {
	const fils, ouvriers = 3, 12
	fc := NewFilmContext(nil)
	fc.PoserFils(fils)
	var actifs, haut atomic.Int32
	actifs.Store(1) // la chaine principale, qui detient son jeton d'avance
	fc.PoserLeSuiviDuCalcul(func(delta int) {
		n := actifs.Add(int32(delta))
		for h := haut.Load(); delta > 0 && n > h && !haut.CompareAndSwap(h, n); h = haut.Load() {
		}
	})
	var jointure sync.WaitGroup
	for range ouvriers {
		jointure.Add(1)
		go func() {
			defer jointure.Done()
			fc.SuivreLeCalcul(1)
			time.Sleep(2 * time.Millisecond)
			fc.SuivreLeCalcul(-1)
		}()
	}
	jointure.Wait()
	if h := haut.Load(); h > fils {
		t.Errorf("%d fils ont calcule en meme temps, borne %d", h, fils)
	}
	if h := haut.Load(); h < fils {
		t.Errorf("%d fils au plus en meme temps : le jeu ne laisse pas calculer les %d fils permis", h, fils)
	}
	if n := actifs.Load(); n != 1 {
		t.Errorf("%d fils comptes a la fin, la chaine seule attendue : un jeton n'est pas rendu", n)
	}
}

// Les voies derivees partagent le jeu du parent : un fil de voie attend quand le parent et ses ouvriers ont
// tous les jetons, et repart quand l'un d'eux en rend un.
func TestJeuDeFilsEstPartageAvecLesVoies(t *testing.T) {
	fc := NewFilmContext(nil)
	fc.PoserFils(2) // la chaine detient un jeton, un seul est libre
	fc.SuivreLeCalcul(1)
	voie := fc.Deriver()
	obtenu := make(chan struct{})
	go func() {
		voie.SuivreLeCalcul(1)
		close(obtenu)
	}()
	select {
	case <-obtenu:
		t.Fatal("la voie a calcule alors que les deux jetons du jeu sont pris")
	case <-time.After(50 * time.Millisecond):
	}
	fc.SuivreLeCalcul(-1)
	select {
	case <-obtenu:
	case <-time.After(5 * time.Second):
		t.Fatal("la voie n'a pas repris le jeton rendu")
	}
	voie.SuivreLeCalcul(-1)
}

// A un fil il n'y a pas de jeu : SuivreLeCalcul ne bloque jamais et ne compte que pour le suivi.
func TestJeuDeFilsAbsentAUnFil(t *testing.T) {
	fc := NewFilmContext(nil)
	fc.PoserFils(1)
	if fc.jeu != nil {
		t.Fatal("un jeu de jetons existe a un fil")
	}
	fc.SuivreLeCalcul(1)
	fc.SuivreLeCalcul(1)
	fc.SuivreLeCalcul(-1)
	fc.SuivreLeCalcul(-1)
	fc.PoserFils(4)
	if got, want := len(fc.jeu), 3; got != want || cap(fc.jeu) != 4 {
		t.Errorf("jeu de %d jetons libres pour une capacite de %d, %d libres attendus pour 4 fils", got, cap(fc.jeu), want)
	}
	fc.PoserFils(1)
	if fc.jeu != nil {
		t.Error("le jeu survit a un retour a un fil")
	}
}
