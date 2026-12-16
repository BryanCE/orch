// retype gives fields, parameters and results of a plain string type a named id type, by rules.
// A rule line is: scope<TAB>name<TAB>type. scope is "*", a file (relative to the module), file:line,
// T:<struct type name> or F:<func or method name>. type is pkg.Name; pkg must be in importPaths.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

const modulePath = "github.com/BryanCE/orch/packages/orch-go/"

var importPaths = map[string]string{
	"orchd": modulePath + "internal/orchd",
	"types": modulePath + "internal/types",
}

type rule struct{ scope, name, pkg, typ string }

func readRules(path string) []rule {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var rules []rule
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		pkg, typ, _ := strings.Cut(parts[2], ".")
		rules = append(rules, rule{parts[0], parts[1], pkg, typ})
	}
	return rules
}

type site struct {
	file, structName, funcName string
	line                       int
}

func (r rule) matches(s site, name string) bool {
	if r.name != name {
		return false
	}
	switch {
	case r.scope == "*":
		return true
	case strings.HasPrefix(r.scope, "T:"):
		return s.structName == r.scope[2:]
	case strings.HasPrefix(r.scope, "F:"):
		return s.funcName == r.scope[2:]
	case strings.Contains(r.scope, ":"):
		return r.scope == s.file+":"+strconv.Itoa(s.line)
	default:
		return r.scope == s.file || strings.HasPrefix(s.file, strings.TrimSuffix(r.scope, "/")+"/")
	}
}

func isPlain(t ast.Expr) (*ast.Ident, bool) {
	if p, ok := t.(*ast.StarExpr); ok {
		t = p.X
	}
	id, ok := t.(*ast.Ident)
	return id, ok && id.Name == "string"
}

func main() {
	root, rules := os.Args[1], readRules(os.Args[2])
	changed := 0
	filepath.WalkDir(filepath.Join(root, "internal"), func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".gen.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if n := retypeFile(path, rel, rules); n > 0 {
			changed += n
			fmt.Printf("%s\t%d\n", rel, n)
		}
		return nil
	})
	fmt.Println("total", changed)
}

func retypeFile(path, rel string, rules []rule) int {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return 0
	}
	count := 0
	needs := map[string]bool{}
	var structName, funcName string
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		switch d := n.(type) {
		case *ast.FuncDecl:
			funcName = d.Name.Name
		case *ast.TypeSpec:
			structName = d.Name.Name
		}
		list, ok := n.(*ast.FieldList)
		if !ok {
			return true
		}
		list.List = splitShared(list.List, rel, structName, funcName, fset, rules)
		for _, field := range list.List {
			ident, plain := isPlain(field.Type)
			if !plain {
				continue
			}
			for _, name := range field.Names {
				s := site{file: rel, structName: structName, funcName: funcName, line: fset.Position(name.Pos()).Line}
				for _, r := range rules {
					if !r.matches(s, name.Name) {
						continue
					}
					if f.Name.Name == r.pkg {
						ident.Name = r.typ
					} else {
						ident.Name = r.pkg + "." + r.typ
						needs[r.pkg] = true
					}
					count++
					break
				}
			}
		}
		return true
	})
	if count == 0 {
		return 0
	}
	for pkg := range needs {
		astutil.AddImport(fset, f, importPaths[pkg])
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		fmt.Fprintln(os.Stderr, "format", rel, err)
		return 0
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		panic(err)
	}
	return count
}

// splitShared gives each name of a shared plain string field its own field when a rule matches one.
func splitShared(fields []*ast.Field, rel, structName, funcName string, fset *token.FileSet, rules []rule) []*ast.Field {
	var out []*ast.Field
	for _, field := range fields {
		if _, plain := isPlain(field.Type); !plain || len(field.Names) < 2 || !anyMatch(field, rel, structName, funcName, fset, rules) {
			out = append(out, field)
			continue
		}
		for _, name := range field.Names {
			out = append(out, &ast.Field{Names: []*ast.Ident{name}, Type: copyType(field.Type)})
		}
	}
	return out
}

func anyMatch(field *ast.Field, rel, structName, funcName string, fset *token.FileSet, rules []rule) bool {
	for _, name := range field.Names {
		s := site{file: rel, structName: structName, funcName: funcName, line: fset.Position(name.Pos()).Line}
		for _, r := range rules {
			if r.matches(s, name.Name) {
				return true
			}
		}
	}
	return false
}

func copyType(t ast.Expr) ast.Expr {
	if p, ok := t.(*ast.StarExpr); ok {
		return &ast.StarExpr{X: ast.NewIdent(p.X.(*ast.Ident).Name)}
	}
	return ast.NewIdent(t.(*ast.Ident).Name)
}
