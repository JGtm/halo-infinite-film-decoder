package decfilm_test

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
)

// TestScanFilmPlayerTableSansRegistreRefuseSansSiege : une bobine sans `chunk_00` n'a pas de table
// des joueurs ; la facade rend une table vide et son refus nomme, jamais une table partielle.
// MUTATIONS : une table lue ou des sieges rendus sans registre : ROUGES.
func TestScanFilmPlayerTableSansRegistreRefuseSansSiege(t *testing.T) {
	film, err := decfilm.LoadDir("../replay/testdata/minifilm_000d5950", nil)
	if err != nil {
		t.Fatal(err)
	}
	var table decfilm.FilmPlayerTable
	table, _ = decfilm.ScanFilmPlayerTable(film)
	if table.Refusal == decfilm.FilmTableRead || len(table.Seats) != 0 || table.Lue() {
		t.Fatalf("sans registre : %+v", table)
	}
}

// TestOriginOtherSourceEstCelleDeLaCouche : la constante de la facade est la valeur que la couche
// des kills publie pour une source qui appartient a un autre joueur.
func TestOriginOtherSourceEstCelleDeLaCouche(t *testing.T) {
	if decfilm.OriginOtherSource != "source-autre-joueur" {
		t.Fatalf("OriginOtherSource = %q", decfilm.OriginOtherSource)
	}
	var o decfilm.Origin = decfilm.OriginOtherSource
	if o == decfilm.OriginSelfSource || o == decfilm.OriginBotKiller {
		t.Fatal("OriginOtherSource se confond avec une autre origine")
	}
}
