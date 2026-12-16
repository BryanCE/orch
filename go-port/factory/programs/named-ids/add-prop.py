#!/usr/bin/env python3
"""Adds the propagate pass to check/main.go."""
from paths import HERE, REPO
p = HERE + "/check/main.go"
t = open(p).read()
t = t.replace('''		redundant(dir, p, seen)
	})
}''', '''		redundant(dir, p, seen)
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
		text := fmt.Sprintf("RULE\\t%s:%d\\t%s\\torchd.AgentId", rel, pos.Line, obj.Name())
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
}''')
t = t.replace('''	"path/filepath"
	"strings"''', '''	"path/filepath"
	"regexp"
	"strings"''', 1)
open(p, "w").write(t)
