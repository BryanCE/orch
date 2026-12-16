// sites lists each field, parameter and result of a plain string type whose name ends in Id or ID: file:line, the name, the struct or func around it.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func isPlain(t ast.Expr) bool {
	if p, ok := t.(*ast.StarExpr); ok {
		t = p.X
	}
	id, ok := t.(*ast.Ident)
	return ok && id.Name == "string"
}

func main() {
	root := os.Args[1]
	filepath.WalkDir(filepath.Join(root, "internal"), func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".gen.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil
		}
		var owner string
		ast.Inspect(f, func(n ast.Node) bool {
			switch d := n.(type) {
			case *ast.FuncDecl:
				owner = "F:" + d.Name.Name
			case *ast.TypeSpec:
				owner = "T:" + d.Name.Name
			case *ast.FieldList:
				for _, field := range d.List {
					if !isPlain(field.Type) {
						continue
					}
					for _, name := range field.Names {
						if strings.HasSuffix(name.Name, "Id") || strings.HasSuffix(name.Name, "ID") {
							fmt.Printf("%s:%d\t%s\t%s\n", rel, fset.Position(name.Pos()).Line, name.Name, owner)
						}
					}
				}
			}
			return true
		})
		return nil
	})
}
