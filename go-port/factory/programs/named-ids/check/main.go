// check type-checks every package of the module at dir, tests included, and prints each error,
// even where a dependency fails, so one pass shows every site.
package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/tools/go/packages"
)

func main() {
	dir := os.Args[1]
	cfg := &packages.Config{Dir: dir, Tests: true, Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedDeps | packages.NeedImports}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	seen := map[string]bool{}
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			line := e.Pos
			if rel, err := filepath.Rel(dir, line); err == nil {
				line = rel
			}
			text := line + "\t" + e.Msg
			if !seen[text] {
				seen[text] = true
				fmt.Println(text)
			}
		}
		redundant(dir, p, seen)
		if os.Getenv("PROPAGATE") != "" {
			propagate(dir, p, seen)
		}
	})
}

var agentName = regexp.MustCompile(`(?i)(id|ids|key|keys|holder|actor|agent|owner|spawner|caller|by|from|address|self|root|parent|orch|member|taker)$`)

// propagate prints a retype rule for each module parameter or field of plain string that receives an AgentId.
func propagate(dir string, p *packages.Package, seen map[string]bool) {
	if p.TypesInfo == nil {
		return
	}
	emit := func(obj types.Object) {
		if obj == nil || obj.Pkg() == nil || !strings.Contains(obj.Pkg().Path(), "orch-go/internal") || !agentName.MatchString(obj.Name()) {
			return
		}
		pos := p.Fset.Position(obj.Pos())
		if strings.HasSuffix(pos.Filename, ".gen.go") || pos.Filename == "" {
			return
		}
		rel, _ := filepath.Rel(dir, pos.Filename)
		text := fmt.Sprintf("RULE\t%s:%d\t%s\torchd.AgentId", rel, pos.Line, obj.Name())
		if !seen[text] {
			seen[text] = true
			fmt.Println(text)
		}
	}
	isAgent := func(t types.Type) bool {
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		return strings.HasSuffix(t.String(), "orchd.AgentId")
	}
	isText := func(t types.Type) bool {
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		b, ok := t.(*types.Basic)
		return ok && b.Kind() == types.String
	}
	for _, file := range p.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CallExpr:
				sig, ok := p.TypesInfo.TypeOf(node.Fun).(*types.Signature)
				if !ok {
					return true
				}
				var fn *types.Func
				switch f := node.Fun.(type) {
				case *ast.Ident:
					fn, _ = p.TypesInfo.Uses[f].(*types.Func)
				case *ast.SelectorExpr:
					fn, _ = p.TypesInfo.Uses[f.Sel].(*types.Func)
				}
				if fn == nil {
					return true
				}
				declared := fn.Origin().Type().(*types.Signature).Params()
				for i, arg := range node.Args {
					if i >= sig.Params().Len() || (sig.Variadic() && i >= sig.Params().Len()-1) {
						break
					}
					at := p.TypesInfo.TypeOf(arg)
					if at != nil && isAgent(at) && isText(sig.Params().At(i).Type()) {
						emit(declared.At(i))
					}
				}
			case *ast.KeyValueExpr:
				key, ok := node.Key.(*ast.Ident)
				if !ok {
					return true
				}
				field, ok := p.TypesInfo.Uses[key].(*types.Var)
				vt := p.TypesInfo.TypeOf(node.Value)
				if ok && field.IsField() && vt != nil && isAgent(vt) && isText(field.Type()) {
					emit(field)
				}
			}
			return true
		})
	}
}

// redundant reports each conversion T(x) of a value whose type already is T.
func redundant(dir string, p *packages.Package, seen map[string]bool) {
	if p.TypesInfo == nil {
		return
	}
	for _, file := range p.Syntax {
		name := p.Fset.Position(file.Pos()).Filename
		if strings.HasSuffix(name, ".gen.go") || !strings.HasPrefix(name, dir) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			fun, ok := p.TypesInfo.Types[call.Fun]
			arg, ok2 := p.TypesInfo.Types[call.Args[0]]
			if !ok || !ok2 || !fun.IsType() || arg.Type == nil || arg.Value != nil {
				return true
			}
			if types.Identical(fun.Type, arg.Type) && strings.Contains(fun.Type.String(), "AgentId") {
				pos := p.Fset.Position(call.Pos())
				rel, _ := filepath.Rel(dir, pos.Filename)
				text := fmt.Sprintf("%s:%d:%d\tredundant conversion: %s is already %s; drop the conversion", rel, pos.Line, pos.Column, types.ExprString(call.Args[0]), fun.Type)
				if !seen[text] {
					seen[text] = true
					fmt.Println(text)
				}
			}
			return true
		})
	}
}
