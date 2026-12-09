package killsource

// feed_xuids_test.go — temoin de [Result.FeedXUIDs] : la carte « gamertag du fil vers xuid » rendue
// par le decodage, sur les paquets reels de la mini-bobine versionnee.
//
// Mutation qui doit le faire rougir : ne pas remplir `FeedXUIDs` dans [Decode], ou rendre la carte du
// decodage elle-meme au lieu d une copie.

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
)

func TestFeedXUIDsDeLaMiniBobine(t *testing.T) {
	src, err := source.LoadDir(miniBobineDir, nil)
	if err != nil {
		t.Fatalf("mini-bobine illisible sous %s : %v", miniBobineDir, err)
	}
	res, err := Decode(t.Context(), miniBobineFilm, src, optionsDeLaBobine(t))
	if err != nil {
		t.Fatalf("Decode sur la mini-bobine : %v", err)
	}
	if len(res.FeedXUIDs) == 0 {
		t.Fatal("FeedXUIDs est vide : le fil de la mini-bobine nomme des joueurs avec leur xuid")
	}
	for nom, xuid := range res.FeedXUIDs {
		if nom == "" || xuid == 0 {
			t.Errorf("entree invalide : %q -> %d", nom, xuid)
		}
	}
	// Chaque tueur publie par le fil a son xuid dans la carte.
	for _, k := range res.Kills {
		if k.Feed.Present && k.Feed.Killer != "" && res.FeedXUIDs[k.Feed.Killer] == 0 {
			t.Errorf("le tueur %q d une ligne publiee n a pas de xuid dans FeedXUIDs", k.Feed.Killer)
		}
	}
}
