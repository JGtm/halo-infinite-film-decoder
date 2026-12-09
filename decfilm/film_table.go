package decfilm

// film_table.go — LA TABLE DES JOUEURS DU FILM, PAR LA FACADE.
//
// La table (`chunk_00` : pour chaque siege occupe, le xuid et le gamertag que le jeu a ecrits) est lue
// par la grammaire ; la facade la re-exporte. Un hote s'en sert pour nommer un tueur qui n'est jamais
// mort et que le fil des morts ne nomme donc pas.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
)

// FilmPlayerTable est ce que la table du film donne, et ce que sa lecture a coute : les sieges
// occupes (`Seats[].XUID`, `Seats[].Gamertag`), le build lu, et le refus nomme quand elle n'est pas lue.
type FilmPlayerTable = grammar.FilmPlayerTable

// ScanFilmPlayerTable lit la table des joueurs du film, ses sieges lus aux listes de la session : c'est
// la MEME table que la cuisson, les bots non epingles et le kill-feed lisent (la lecture brute, dont le
// rang n'est pas toujours le siege, n'est appelee par aucun lecteur ; garde-rail de la grammaire). Elle
// ne rend jamais de table partielle : un echec est un refus nomme (`Refusal`), accompagne de l'erreur
// qui l'a motive.
func ScanFilmPlayerTable(film *source.Film) (FilmPlayerTable, error) {
	lue, err := grammar.ScanFilmPlayerTableAuxListages(film)
	return lue.Table, err
}
