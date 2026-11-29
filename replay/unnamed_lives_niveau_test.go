package replay

// unnamed_lives_niveau_test.go : LE NIVEAU DU JOURNAL DES VIES SANS IDENTITE.
//
// Un pont qui laisse des vies sans nom est un defaut (erreur). Un film sans aucun pont d'identite, dont le format n'ecrit
// rien pour nommer une vie, est un etat connu du format (avertissement qui le dit).
//
// MUTATION : ignorer `sansPont` dans [logUnnamedLives] - ROUGE.

import (
	"context"
	"log/slog"
	"strings"
	"testing"
)

// niveauxCaptes recueille les niveaux et les messages du journal.
type niveauxCaptes struct{ lignes *[]string }

func (niveauxCaptes) Enabled(context.Context, slog.Level) bool { return true }
func (h niveauxCaptes) Handle(_ context.Context, r slog.Record) error {
	*h.lignes = append(*h.lignes, r.Level.String()+" "+r.Message)
	return nil
}
func (h niveauxCaptes) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h niveauxCaptes) WithGroup(string) slog.Handler      { return h }

func journalDuResidu(t *testing.T, o origineDuResidu) []string {
	t.Helper()
	var lignes []string
	ancien := slog.Default()
	slog.SetDefault(slog.New(niveauxCaptes{lignes: &lignes}))
	defer slog.SetDefault(ancien)
	tracks := []Track{{Slot: 512, StartFrame: 3, EndFrame: 90}}
	logUnnamedLives(context.Background(), "m", tracks, unnamedLivesReport{remaining: 1}, o)
	return lignes
}

func TestLogUnnamedLives_UnPontQuiLaisseUneVieSansNomEstUneErreur(t *testing.T) {
	var erreurs int
	for _, l := range journalDuResidu(t, origineDuResidu{}) {
		if strings.HasPrefix(l, "ERROR ") && strings.Contains(l, "defaut de nommage") {
			erreurs++
		}
	}
	if erreurs != 1 {
		t.Errorf("erreurs de nommage = %d, attendu 1", erreurs)
	}
}

func TestLogUnnamedLives_UnFilmSansPontEstUnAvertissement(t *testing.T) {
	lignes := journalDuResidu(t, origineDuResidu{sansPont: true})
	for _, l := range lignes {
		if strings.HasPrefix(l, "ERROR ") {
			t.Fatalf("erreur pour un film sans pont : %q", l)
		}
	}
	if len(lignes) == 0 || !strings.HasPrefix(lignes[len(lignes)-1], "WARN ") || !strings.Contains(lignes[len(lignes)-1], "sans pont") {
		t.Errorf("journal = %v, attendu un avertissement qui nomme l'absence de pont", lignes)
	}
}

func TestLogUnnamedLives_UnFilmLuSansRosterEstUnAvertissement(t *testing.T) {
	lignes := journalDuResidu(t, origineDuResidu{sansRoster: true})
	for _, l := range lignes {
		if strings.HasPrefix(l, "ERROR ") {
			t.Fatalf("erreur pour un film lu sans roster : %q", l)
		}
	}
	if len(lignes) == 0 || !strings.HasPrefix(lignes[len(lignes)-1], "WARN ") || !strings.Contains(lignes[len(lignes)-1], "sans roster") {
		t.Errorf("journal = %v, attendu un avertissement qui nomme l'absence de roster", lignes)
	}
}
