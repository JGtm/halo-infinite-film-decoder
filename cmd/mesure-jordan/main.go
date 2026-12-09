// mesure-jordan : outil de mesure hors livraison. Pour chaque film, un film a la fois dans un processus, ecrit sous -sortie/<short8>.tsv
// une ligne par (match, joueur, arme) qui compare la regle actuelle de touches, les degats bruts, la methode proposee par un
// contributeur externe (Disrupteur) et une regle unifiee (cf. replay/mesure_jordan.go). Chaque argument est
// `<match_id>|<carte>[|<1 ou 0>]` ; le troisieme champ pose `RandomStarts` (modes a armes aleatoires : Fiesta, Castle Wars, Husky Raid),
// 0 par defaut. L'outil s'arrete si le processus depasse -plafond-go apres un film.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/filmcache"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const entete = "match_id\txuid\tarme\tarme_nom\ttirs_film\ttouches_actuelle\tdegats_bruts\ttouches_jordan\tjordan_applique\ttouches_unifiee\t" +
	"rattaches_sans_ambiguite\trattaches_ambigus\tnon_rattaches\tsuffisant\tignores_vehicule_objet\tnon_rattaches_heritables\ttouches_impact\t" +
	"touches_projectile_sans_arcs\ttouches_projectile_avec_arcs\ttouches_projectile_par_effet\tprojectile_applique\t" +
	"touches_projectile_vehicules\ttouches_projectile_objets"

// specDeFilm est un argument decoupe.
type specDeFilm struct {
	id, carte  string
	aleatoires bool
}

func lireSpec(s string) (specDeFilm, error) {
	p := strings.Split(s, "|")
	if len(p) < 2 || len(p) > 3 || len(p[0]) < 8 {
		return specDeFilm{}, fmt.Errorf("%q : attendu <match_id>|<carte>[|<1 ou 0>]", s)
	}
	sp := specDeFilm{id: p[0], carte: p[1]}
	if len(p) == 3 {
		switch p[2] {
		case "1":
			sp.aleatoires = true
		case "0", "":
		default:
			return specDeFilm{}, fmt.Errorf("%q : troisieme champ %q, 1 ou 0 attendu", s, p[2])
		}
	}
	return sp, nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ligneTSV rend une ligne de mesure ; aucun champ ne porte de tabulation.
func ligneTSV(l replay.LigneJordan) string {
	return fmt.Sprintf("%s\t%s\t%s\t%s\t%d\t%.2f\t%d\t%.2f\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.2f\t%.2f\t%.2f\t%d\t%d\t%d", l.MatchID, l.XUID, l.Arme,
		strings.ReplaceAll(l.ArmeNom, "\t", " "), l.TirsFilm, l.TouchesActuelle, l.DegatsBruts, l.TouchesJordan, b2i(l.JordanApplique),
		l.TouchesUnifiee, l.RattachesSansAmbiguite, l.RattachesAmbigus, l.NonRatt, b2i(l.Suffisant), l.IgnoresVehiculeObjet,
		l.NonRattachesHeritables, l.TouchesImpact, l.TouchesProjetSansArcs, l.TouchesProjetAvecArcs, l.TouchesProjetParEffet,
		b2i(l.ProjetApplique), l.TouchesProjetVehicules, l.TouchesProjetObjets)
}

func ecrire(chemin string, lignes []replay.LigneJordan) error {
	f, err := os.Create(chemin)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	fmt.Fprintln(w, entete)
	for _, l := range lignes {
		fmt.Fprintln(w, ligneTSV(l))
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func mesurer(racine, sortie, arg string, cat *decfilm.MapQuantCatalog) error {
	sp, err := lireSpec(arg)
	if err != nil {
		return err
	}
	short8 := sp.id[:8]
	entry, err := cat.Lookup(sp.carte)
	if err != nil {
		return fmt.Errorf("%s : carte %q : %w", short8, sp.carte, err)
	}
	film, _, err := filmcache.LoadFilmDir(filepath.Join(racine, short8))
	if err != nil {
		return fmt.Errorf("%s : lecture : %w", short8, err)
	}
	_, lignes, err := replay.BuildFromFilmPourMesure(context.Background(), sp.id, "halo_infinite", film,
		replay.Options{MapQuant: &entry, RandomStarts: sp.aleatoires})
	if err != nil {
		return fmt.Errorf("%s : decodage : %w", short8, err)
	}
	return ecrire(filepath.Join(sortie, short8+".tsv"), lignes)
}

func main() {
	racine := flag.String("racine", "", "dossier des films decoupes, un sous-dossier par short8 (lecture seule, obligatoire)")
	catalogue := flag.String("catalogue", "", "catalogue des bornes de carte")
	sortie := flag.String("sortie", "", "dossier des TSV produits")
	plafond := flag.Int64("plafond-go", 6, "tas maximal en Go apres un film")
	liste := flag.String("liste", "", "fichier des arguments, un par ligne (en plus des arguments de la ligne de commande)")
	flag.Parse()
	if *racine == "" || *catalogue == "" || *sortie == "" {
		fmt.Fprintln(os.Stderr, "-racine, -catalogue et -sortie sont obligatoires")
		os.Exit(2)
	}
	args := flag.Args()
	if *liste != "" {
		octets, err := os.ReadFile(*liste)
		if err != nil {
			fmt.Fprintln(os.Stderr, "liste :", err)
			os.Exit(1)
		}
		for _, l := range strings.Split(string(octets), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				args = append(args, l)
			}
		}
	}
	debug.SetMemoryLimit(*plafond << 30)
	cat, err := decfilm.LoadMapQuantCatalog(*catalogue)
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalogue :", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*sortie, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "sortie :", err)
		os.Exit(1)
	}
	echecs := 0
	for i, arg := range args {
		err := mesurer(*racine, *sortie, arg, cat)
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		if err != nil {
			echecs++
			fmt.Fprintln(os.Stderr, "ECHEC", err)
		} else {
			fmt.Fprintf(os.Stderr, "fait %d/%d %s tas=%d Mo\n", i+1, len(args), arg[:8], ms.HeapAlloc>>20)
		}
		if int64(ms.Sys) > *plafond<<30 {
			fmt.Fprintln(os.Stderr, "ARRET : memoire du processus au-dessus du plafond")
			os.Exit(3)
		}
	}
	fmt.Printf("films %d, en echec %d\n", len(args), echecs)
}
