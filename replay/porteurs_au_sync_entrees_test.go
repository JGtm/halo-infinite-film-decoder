package replay

// porteurs_au_sync_entrees_test.go — LE DOCUMENT INTERNE DU SYNC NOMME UNE PRISE PAR L'ENTREE DE SON ENTITE, COMME LA
// CUISSON.
//
// Le calque du drapeau complete le pont d'identite par l'entree de l'entite du tableau des scores et les plages de
// listage ([flagEntryNamesOf]). Cette lecture exige trois options : les entrees, leurs denominateurs et l'origine
// d'horloge du film (l'instant d'un enregistrement se pose sur l'horloge des paquets par elle). La cuisson les pose par
// `FilmInputs.applyTo` ; le document interne du sync doit les poser aussi, sans quoi ses portages perdent les prises
// que le document publie nomme ainsi.
//
// MUTATIONS VUES ROUGES : ne plus poser les entrees, leurs denominateurs ou l'origine dans `optionsDuRegistre`.

import (
	"slices"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Les identifiants de ce test sont fictifs.
const (
	origineFictiveUS     = uint64(50_000_000)
	xuidEntreeSyncFictif = 7003
)

// lecturesDEntreesFictives : deux lignes d'equipe (la disposition prouvee), la ligne de l'entite 8 tenue par
// l'identifiant moteur 3 depuis 1 s de film, et la plage qui liste xuidEntreeSyncFictif sous cet identifiant.
func lecturesDEntreesFictives() siegesEtOccupants {
	return siegesEtOccupants{
		entrees: []types.StatborgEntry{
			{Slot: 0, TS: origineFictiveUS, Kind: types.StatborgEntryTeam, ID: 0},
			{Slot: 1, TS: origineFictiveUS, Kind: types.StatborgEntryTeam, ID: 1},
			{Slot: 8, TS: origineFictiveUS + 1_000_000, Kind: types.StatborgEntryPlayer, ID: 3},
		},
		statsEntrees:  types.StatborgEntryStats{Scanned: true, Records: 3, Read: 3},
		listages:      []types.RosterListing{{XUID: xuidEntreeSyncFictif, Slot: 3, FromUS: origineFictiveUS}},
		statsListages: types.RosterListingStats{Scanned: true},
	}
}

func TestLeDocumentInterneNommeLesPrisesParLEntreeCommeLaCuisson(t *testing.T) {
	so := lecturesDEntreesFictives()
	sync := EntreePorteursAuSync{}.optionsDuRegistre(nil, so, origineFictiveUS)

	var cuisson Options
	FilmInputs{
		RosterListings: so.listages, RosterListingStats: so.statsListages,
		StatborgEntries: so.entrees, StatborgEntryStats: so.statsEntrees,
		FilmClockOriginUS: origineFictiveUS,
	}.applyTo(&cuisson)

	// Une prise a 6 s du film sur le slot de record 16 (l'entite 8) : la cuisson la nomme par l'entree.
	const slotDeRecord, instantMS = 16, 6_000
	attendu := flagEntryNamesOf(cuisson, nil).holder(slotDeRecord, instantMS, 0)
	if attendu != "7003" {
		t.Fatalf("la cuisson nomme la prise %q, attendu 7003 : la fixture ne prouve rien", attendu)
	}
	names := flagEntryNamesOf(sync, nil)
	if names == nil {
		t.Fatalf("le document interne ne lit pas les entrees du tableau (entrees %d, lues %v, origine %d)",
			len(sync.StatborgEntries), sync.StatborgEntryStats.Scanned, sync.FilmClockOriginUS)
	}
	if got := names.holder(slotDeRecord, instantMS, 0); got != attendu {
		t.Fatalf("le document interne nomme la prise %q, la cuisson %q : l'origine d'horloge (%d) ou les entrees "+
			"manquent au sync", got, attendu, sync.FilmClockOriginUS)
	}
}

// TestLeDocumentInterneLitLOrigineDuFilm : l'origine que `optionsDuRegistre` pose est celle que le film ecrit, lue par
// la lecture de la cuisson ([grammar.ScanClockOrigin]). Mutation vue rouge : passer zero a `optionsDuRegistre` dans
// `DocumentInterne`.
func TestLeDocumentInterneLitLOrigineDuFilm(t *testing.T) {
	appels := appelsParFonction(t)
	if !slices.Contains(appels["DocumentInterne"], "origineDuFilmAuSync") {
		t.Errorf("DocumentInterne n'appelle pas origineDuFilmAuSync : les entrees du tableau ne nommeraient aucune prise")
	}
	if !slices.Contains(appels["origineDuFilmAuSync"], "ScanClockOrigin") {
		t.Errorf("origineDuFilmAuSync ne lit pas l'origine par grammar.ScanClockOrigin, la lecture de la cuisson")
	}
}
