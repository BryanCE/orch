// Command check-result rewrites the orch-go module so types.CheckResult holds the generated
// orchd.CheckFinding beside its repair:
//
//	types.CheckResult{ID: i, Label: l, Fix: &types.FixDescriptor{Description: d, Apply: a}}
//	-> types.CheckResult{CheckFinding: orchd.CheckFinding{Id: i, Label: l, Fix: &orchd.CheckFix{Description: d}}, Apply: a}
//
// It also renames result.ID to result.Id, result.Fix.Apply to result.Apply, and
// types.IgnoredPresenceRecord to orchd.IgnoredRecord. Run it with the module directory as its argument,
// while the module still has the old shape. Sites it cannot rewrite are printed for a hand edit.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"os"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/packages"
)

const (
	typesPath = "github.com/BryanCE/orch/packages/orch-go/internal/types"
	orchdPath = "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// findingKeys are the CheckResult fields that move into the generated finding, with their new names.
var findingKeys = map[string]string{"ID": "Id", "Label": "Label", "Status": "Status", "Detail": "Detail", "Fix": "Fix", "Backends": "Backends", "IgnoredRecords": "IgnoredRecords"}

func main() {
	config := &packages.Config{Mode: packages.LoadAllSyntax, Dir: os.Args[1], Tests: true}
	loaded, err := packages.Load(config, "./...")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	done := map[string]bool{}
	for _, pkg := range loaded {
		for index, file := range pkg.Syntax {
			path := pkg.CompiledGoFiles[index]
			if done[path] || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".gen.go") {
				continue
			}
			if rewrite(pkg, file) {
				done[path] = true
				write(pkg.Fset, file, path)
			}
		}
	}
}

func named(t types.Type, name string) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == typesPath && n.Obj().Name() == name
}

// qualifier is how file names package orchd: "orchd", or "" inside package orchd.
func rewrite(pkg *packages.Package, file *ast.File) bool {
	changed := false
	info := pkg.TypesInfo
	inTypes := pkg.PkgPath == typesPath || strings.HasPrefix(pkg.PkgPath, typesPath+" ")
	orchdName := func(name string) ast.Expr {
		return &ast.SelectorExpr{X: ast.NewIdent("orchd"), Sel: ast.NewIdent(name)}
	}
	astutil.Apply(file, func(cursor *astutil.Cursor) bool {
		switch node := cursor.Node().(type) {
		case *ast.CompositeLit:
			if tv, ok := info.Types[node]; ok && named(tv.Type, "CheckResult") {
				if rewriteResult(pkg, node, orchdName) {
					changed = true
				}
			}
		case *ast.SelectorExpr:
			if node.Sel.Name == "Apply" {
				if inner, ok := node.X.(*ast.SelectorExpr); ok && inner.Sel.Name == "Fix" {
					if tv, ok := info.Types[inner.X]; ok && named(tv.Type, "CheckResult") {
						cursor.Replace(&ast.SelectorExpr{X: inner.X, Sel: ast.NewIdent("Apply")})
						changed = true
						return false
					}
				}
			}
			if node.Sel.Name == "ID" {
				if tv, ok := info.Types[node.X]; ok && named(tv.Type, "CheckResult") {
					node.Sel = ast.NewIdent("Id")
					changed = true
				}
			}
			if ident, ok := node.X.(*ast.Ident); ok && ident.Name == "types" && node.Sel.Name == "IgnoredPresenceRecord" {
				cursor.Replace(orchdName("IgnoredRecord"))
				changed = true
			}
		}
		return true
	}, nil)
	if changed && !inTypes {
		astutil.AddImport(pkg.Fset, file, orchdPath)
	}
	return changed
}

// rewriteResult moves the finding keys of one CheckResult literal into an orchd.CheckFinding literal,
// and a literal fix's Apply beside it.
func rewriteResult(pkg *packages.Package, lit *ast.CompositeLit, orchdName func(string) ast.Expr) bool {
	if len(lit.Elts) == 0 {
		return false
	}
	finding := &ast.CompositeLit{Type: orchdName("CheckFinding")}
	outer := []ast.Expr{}
	for _, element := range lit.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			fmt.Fprintf(os.Stderr, "unkeyed CheckResult at %s\n", pkg.Fset.Position(lit.Pos()))
			return false
		}
		key := pair.Key.(*ast.Ident).Name
		if key == "CheckFinding" {
			return false
		}
		renamed, moves := findingKeys[key]
		if !moves {
			outer = append(outer, pair)
			continue
		}
		if key == "Fix" {
			fix, apply := splitFix(pkg, pair.Value, orchdName)
			pair.Value = fix
			if apply != nil {
				outer = append(outer, &ast.KeyValueExpr{Key: ast.NewIdent("Apply"), Value: apply})
			}
		}
		finding.Elts = append(finding.Elts, &ast.KeyValueExpr{Key: ast.NewIdent(renamed), Value: pair.Value})
	}
	lit.Elts = append([]ast.Expr{&ast.KeyValueExpr{Key: ast.NewIdent("CheckFinding"), Value: finding}}, outer...)
	return true
}

// splitFix turns &types.FixDescriptor{...} into &orchd.CheckFix{...} and its Apply. Any other fix
// expression is printed for a hand edit.
func splitFix(pkg *packages.Package, value ast.Expr, orchdName func(string) ast.Expr) (ast.Expr, ast.Expr) {
	unary, ok := value.(*ast.UnaryExpr)
	if !ok || unary.Op != token.AND {
		fmt.Fprintf(os.Stderr, "hand edit: Fix value at %s\n", pkg.Fset.Position(value.Pos()))
		return value, nil
	}
	lit, ok := unary.X.(*ast.CompositeLit)
	if !ok {
		fmt.Fprintf(os.Stderr, "hand edit: Fix value at %s\n", pkg.Fset.Position(value.Pos()))
		return value, nil
	}
	var apply ast.Expr
	kept := []ast.Expr{}
	for _, element := range lit.Elts {
		pair := element.(*ast.KeyValueExpr)
		if pair.Key.(*ast.Ident).Name == "Apply" {
			apply = pair.Value
			continue
		}
		kept = append(kept, pair)
	}
	lit.Elts = kept
	lit.Type = orchdName("CheckFix")
	return unary, apply
}

func write(fset *token.FileSet, file *ast.File, path string) {
	var out bytes.Buffer
	if err := format.Node(&out, fset, file); err != nil {
		fmt.Fprintf(os.Stderr, "format %s: %v\n", path, err)
		return
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
