//go:build gamefiles

package weaponcanon

// canons_gamefiles_test.go — le générateur et le test de fraîcheur de `data/canons.tsv`, sur l'installation locale de
// Halo Infinite. Lecture seule du jeu ; Skip propre s'il n'est pas installé. Voir la doc du paquet pour les commandes.
//
// Racine du jeu : variable HALO_INFINITE_DEPLOY (le dossier `deploy` de l installation ;
// nom neutre, sans lien avec une application). Le jeu répartit ses tags `weap` sur plusieurs archives (globals, niveaux, menus) : toutes sont lues, un
// tag vu dans plusieurs est pris une fois.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JGtm/halo-infinite-files-reader/himodule"
	"github.com/JGtm/halo-infinite-files-reader/hiweapon"
)

// lireLesCanons rend, par tag `weap` de l'installation, ses canons.
func lireLesCanons(t *testing.T) map[uint32][]hiweapon.Barrel {
	t.Helper()
	racine := os.Getenv("HALO_INFINITE_DEPLOY")
	if racine == "" {
		t.Skip("HALO_INFINITE_DEPLOY non posee : la definir sur le dossier `deploy` de Halo Infinite")
	}
	var modules []string
	_ = filepath.WalkDir(racine, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".module") {
			modules = append(modules, p)
		}
		return nil
	})
	if len(modules) == 0 {
		t.Skipf("aucun module sous %s", racine)
	}
	out := map[uint32][]hiweapon.Barrel{}
	for _, chemin := range modules {
		m, err := himodule.Open(chemin)
		if err != nil {
			t.Fatalf("ouvrir %s : %v", filepath.Base(chemin), err)
		}
		for _, f := range m.Files("weap") {
			if _, deja := out[f.GlobalID]; deja {
				continue
			}
			octets, err := m.Extract(f)
			if err != nil {
				t.Fatalf("extraire weap %08x : %v", f.GlobalID, err)
			}
			barils, err := hiweapon.ReadBarrels(octets)
			if err != nil {
				t.Fatalf("lire les canons de weap %08x : %v", f.GlobalID, err)
			}
			out[f.GlobalID] = barils
		}
		_ = m.Close()
	}
	return out
}

// lignesDeDonnees rend les lignes de la table pour ces canons, triées par identifiant.
func lignesDeDonnees(canons map[uint32][]hiweapon.Barrel) []string {
	var lignes []string
	for tag, b := range canons {
		lignes = append(lignes, ligneDe(tag, b))
	}
	slices.Sort(lignes)
	return lignes
}

// ligneDe écrit la ligne d'une arme : identifiant, canons, tirs par pression (bornes), projectiles par tir, cadence (bornes).
func ligneDe(tag uint32, b []hiweapon.Barrel) string {
	champs := []string{fmt.Sprintf("%016x", IDCatalogue(tag)), strconv.Itoa(len(b)), "0", "0", "0", "0", "0"}
	if len(b) > 0 {
		p := b[0]
		champs[2], champs[3] = strconv.Itoa(p.ShotsPerFire[0]), strconv.Itoa(p.ShotsPerFire[1])
		champs[4] = strconv.Itoa(p.ProjectilesPerShot)
		champs[5] = strconv.FormatFloat(float64(p.RoundsPerSecond[0]), 'g', -1, 32)
		champs[6] = strconv.FormatFloat(float64(p.RoundsPerSecond[1]), 'g', -1, 32)
	}
	return strings.Join(champs, "\t")
}

// entete est l'en-tête de provenance et de licence du fichier généré.
const entete = `# CANONS DES ARMES du jeu, par tag weap : combien de canons, et pour le premier canon les tirs par pression de
# gachette (bornes), les projectiles par tir et la cadence en tirs par seconde (bornes).
#
# PROVENANCE. Calcule sur une installation de Halo Infinite en lisant le bloc barrels de chaque tag weap avec la brique
# halo-infinite-files-reader (paquet hiweapon, brique sous GPL-3.0). Les decalages du bloc barrels ont ete mesures
# par llampwall (projet hindsight / infinite-theater-3d). Le fichier ne garde que des nombres : aucun octet du jeu.
# Regenere par : go test -tags gamefiles ./weaponcanon -run '^TestRegenerer$' (voir la doc du paquet).
#
# colonnes : id<TAB>canons<TAB>tirs_min<TAB>tirs_max<TAB>projectiles<TAB>cadence_min<TAB>cadence_max
# id = (tag weap << 32) | 42c9679f ; une arme sans canon (marteau, epee) : canons 0 et des zeros.
`

func TestRegenerer(t *testing.T) {
	canons := lireLesCanons(t)
	if os.Getenv("WEAPONCANON_ECRIRE") == "" {
		t.Skip("WEAPONCANON_ECRIRE non posee : ce test ecrit data/canons.tsv")
	}
	lignes := lignesDeDonnees(canons)
	texte := fmt.Sprintf("%s# date=%s armes=%d\n%s\n", entete, time.Now().Format("2006-01-02"), len(lignes), strings.Join(lignes, "\n"))
	if err := os.WriteFile(filepath.Join("data", "canons.tsv"), []byte(texte), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("data/canons.tsv ecrit : %d armes", len(lignes))
}

// TestFraicheur : la table embarquée est celle que le jeu installé donne.
func TestFraicheur(t *testing.T) {
	voulu := lignesDeDonnees(lireLesCanons(t))
	var embarque []string
	for l := range strings.SplitSeq(brut, "\n") {
		if l = strings.TrimRight(l, "\r"); l != "" && !strings.HasPrefix(l, "#") {
			embarque = append(embarque, l)
		}
	}
	slices.Sort(embarque)
	if !slices.Equal(voulu, embarque) {
		t.Errorf("data/canons.tsv n'est pas celui du jeu installé (%d lignes lues, %d embarquées) : le régénérer", len(voulu), len(embarque))
		for _, l := range voulu {
			if !slices.Contains(embarque, l) {
				t.Logf("du jeu, absente de la table : %s", l)
			}
		}
		for _, l := range embarque {
			if !slices.Contains(voulu, l) {
				t.Logf("de la table, absente du jeu : %s", l)
			}
		}
	}
}
