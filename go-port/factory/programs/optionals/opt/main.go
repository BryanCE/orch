// opt rewrites each struct field of type *bool|*float64|*int|*int64|*string under internal/ and cmd/
// to orchd.Optional[T], and each use of it the type checker finds, in one pass over a module dir.
// Usage: opt <module dir> <residual file> [-n]
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/packages"
)

// handOnly skips the fields declared in *.gen.go files.
var handOnly bool

var basics = map[string]bool{"bool": true, "float64": true, "int": true, "int64": true, "string": true}

type field struct {
	name  string
	elem  types.Type
	gen   bool
	named bool
}

type edit struct {
	start, end int
	text       string
	seq        int
}

type tool struct {
	root, orchdPath string
	orchd           *types.Package
	fields          map[string]field // key: file:offset of the field name
	helpers         map[string]string
	edits           map[string]map[string]edit
	needs           map[string]map[string]bool // file -> import paths it needs
	events          map[string]bool
	counts          map[string]int
	residual        map[string]string
	seq             int
	vars            *varSet
}

func main() {
	root, _ := filepath.Abs(os.Args[1])
	if len(os.Args) > 2 && os.Args[2] == "-check" {
		typeCheck(root)
		return
	}
	dry := false
	for _, a := range os.Args[3:] {
		dry = dry || a == "-n"
		handOnly = handOnly || a == "-hand"
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		panic(err)
	}
	modPath := strings.TrimSpace(strings.TrimPrefix(strings.SplitN(string(mod), "\n", 2)[0], "module"))
	t := &tool{root: root, orchdPath: modPath + "/internal/orchd", fields: map[string]field{}, helpers: map[string]string{},
		edits: map[string]map[string]edit{}, needs: map[string]map[string]bool{}, events: map[string]bool{}, counts: map[string]int{}, residual: map[string]string{}, vars: newVarSet()}
	pkgs := load(root)
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if p.PkgPath == t.orchdPath && p.Types != nil {
			t.orchd = p.Types
		}
	})
	for _, p := range pkgs {
		t.declare(p)
	}
	t.scan(pkgs)
	t.grow(pkgs)
	for _, p := range pkgs {
		t.use(p)
	}
	t.report(os.Args[2])
	if dry {
		return
	}
	t.write()
	typeCheck(root)
}

func load(root string) []*packages.Package {
	cfg := &packages.Config{Dir: root, Tests: true, Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		panic(err)
	}
	return pkgs
}

func (t *tool) key(fset *token.FileSet, pos token.Pos) string {
	p := fset.Position(pos)
	return fmt.Sprintf("%s:%d", p.Filename, p.Offset)
}

func (t *tool) inModule(name string) bool { return strings.HasPrefix(name, t.root+string(filepath.Separator)) }

func (t *tool) rel(name string) string {
	r, _ := filepath.Rel(t.root, name)
	return r
}

func (t *tool) count(event, rule string) {
	if !t.events[event+rule] {
		t.events[event+rule] = true
		t.counts[rule]++
	}
}

func (t *tool) add(file string, start, end int, text string) {
	if t.edits[file] == nil {
		t.edits[file] = map[string]edit{}
	}
	k := fmt.Sprintf("%d:%d:%s", start, end, text)
	if _, ok := t.edits[file][k]; !ok {
		t.seq++
		t.edits[file][k] = edit{start, end, text, t.seq}
	}
}

// qualifier names a package in file, and marks its import as needed.
func (t *tool) qualifier(p *packages.Package, file *ast.File, name string) types.Qualifier {
	return func(pkg *types.Package) string {
		if pkg.Path() == p.PkgPath && file.Name.Name == p.Name {
			return ""
		}
		for _, imp := range file.Imports {
			if strings.Trim(imp.Path.Value, `"`) == pkg.Path() && imp.Name != nil {
				return imp.Name.Name
			}
		}
		if t.needs[name] == nil {
			t.needs[name] = map[string]bool{}
		}
		t.needs[name][pkg.Path()] = true
		return pkg.Name()
	}
}

// optional is the text of Optional[elem] in file; orchd is found among the loaded packages.
func (t *tool) optional(p *packages.Package, file *ast.File, name string, elem types.Type) string {
	q := t.qualifier(p, file, name)
	return prefix(q(t.orchd)) + "Optional[" + types.TypeString(elem, q) + "]"
}

func (t *tool) some(p *packages.Package, file *ast.File, name string) string {
	return prefix(t.qualifier(p, file, name)(t.orchd)) + "Some"
}

func prefix(q string) string {
	if q == "" {
		return ""
	}
	return q + "."
}

// optionalElem is the element of a pointer to a basic or to a named type over a basic, and whether it is named.
func optionalElem(t types.Type) (types.Type, bool, bool) {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil, false, false
	}
	elem := types.Unalias(ptr.Elem())
	basic, ok := elem.Underlying().(*types.Basic)
	if !ok || basic.Kind() == types.UnsafePointer || basic.Info()&types.IsUntyped != 0 {
		return nil, false, false
	}
	_, named := elem.(*types.Named)
	if !named && !basics[basic.Name()] {
		return nil, false, false
	}
	return elem, named, true
}

var jsonTag = regexp.MustCompile(`json:"[^"]*"`)

// declare records each target field and edits its type and tag; it also records each pointer helper.
func (t *tool) declare(p *packages.Package) {
	for _, file := range p.Syntax {
		name := p.Fset.Position(file.Pos()).Filename
		if !t.inModule(name) {
			continue
		}
		rel := t.rel(name)
		t.helper(p, file)
		hand := strings.HasPrefix(rel, "internal/") || strings.HasPrefix(rel, "cmd/")
		if !hand || strings.HasSuffix(name, "_test.go") || handOnly && strings.HasSuffix(name, ".gen.go") {
			continue
		}
		typeName := "struct"
		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				typeName = spec.Name.Name
			}
			st, ok := n.(*ast.StructType)
			if !ok {
				return true
			}
			for _, f := range st.Fields.List {
				star, ok := f.Type.(*ast.StarExpr)
				if !ok {
					continue
				}
				elem, named, ok := optionalElem(p.TypesInfo.TypeOf(star))
				if !ok {
					continue
				}
				t.add(name, p.Fset.Position(star.Pos()).Offset, p.Fset.Position(star.End()).Offset, t.optional(p, file, name, elem))
				if f.Tag != nil {
					tag := jsonTag.ReplaceAllStringFunc(f.Tag.Value, func(s string) string { return strings.Replace(s, "omitempty", "omitzero", 1) })
					if tag != f.Tag.Value {
						t.add(name, p.Fset.Position(f.Tag.Pos()).Offset, p.Fset.Position(f.Tag.End()).Offset, tag)
					}
				}
				for _, n := range f.Names {
					t.fields[t.key(p.Fset, n.Pos())] = field{typeName + "." + n.Name, elem, strings.HasSuffix(name, ".gen.go"), named}
				}
			}
			return true
		})
	}
}

// helper records a func of one parameter v whose body is `return &v`.
func (t *tool) helper(p *packages.Package, file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || len(fn.Body.List) != 1 || len(fn.Type.Params.List) != 1 || len(fn.Type.Params.List[0].Names) != 1 {
			continue
		}
		ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		u, ok := ret.Results[0].(*ast.UnaryExpr)
		if !ok || u.Op != token.AND {
			continue
		}
		id, ok := u.X.(*ast.Ident)
		if ok && id.Name == fn.Type.Params.List[0].Names[0].Name {
			pos := p.Fset.Position(fn.Pos())
			t.helpers[t.key(p.Fset, fn.Name.Pos())] = fmt.Sprintf("%s:%d: %s", t.rel(pos.Filename), pos.Line, fn.Name.Name)
		}
	}
}

func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

type site struct {
	p    *packages.Package
	file *ast.File
	name string
}

func (s site) off(pos token.Pos) int { return s.p.Fset.Position(pos).Offset }

// target is the field key of e when e is a use of a target field.
func (t *tool) target(s site, e ast.Expr) (string, bool) {
	var id *ast.Ident
	switch x := unparen(e).(type) {
	case *ast.SelectorExpr:
		id = x.Sel
	case *ast.Ident:
		id = x
	case *ast.CallExpr:
		fn := t.callee(s, x)
		if fn == nil || fn.Type().(*types.Signature).Results().Len() != 1 {
			return "", false
		}
		k := t.resultKey(s, x, 0)
		_, ok := t.fields[k]
		return k, ok
	default:
		return "", false
	}
	v, ok := s.p.TypesInfo.ObjectOf(id).(*types.Var)
	if !ok {
		return "", false
	}
	k := t.key(s.p.Fset, v.Origin().Pos())
	_, ok = t.fields[k]
	return k, ok
}

func (t *tool) use(p *packages.Package) {
	for _, file := range p.Syntax {
		name := p.Fset.Position(file.Pos()).Filename
		if !t.inModule(name) {
			continue
		}
		s := site{p, file, name}
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, n)
			t.feed(s, n, stack)
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if k, ok := t.target(s, x); ok {
					t.selector(s, k, x, parentOf(stack))
				}
			case *ast.Ident:
				if len(stack) > 1 {
					if sel, ok := stack[len(stack)-2].(*ast.SelectorExpr); ok && sel.Sel == x {
						return true
					}
				}
				if s.p.TypesInfo.Defs[x] != nil {
					return true
				}
				if k, ok := t.target(s, x); ok {
					t.selector(s, k, x, parentOf(stack))
				}
			case *ast.CallExpr:
				if k, ok := t.target(s, x); ok {
					t.selector(s, k, x, parentOf(stack))
				}
			case *ast.KeyValueExpr:
				if len(stack) < 2 {
					return true
				}
				lit, isLit := stack[len(stack)-2].(*ast.CompositeLit)
				if k, ok := t.target(s, x.Key); ok && isLit {
					t.value(s, k, x.Value, x, lit)
				}
			}
			return true
		})
	}
}

func parentOf(stack []ast.Node) ast.Node {
	for i := len(stack) - 2; i >= 0; i-- {
		if _, ok := stack[i].(*ast.ParenExpr); !ok {
			return stack[i]
		}
	}
	return nil
}

func (t *tool) isNil(s site, e ast.Expr) bool {
	tv, ok := s.p.TypesInfo.Types[unparen(e)]
	return ok && tv.IsNil()
}

func (t *tool) selector(s site, k string, sel ast.Expr, parent ast.Node) {
	if t.vars.fed[sel] {
		return
	}
	ev := t.key(s.p.Fset, sel.Pos())
	switch par := parent.(type) {
	case *ast.BinaryExpr:
		if par.Op != token.EQL && par.Op != token.NEQ {
			break
		}
		left := unparen(par.X) == sel
		other := par.Y
		if !left {
			other = par.X
		}
		if _, ok := t.target(s, other); ok {
			t.count(ev, "field-field")
			return
		}
		if !t.isNil(s, other) {
			break
		}
		bang := ""
		if par.Op == token.EQL {
			bang = "!"
		}
		if left {
			t.add(s.name, s.off(par.Pos()), s.off(par.Pos()), bang)
			t.add(s.name, s.off(par.X.End()), s.off(par.End()), ".Set")
		} else {
			t.add(s.name, s.off(par.Pos()), s.off(par.Y.Pos()), bang)
			t.add(s.name, s.off(par.End()), s.off(par.End()), ".Set")
		}
		t.count(ev, "== nil")
		return
	case *ast.StarExpr:
		t.add(s.name, s.off(par.Star), s.off(par.Star)+1, "")
		t.add(s.name, s.off(par.X.End()), s.off(par.X.End()), ".Value")
		t.count(ev, "*x.F")
		return
	case *ast.AssignStmt:
		if par.Tok != token.ASSIGN || len(par.Lhs) != len(par.Rhs) {
			break
		}
		for i, l := range par.Lhs {
			if unparen(l) == sel {
				t.value(s, k, par.Rhs[i], nil, nil)
				return
			}
		}
		for i, r := range par.Rhs {
			if _, ok := t.target(s, par.Lhs[i]); ok && unparen(r) == sel {
				return
			}
		}
	case *ast.KeyValueExpr:
		if _, ok := t.target(s, par.Key); ok && unparen(par.Value) == sel {
			return
		}
	case *ast.CallExpr:
		if len(par.Args) == 1 && unparen(par.Args[0]) == sel && t.unwrap(s, ev, par) {
			return
		}
	}
	if unary, ok := parent.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		t.count(ev, "address kept")
		t.resid(s, k, sel, parent)
		return
	}
	if t.written(sel, parent) {
		t.resid(s, k, sel, parent)
		return
	}
	t.add(s.name, s.off(sel.End()), s.off(sel.End()), ".Pointer()")
	t.count(ev, "read as pointer")
}

// orchdFunc is the name of the orchd function or method that call calls, or "".
func (t *tool) orchdFunc(s site, call *ast.CallExpr) string {
	fun := unparen(call.Fun)
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	var id *ast.Ident
	switch x := fun.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	default:
		return ""
	}
	fn, ok := s.p.TypesInfo.Uses[id].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != t.orchdPath {
		return ""
	}
	return fn.Name()
}

// unwrap rewrites an orchd conversion whose one argument is a target field: the field is the optional now.
func (t *tool) unwrap(s site, ev string, call *ast.CallExpr) bool {
	method := map[string]string{"OfPointer": "", "PatchSetOrReset": ".PatchOrReset()", "PatchSetOrKeep": ".PatchOrKeep()"}
	name := t.orchdFunc(s, call)
	suffix, ok := method[name]
	if !ok {
		return false
	}
	t.add(s.name, s.off(call.Pos()), s.off(call.Args[0].Pos()), "")
	t.add(s.name, s.off(call.Args[0].End()), s.off(call.End()), suffix)
	t.count(ev, name+"(x.F)")
	return true
}

// written reports whether sel is stored to or its address is taken, where a read as a pointer cannot stand.
func (t *tool) written(sel ast.Expr, parent ast.Node) bool {
	switch par := parent.(type) {
	case *ast.AssignStmt:
		for _, l := range par.Lhs {
			if unparen(l) == sel {
				return true
			}
		}
	case *ast.UnaryExpr:
		return par.Op == token.AND
	case *ast.IncDecStmt, *ast.RangeStmt:
		return true
	}
	return false
}

// value rewrites v, the value given to target field k; kv and lit are set in a composite literal.
func (t *tool) value(s site, k string, v ast.Expr, kv *ast.KeyValueExpr, lit *ast.CompositeLit) {
	f := t.fields[k]
	ev := t.key(s.p.Fset, v.Pos())
	if _, ok := t.target(s, v); ok {
		t.count(ev, "field-field")
		return
	}
	if t.isNil(s, v) {
		t.count(ev, "= nil")
		if kv == nil {
			t.add(s.name, s.off(v.Pos()), s.off(v.End()), t.optional(s.p, s.file, s.name, f.elem)+"{}")
			return
		}
		t.dropElement(s, kv, lit)
		return
	}
	switch x := unparen(v).(type) {
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			t.add(s.name, s.off(x.OpPos), s.off(x.OpPos)+1, t.some(s.p, s.file, s.name)+"(")
			t.add(s.name, s.off(x.End()), s.off(x.End()), ")")
			t.count(ev, "= &e")
			return
		}
	case *ast.CallExpr:
		if t.isHelper(s, x) {
			t.add(s.name, s.off(x.Fun.Pos()), s.off(x.Fun.End()), t.some(s.p, s.file, s.name))
			t.count(ev, "= helper(e)")
			return
		}
	}
	if call, ok := unparen(v).(*ast.CallExpr); ok && len(call.Args) == 0 && t.orchdFunc(s, call) == "Pointer" {
		fun := unparen(call.Fun).(*ast.SelectorExpr)
		t.add(s.name, s.off(fun.X.End()), s.off(call.End()), "")
		t.count(ev, "x.Pointer()")
		return
	}
	t.add(s.name, s.off(v.Pos()), s.off(v.Pos()), prefix(t.qualifier(s.p, s.file, s.name)(t.orchd))+"OfPointer(")
	t.add(s.name, s.off(v.End()), s.off(v.End()), ")")
	t.count(ev, "pointer in")
}

func (t *tool) isHelper(s site, call *ast.CallExpr) bool {
	fun := unparen(call.Fun)
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	id, ok := fun.(*ast.Ident)
	if sel, isSel := fun.(*ast.SelectorExpr); isSel {
		id, ok = sel.Sel, true
	}
	if !ok || len(call.Args) != 1 {
		return false
	}
	switch obj := s.p.TypesInfo.Uses[id].(type) {
	case *types.Builtin:
		return obj.Name() == "new" && !s.p.TypesInfo.Types[call.Args[0]].IsType()
	case *types.Func:
		_, ok := t.helpers[t.key(s.p.Fset, obj.Origin().Pos())]
		return ok
	}
	return false
}

func (t *tool) dropElement(s site, kv *ast.KeyValueExpr, lit *ast.CompositeLit) {
	for i, e := range lit.Elts {
		if e != kv {
			continue
		}
		switch {
		case i+1 < len(lit.Elts):
			t.add(s.name, s.off(kv.Pos()), s.off(lit.Elts[i+1].Pos()), "")
		case i > 0:
			t.add(s.name, s.off(lit.Elts[i-1].End()), s.off(kv.End()), "")
		default:
			t.add(s.name, s.off(lit.Lbrace)+1, s.off(lit.Rbrace), "")
		}
	}
}

var space = regexp.MustCompile(`\s+`)

// touchesGenerated reports whether node uses a pointer field declared in a *.gen.go file.
func (t *tool) touchesGenerated(s site, node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || found {
			return !found
		}
		v, ok := s.p.TypesInfo.Uses[id].(*types.Var)
		if !ok || !v.IsField() {
			return true
		}
		_, _, ptr := optionalElem(v.Type())
		found = ptr && strings.HasSuffix(s.p.Fset.Position(v.Origin().Pos()).Filename, ".gen.go")
		return !found
	})
	return found
}

func (t *tool) resid(s site, k string, at ast.Node, context ast.Node) {
	if context == nil {
		context = at
	}
	src, err := os.ReadFile(s.name)
	if err != nil {
		panic(err)
	}
	text := space.ReplaceAllString(string(src[s.off(context.Pos()):s.off(context.End())]), " ")
	if len(text) > 160 {
		text = text[:160] + "..."
	}
	pos := s.p.Fset.Position(at.Pos())
	line := fmt.Sprintf("%s:%d: %s: %s", t.rel(pos.Filename), pos.Line, t.fields[k].name, text)
	if handOnly && t.touchesGenerated(s, context) {
		line += "\t# generated boundary"
	}
	if _, ok := t.residual[line]; !ok {
		t.residual[line] = filepath.Dir(t.rel(pos.Filename))
		if strings.HasSuffix(line, "# generated boundary") {
			t.counts["generated boundary"]++
		}
	}
}

func (t *tool) report(residualPath string) {
	hand, gen, named, namedGen := 0, 0, 0, 0
	pkgs := map[string]bool{}
	for k, f := range t.fields {
		switch {
		case f.named && f.gen:
			namedGen++
		case f.named:
			named++
		case f.gen:
			gen++
		default:
			hand++
		}
		pkgs[filepath.Dir(t.rel(strings.SplitN(k, ":", 2)[0]))] = true
	}
	fmt.Printf("fields rewritten: %d in %d dirs: basic hand %d, basic generated %d; named basic hand %d, named basic generated %d\n", hand+gen+named+namedGen, len(pkgs), hand, gen, named, namedGen)
	fmt.Println("uses rewritten per rule:")
	for _, r := range []string{"== nil", "*x.F", "= nil", "= &e", "= helper(e)", "field-field", "OfPointer(x.F)", "PatchSetOrReset(x.F)", "PatchSetOrKeep(x.F)", "x.Pointer()", "read as pointer", "pointer in", "address kept", "declarations", "OfPointer(helper(e))"} {
		fmt.Printf("  %-22s %d\n", r, t.counts[r])
	}
	var helpers []string
	for _, h := range t.helpers {
		helpers = append(helpers, h)
	}
	sort.Strings(helpers)
	fmt.Printf("pointer helpers (%d), plus new(e):\n  %s\n", len(helpers), strings.Join(helpers, "\n  "))
	byPkg := map[string]int{}
	var lines []string
	for l, pkg := range t.residual {
		byPkg[pkg]++
		lines = append(lines, l)
	}
	sort.Strings(lines)
	os.WriteFile(residualPath, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	fmt.Printf("residual: %d, generated boundary %d (list: %s)\n", len(lines), t.counts["generated boundary"], residualPath)
	printCounts(byPkg)
}

func printCounts(byPkg map[string]int) {
	var names []string
	for n := range byPkg {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return byPkg[names[i]] > byPkg[names[j]] || byPkg[names[i]] == byPkg[names[j]] && names[i] < names[j] })
	for _, n := range names {
		fmt.Printf("  %5d %s\n", byPkg[n], n)
	}
}

func (t *tool) write() {
	written := 0
	for name, set := range t.edits {
		src, err := os.ReadFile(name)
		if err != nil {
			panic(err)
		}
		var list []edit
		for _, e := range set {
			list = append(list, e)
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].start != list[j].start {
				return list[i].start < list[j].start
			}
			return list[i].seq < list[j].seq
		})
		var out bytes.Buffer
		at := 0
		for _, e := range list {
			if e.start < at {
				fmt.Fprintf(os.Stderr, "overlap %s:%d %q\n", t.rel(name), e.start, e.text)
				continue
			}
			out.Write(src[at:e.start])
			out.WriteString(e.text)
			at = e.end
		}
		out.Write(src[at:])
		body := out.Bytes()
		for path := range t.needs[name] {
			body = withImport(name, body, path)
		}
		if formatted, err := format.Source(body); err == nil {
			body = formatted
		} else {
			fmt.Fprintln(os.Stderr, "format", t.rel(name), err)
		}
		if !bytes.Equal(body, src) {
			if err := os.WriteFile(name, body, 0o644); err != nil {
				panic(err)
			}
			written++
		}
	}
	fmt.Println("files written:", written)
}

func withImport(name string, body []byte, path string) []byte {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, body, parser.ParseComments)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse", name, err)
		return body
	}
	if !astutil.AddImport(fset, f, path) {
		return body
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return body
	}
	return buf.Bytes()
}

func typeCheck(root string) {
	pkgs := load(root)
	errs := map[string][]string{}
	seen := map[string]bool{}
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			pos := e.Pos
			if r, err := filepath.Rel(root, pos); err == nil {
				pos = r
			}
			text := pos + ": " + e.Msg
			if seen[text] {
				continue
			}
			seen[text] = true
			pkg := filepath.Dir(strings.SplitN(pos, ":", 2)[0])
			errs[pkg] = append(errs[pkg], text)
		}
	})
	total := 0
	byPkg := map[string]int{}
	for k, v := range errs {
		byPkg[k] = len(v)
		total += len(v)
	}
	fmt.Printf("type errors: %d\n", total)
	var names []string
	for n := range errs {
		names = append(names, n)
	}
	sort.Strings(names)
	if path := os.Getenv("OPT_ERRORS"); path != "" {
		var all []string
		for _, n := range names {
			all = append(all, errs[n]...)
		}
		os.WriteFile(path, []byte(strings.Join(all, "\n")+"\n"), 0o644)
	}
	for _, n := range names {
		fmt.Printf("  %5d %s\n", len(errs[n]), n)
		for i, e := range errs[n] {
			if i == 3 {
				break
			}
			fmt.Printf("        %s\n", e)
		}
	}
}
