//go:build research

package replay

// vitesse_appariee_research_test.go — LA VITESSE DU DECODEUR, MESUREE SUR LES DEUX BOBINES VERSIONNEES, POUR COMPARER DEUX
// VERSIONS.
//
// Ce fichier ne sert qu'a la mesure appariee (une version contre une autre) : il ne lit que les deux bobines de `testdata`
// (aucun film du parc, aucune donnee hors du depot) et n'utilise que l'interface exportee du paquet, qui est la meme a
// toutes les versions recentes. Pour comparer, copier CE fichier dans l'arbre de l'autre version (le module du decodeur a
// l'etiquette voulue), puis jouer la meme commande dans les deux arbres, machine au repos, l'une apres l'autre, plusieurs
// fois en alternant :
//
//	GOWORK=off go test -tags research -run '^$' -bench '^BenchmarkVitesseDesBobines$' -benchtime 20x -count 10 ./replay/
//
// Une bobine est un prefixe de film : le document qui en sort est partiel (c'est voulu, la bobine ne refuse que la marche
// des positions), mais la lecture des octets de la couche source, la grammaire de l'en-tete et du tableau, et les calques
// publies sur ce prefixe sont ceux d'une cuisson. Le benchmark ne juge pas la sortie ; la sortie identique entre deux
// versions se prouve par les goldens, pas ici.

import (
	"context"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
)

func BenchmarkVitesseDesBobines(b *testing.B) {
	entry := goldenEntryPourTest(&testing.T{})
	for _, dossier := range bobinesDuFond {
		film, err := source.LoadDir(dossier, nil)
		if err != nil {
			b.Fatalf("chargement de %s : %v", dossier, err)
		}
		b.Run(dossier[len(dossier)-8:], func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				// L'erreur d'une bobine (marche refusee) est attendue et ne fait pas partie de la mesure.
				_, _ = BuildFromFilm(context.Background(), "bobine", "halo_infinite", film,
					Options{MapQuant: &entry, RosterXUIDs: rosterDAppointDuFond})
			}
		})
	}
}
