package replay

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
)

// estUnChampApproximatif dit que le champ `nom` du bilan de precision porte une part estimee.
func estUnChampApproximatif(nom string) bool {
	switch nom {
	case "shotsApprox", "hitsApprox", "ShotsApprox", "HitsApprox":
		return true
	}
	return false
}

// TestToutePartEstimeeDuBilanEstUnRepliNomme : chaque fonction du paquet qui ecrit une part approximative du bilan de precision
// (`shotsApprox`, `hitsApprox`) declenche un repli du registre (`Declenche` ou `DeclencheN`), et une entree du registre cite ce fichier par
// une ancre que la fonction contient. Ne sont pas des ecritures : la remise a zero (litteral 0) et le report d'une part deja posee (la valeur
// lit elle-meme un de ces champs).
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : retirer le declenchement d'un site (touches_regles.go, bilan_vehicules_estimes.go, ...) ; ajouter
// un site qui ecrit une part approximative sans repli ; retirer le site du registre.
func TestToutePartEstimeeDuBilanEstUnRepliNomme(t *testing.T) {
	fichiers, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	sites := 0
	for _, nom := range fichiers {
		if strings.HasSuffix(nom, "_test.go") {
			continue
		}
		src, err := os.ReadFile(nom) //nolint:gosec // fichier du paquet, nomme par le glob
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, nom, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !ecritUnePartEstimee(fn) {
				continue
			}
			sites++
			corps := string(src[fset.Position(fn.Pos()).Offset:fset.Position(fn.End()).Offset])
			if !declencheUnRepli(fn) {
				t.Errorf("%s : %s ecrit une part approximative sans declencher de repli nomme", nom, fn.Name.Name)
				continue
			}
			if !auRegistre("replay/"+nom, corps) {
				t.Errorf("%s : %s declenche un repli qu'aucune entree du registre ne situe dans cette fonction", nom, fn.Name.Name)
			}
		}
	}
	if sites == 0 {
		t.Fatal("aucune ecriture de part approximative trouvee : le balayage ne voit plus le bilan")
	}
}

// ecritUnePartEstimee dit que la fonction pose une valeur neuve dans un champ approximatif du bilan (affectation ou litteral compose).
func ecritUnePartEstimee(fn *ast.FuncDecl) bool {
	trouve := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, g := range x.Lhs {
				if s, ok := g.(*ast.SelectorExpr); ok && estUnChampApproximatif(s.Sel.Name) && i < len(x.Rhs) && estUneValeurNeuve(x.Rhs[i]) {
					trouve = true
				}
			}
		case *ast.KeyValueExpr:
			if k, ok := x.Key.(*ast.Ident); ok && estUnChampApproximatif(k.Name) && estUneValeurNeuve(x.Value) {
				trouve = true
			}
		}
		return !trouve
	})
	return trouve
}

// estUneValeurNeuve : ni le litteral 0, ni une expression qui lit deja un champ approximatif.
func estUneValeurNeuve(e ast.Expr) bool {
	if l, ok := e.(*ast.BasicLit); ok && l.Value == "0" {
		return false
	}
	reporte := false
	ast.Inspect(e, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok && estUnChampApproximatif(s.Sel.Name) {
			reporte = true
		}
		return !reporte
	})
	return !reporte
}

// declencheUnRepli dit que la fonction appelle `Declenche` ou `DeclencheN` avec un nom du paquet fallback.
func declencheUnRepli(fn *ast.FuncDecl) bool {
	trouve := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || len(c.Args) == 0 {
			return !trouve
		}
		s, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || (s.Sel.Name != "Declenche" && s.Sel.Name != "DeclencheN") {
			return !trouve
		}
		if a, ok := c.Args[0].(*ast.SelectorExpr); ok {
			if p, ok := a.X.(*ast.Ident); ok && p.Name == "fallback" {
				trouve = true
			}
		}
		return !trouve
	})
	return trouve
}

// auRegistre dit qu'une entree du registre a un site dans le fichier `fichier` dont l'ancre est dans `corps`.
func auRegistre(fichier, corps string) bool {
	for _, r := range fallback.Table() {
		for _, s := range r.Sites {
			if s.Fichier == fichier && strings.Contains(corps, s.Ancre) {
				return true
			}
		}
	}
	return false
}
