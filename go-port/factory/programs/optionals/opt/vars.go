// vars.go finds the variables, parameters and results of type pointer-to-basic that hold an optional, and
// marks them as targets beside the struct fields. A target is found from a conversion that touches it, and
// the set grows along each assignment, call and return, so one run moves the conversions as far as it can.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

// decl is one variable, parameter or result of type pointer-to-basic.
type decl struct {
	name       string
	elem       types.Type
	named      bool
	p          *packages.Package
	file       *ast.File
	fileName   string
	start, end int      // the type expression to rewrite; start < 0 when the type is inferred
	group      []string // the keys declared by the same type expression
	fn         string   // the key of the function that owns a parameter or a result
	from       string   // the key of the call result that gives an inferred variable its type; "?" is no such result
	single     bool     // the variable is defined alone, so its value can be converted where it is defined
}

type varSet struct {
	decls       map[string]*decl
	barred      map[string]bool // a variable written through, or whose address is taken
	soft        map[string]bool // a variable given to an interface parameter
	barredFuncs map[string]bool // a function used as a value, or a method that an interface names
	interfaces  []*types.Interface
	fed         map[ast.Expr]bool
}

func newVarSet() *varSet {
	return &varSet{decls: map[string]*decl{}, barred: map[string]bool{}, soft: map[string]bool{}, barredFuncs: map[string]bool{}, fed: map[ast.Expr]bool{}}
}

var printers = map[string]bool{"Sprintf": true, "Errorf": true, "Printf": true, "Fprintf": true, "Sprint": true, "Sprintln": true, "Println": true, "Fprintln": true, "Fprint": true, "Print": true}

func (t *tool) handFile(name string) bool {
	if !t.inModule(name) {
		return false
	}
	rel := t.rel(name)
	return strings.HasPrefix(rel, "internal/") || strings.HasPrefix(rel, "cmd/")
}

// scan records each declaration, and each reason a variable or a function keeps its pointer.
func (t *tool) scan(pkgs []*packages.Package) {
	for _, p := range pkgs {
		for _, obj := range p.TypesInfo.Defs {
			name, ok := obj.(*types.TypeName)
			if !ok {
				continue
			}
			if iface, ok := name.Type().Underlying().(*types.Interface); ok {
				t.vars.interfaces = append(t.vars.interfaces, iface)
			}
		}
	}
	for _, p := range pkgs {
		for _, file := range p.Syntax {
			name := p.Fset.Position(file.Pos()).Filename
			if !t.handFile(name) {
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
				t.scanNode(s, n, stack)
				return true
			})
		}
	}
}

func (t *tool) scanNode(s site, n ast.Node, stack []ast.Node) {
	switch x := n.(type) {
	case *ast.FuncDecl:
		t.scanFunc(s, x)
	case *ast.ValueSpec:
		t.scanSpec(s, x)
	case *ast.AssignStmt:
		call, _ := unparen(x.Rhs[0]).(*ast.CallExpr)
		for i, l := range x.Lhs {
			if star, ok := unparen(l).(*ast.StarExpr); ok {
				t.bar(s, star.X)
			}
			id, ok := l.(*ast.Ident)
			if !ok || x.Tok != token.DEFINE {
				continue
			}
			t.inferred(s, id)
			v, defined := s.p.TypesInfo.Defs[id].(*types.Var)
			if !defined {
				continue
			}
			d := t.vars.decls[t.key(s.p.Fset, v.Pos())]
			if d == nil || d.start >= 0 {
				continue
			}
			d.single = len(x.Lhs) == len(x.Rhs)
			source, index := call, i
			if d.single {
				source, _ = unparen(x.Rhs[i]).(*ast.CallExpr)
				index = 0
			}
			switch {
			case source != nil && !t.isHelper(s, source):
				if d.from = t.resultKey(s, source, index); d.from == "" {
					d.from = "?"
				}
			case !d.single:
				d.from = "?"
			}
		}
	case *ast.IncDecStmt:
		if star, ok := unparen(x.X).(*ast.StarExpr); ok {
			t.bar(s, star.X)
		}
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			t.bar(s, x.X)
		}
	case *ast.CallExpr:
		t.scanCall(s, x)
	case *ast.Ident:
		fn, ok := s.p.TypesInfo.Uses[x].(*types.Func)
		if ok && !calledAt(x, stack) {
			t.vars.barredFuncs[t.key(s.p.Fset, fn.Origin().Pos())] = true
		}
	}
}

// calledAt reports whether the identifier of a function is the callee of a call.
func calledAt(id *ast.Ident, stack []ast.Node) bool {
	var at ast.Expr = id
	i := len(stack) - 2
	for ; i >= 0; i-- {
		switch par := stack[i].(type) {
		case *ast.SelectorExpr:
			if par.Sel != at {
				return true // the package or the receiver of a selector, not a function value
			}
			at = par
			continue
		case *ast.ParenExpr:
			at = par
			continue
		case *ast.IndexExpr:
			if par.X == at {
				at = par
				continue
			}
		case *ast.IndexListExpr:
			if par.X == at {
				at = par
				continue
			}
		case *ast.CallExpr:
			return par.Fun == at
		}
		return false
	}
	return false
}

func (t *tool) varKey(s site, e ast.Expr) (string, bool) {
	id, ok := unparen(e).(*ast.Ident)
	if !ok {
		return "", false
	}
	v, ok := s.p.TypesInfo.ObjectOf(id).(*types.Var)
	if !ok || v.IsField() {
		return "", false
	}
	if _, _, ok := optionalElem(v.Type()); !ok {
		return "", false
	}
	return t.key(s.p.Fset, v.Origin().Pos()), true
}

func (t *tool) bar(s site, e ast.Expr) {
	if k, ok := t.varKey(s, e); ok {
		t.vars.barred[k] = true
	}
}

// scanCall bars a variable that a call can write through: the callee is not a function of this module
// that the program reads, or the parameter is an interface.
func (t *tool) scanCall(s site, call *ast.CallExpr) {
	fn := t.callee(s, call)
	for i, arg := range call.Args {
		k, ok := t.varKey(s, arg)
		if !ok {
			continue
		}
		if fn == nil {
			if tv, known := s.p.TypesInfo.Types[call.Fun]; !known || !tv.IsType() {
				t.vars.barred[k] = true
			}
			continue
		}
		if fn.Pkg() != nil && fn.Pkg().Path() == "fmt" && printers[fn.Name()] {
			continue
		}
		sig := fn.Type().(*types.Signature)
		index := i
		if sig.Variadic() && index >= sig.Params().Len()-1 {
			index = sig.Params().Len() - 1
		}
		if index >= sig.Params().Len() {
			continue
		}
		param := sig.Params().At(index).Type()
		if sig.Variadic() && index == sig.Params().Len()-1 {
			param = param.(*types.Slice).Elem()
		}
		if _, isInterface := param.Underlying().(*types.Interface); isInterface {
			t.vars.soft[k] = true
		}
	}
}

func (t *tool) inferred(s site, id *ast.Ident) {
	v, ok := s.p.TypesInfo.Defs[id].(*types.Var)
	if !ok {
		return
	}
	elem, named, ok := optionalElem(v.Type())
	if !ok {
		return
	}
	k := t.key(s.p.Fset, v.Pos())
	if _, seen := t.vars.decls[k]; !seen {
		t.vars.decls[k] = &decl{name: id.Name, elem: elem, named: named, p: s.p, file: s.file, fileName: s.name, start: -1, group: []string{k}}
	}
}

func (t *tool) scanSpec(s site, spec *ast.ValueSpec) {
	if spec.Type == nil {
		for _, id := range spec.Names {
			t.inferred(s, id)
		}
		return
	}
	star, ok := spec.Type.(*ast.StarExpr)
	if !ok {
		return
	}
	elem, named, ok := optionalElem(s.p.TypesInfo.TypeOf(star))
	if !ok {
		return
	}
	var group []string
	for _, id := range spec.Names {
		if v, ok := s.p.TypesInfo.Defs[id].(*types.Var); ok {
			group = append(group, t.key(s.p.Fset, v.Pos()))
		}
	}
	for i, k := range group {
		t.vars.decls[k] = &decl{name: spec.Names[i].Name, elem: elem, named: named, p: s.p, file: s.file, fileName: s.name, start: s.off(star.Pos()), end: s.off(star.End()), group: group}
	}
}

func (t *tool) scanFunc(s site, fd *ast.FuncDecl) {
	fn, ok := s.p.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return
	}
	fkey := t.key(s.p.Fset, fn.Pos())
	sig := fn.Type().(*types.Signature)
	if fd.Recv != nil && t.namedByInterface(fn, sig) {
		t.vars.barredFuncs[fkey] = true
	}
	t.scanFields(s, fd.Type.Params, sig.Params(), fkey, sig.Variadic())
	t.scanFields(s, fd.Type.Results, sig.Results(), fkey, false)
}

func (t *tool) scanFields(s site, list *ast.FieldList, vars *types.Tuple, fkey string, variadic bool) {
	if list == nil {
		return
	}
	index := 0
	for _, f := range list.List {
		count := len(f.Names)
		if count == 0 {
			count = 1
		}
		star, ok := f.Type.(*ast.StarExpr)
		elem, named, isOptional := types.Type(nil), false, false
		if ok {
			elem, named, isOptional = optionalElem(s.p.TypesInfo.TypeOf(star))
		}
		if isOptional && index+count <= vars.Len() {
			var group []string
			for i := 0; i < count; i++ {
				group = append(group, t.key(s.p.Fset, vars.At(index+i).Pos()))
			}
			for i, k := range group {
				t.vars.decls[k] = &decl{name: vars.At(index + i).Name(), elem: elem, named: named, p: s.p, file: s.file, fileName: s.name, start: s.off(star.Pos()), end: s.off(star.End()), group: group, fn: fkey}
			}
		}
		index += count
	}
	_ = variadic
}

// namedByInterface reports whether an interface of the module names a method that this one satisfies.
func (t *tool) namedByInterface(fn *types.Func, sig *types.Signature) bool {
	recv := sig.Recv().Type()
	for _, iface := range t.vars.interfaces {
		for i := 0; i < iface.NumMethods(); i++ {
			if iface.Method(i).Name() != fn.Name() {
				continue
			}
			if types.Implements(recv, iface) || types.Implements(types.NewPointer(recv), iface) {
				return true
			}
		}
	}
	return false
}

func (t *tool) eligible(k string) bool {
	d := t.vars.decls[k]
	if d == nil || d.fn != "" && t.vars.barredFuncs[d.fn] {
		return false
	}
	for _, member := range d.group {
		if t.vars.barred[member] || t.vars.soft[member] {
			return false
		}
	}
	return true
}

// forced reports whether the variable takes its type from a result that is a target: it follows the result.
func (t *tool) forced(k string) bool {
	d := t.vars.decls[k]
	if d == nil || d.from == "" || t.vars.barred[k] {
		return false
	}
	_, given := t.fields[d.from]
	return given
}

// barSources bars the result that gives its type to a variable the program cannot change.
func (t *tool) barSources() {
	for k, d := range t.vars.decls {
		if d.from != "" && d.from != "?" && t.vars.barred[k] {
			t.vars.barred[d.from] = true
		}
	}
}

// mark makes the declaration at k, and each name declared with it, a target. It reports a change.
func (t *tool) mark(k string) bool {
	if _, done := t.fields[k]; done || !t.eligible(k) && !t.forced(k) {
		return false
	}
	d := t.vars.decls[k]
	if d.from != "" {
		if _, given := t.fields[d.from]; !given && !t.mark(d.from) && !d.single {
			return false
		}
	}
	for _, member := range d.group {
		each := t.vars.decls[member]
		t.fields[member] = field{each.name, each.elem, false, each.named}
	}
	if d.start >= 0 {
		t.add(d.fileName, d.start, d.end, t.optional(d.p, d.file, d.fileName, d.elem))
	}
	t.counts["declarations"] += len(d.group)
	return true
}

func (t *tool) callee(s site, call *ast.CallExpr) *types.Func {
	fun := unparen(call.Fun)
	switch ix := fun.(type) {
	case *ast.IndexExpr:
		fun = ix.X
	case *ast.IndexListExpr:
		fun = ix.X
	}
	var id *ast.Ident
	switch x := fun.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	default:
		return nil
	}
	fn, _ := s.p.TypesInfo.Uses[id].(*types.Func)
	return fn
}

// paramKey is the key of the parameter that argument i of the call feeds, or "".
func (t *tool) paramKey(s site, call *ast.CallExpr, i int) string {
	fn := t.callee(s, call)
	if fn == nil {
		return ""
	}
	sig := fn.Origin().Type().(*types.Signature)
	if i >= sig.Params().Len() || sig.Variadic() && i >= sig.Params().Len()-1 {
		return ""
	}
	return t.key(s.p.Fset, sig.Params().At(i).Pos())
}

// resultKey is the key of result i of the function that the call calls, or "".
func (t *tool) resultKey(s site, call *ast.CallExpr, i int) string {
	fn := t.callee(s, call)
	if fn == nil {
		return ""
	}
	sig := fn.Origin().Type().(*types.Signature)
	if i >= sig.Results().Len() {
		return ""
	}
	return t.key(s.p.Fset, sig.Results().At(i).Pos())
}

// pull marks the variable, or the one result of the function, that gives its value to a target.
func (t *tool) pull(s site, value ast.Expr) bool {
	if k, ok := t.varKey(s, value); ok {
		return t.mark(k)
	}
	call, ok := unparen(value).(*ast.CallExpr)
	if !ok || t.isHelper(s, call) {
		return false
	}
	fn := t.callee(s, call)
	if fn == nil || fn.Type().(*types.Signature).Results().Len() != 1 {
		return false
	}
	return t.mark(t.resultKey(s, call, 0))
}

// into reports whether k is a target, and then pulls the value that flows into it.
func (t *tool) into(s site, k string, value ast.Expr) bool {
	if _, ok := t.fields[k]; !ok || k == "" {
		return false
	}
	return t.pull(s, value)
}

// optionalSource reports whether e is an optional read as a pointer, or a target already.
func (t *tool) optionalSource(s site, e ast.Expr) bool {
	if call, ok := unparen(e).(*ast.CallExpr); ok && len(call.Args) == 0 && t.orchdFunc(s, call) == "Pointer" {
		return true
	}
	_, ok := t.target(s, e)
	return ok
}

// enclosing is the function declaration around the node at the top of the stack, or nil inside a literal.
func enclosing(stack []ast.Node) *ast.FuncDecl {
	for i := len(stack) - 1; i >= 0; i-- {
		switch fn := stack[i].(type) {
		case *ast.FuncLit:
			return nil
		case *ast.FuncDecl:
			return fn
		}
	}
	return nil
}

// grow marks each declaration that a conversion or a target touches, until the set is stable.
func (t *tool) grow(pkgs []*packages.Package) {
	t.barSources()
	for changed := true; changed; {
		changed = false
		for k := range t.vars.decls {
			if _, done := t.fields[k]; !done && t.forced(k) && t.mark(k) {
				changed = true
			}
		}
		for _, p := range pkgs {
			for _, file := range p.Syntax {
				name := p.Fset.Position(file.Pos()).Filename
				if !t.handFile(name) {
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
					if t.growNode(s, n, stack) {
						changed = true
					}
					return true
				})
			}
		}
	}
}

func (t *tool) growNode(s site, n ast.Node, stack []ast.Node) bool {
	changed := false
	switch x := n.(type) {
	case *ast.CallExpr:
		if t.orchdFunc(s, x) == "OfPointer" && len(x.Args) == 1 {
			if k, ok := t.varKey(s, x.Args[0]); ok {
				changed = t.mark(k) || changed
			}
			if inner, ok := unparen(x.Args[0]).(*ast.CallExpr); ok && !t.isHelper(s, inner) {
				if fn := t.callee(s, inner); fn != nil && fn.Type().(*types.Signature).Results().Len() == 1 {
					changed = t.mark(t.resultKey(s, inner, 0)) || changed
				}
			}
		}
		for i, arg := range x.Args {
			if t.optionalSource(s, arg) {
				changed = t.mark(t.paramKey(s, x, i)) || changed
			}
			changed = t.into(s, t.paramKey(s, x, i), arg) || changed
		}
	case *ast.AssignStmt:
		changed = t.growAssign(s, x) || changed
	case *ast.ValueSpec:
		if len(x.Values) == len(x.Names) {
			for i, id := range x.Names {
				v, ok := s.p.TypesInfo.Defs[id].(*types.Var)
				if !ok {
					continue
				}
				if t.optionalSource(s, x.Values[i]) {
					changed = t.mark(t.key(s.p.Fset, v.Pos())) || changed
				}
				changed = t.into(s, t.key(s.p.Fset, v.Pos()), x.Values[i]) || changed
			}
		}
	case *ast.ReturnStmt:
		fd := enclosing(stack)
		if fd == nil {
			break
		}
		fn, ok := s.p.TypesInfo.Defs[fd.Name].(*types.Func)
		if !ok {
			break
		}
		results := fn.Type().(*types.Signature).Results()
		if call, ok := unparen(firstOf(x.Results)).(*ast.CallExpr); ok && len(x.Results) == 1 && results.Len() > 1 {
			for i := 0; i < results.Len(); i++ {
				outer, inner := t.key(s.p.Fset, results.At(i).Pos()), t.resultKey(s, call, i)
				if _, given := t.fields[inner]; given && inner != "" {
					changed = t.mark(outer) || changed
				}
				if _, given := t.fields[outer]; given {
					changed = t.mark(inner) || changed
				}
			}
			break
		}
		if len(x.Results) != results.Len() {
			break
		}
		for i, value := range x.Results {
			k := t.key(s.p.Fset, results.At(i).Pos())
			if t.optionalSource(s, value) {
				changed = t.mark(k) || changed
			}
			changed = t.into(s, k, value) || changed
		}
	}
	return changed
}

func firstOf(list []ast.Expr) ast.Expr {
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

func (t *tool) growAssign(s site, x *ast.AssignStmt) bool {
	changed := false
	if len(x.Lhs) == len(x.Rhs) {
		for i, l := range x.Lhs {
			k, ok := t.varKey(s, l)
			if !ok {
				continue
			}
			if t.optionalSource(s, x.Rhs[i]) {
				changed = t.mark(k) || changed
			}
			changed = t.into(s, k, x.Rhs[i]) || changed
		}
		return changed
	}
	call, ok := unparen(x.Rhs[0]).(*ast.CallExpr)
	if !ok || len(x.Rhs) != 1 {
		return false
	}
	for i, l := range x.Lhs {
		k, isVar := t.varKey(s, l)
		if _, target := t.fields[t.resultKey(s, call, i)]; isVar && target {
			changed = t.mark(k) || changed
		}
	}
	return changed
}

// feed gives each value that flows into a target to the value rule, before the walk reaches the value.
func (t *tool) feed(s site, n ast.Node, stack []ast.Node) {
	give := func(k string, value ast.Expr) {
		if _, ok := t.fields[k]; ok && k != "" {
			t.vars.fed[unparen(value)] = true
			t.value(s, k, value, nil, nil)
		}
	}
	switch x := n.(type) {
	case *ast.CallExpr:
		if t.orchdFunc(s, x) == "OfPointer" && len(x.Args) == 1 {
			if inner, ok := unparen(x.Args[0]).(*ast.CallExpr); ok && t.isHelper(s, inner) {
				fun := unparen(x.Fun)
				start := fun.Pos()
				if sel, ok := fun.(*ast.SelectorExpr); ok {
					start = sel.Sel.Pos()
				}
				t.add(s.name, s.off(start), s.off(inner.Args[0].Pos()), "Some(")
				t.add(s.name, s.off(inner.Args[0].End()), s.off(x.End()), ")")
				t.count(t.key(s.p.Fset, x.Pos()), "OfPointer(helper(e))")
			}
		}
		for i, arg := range x.Args {
			give(t.paramKey(s, x, i), arg)
		}
	case *ast.AssignStmt:
		if len(x.Lhs) != len(x.Rhs) {
			break
		}
		for i, l := range x.Lhs {
			if k, ok := t.varKey(s, l); ok {
				give(k, x.Rhs[i])
			}
		}
	case *ast.ValueSpec:
		if len(x.Values) != len(x.Names) {
			break
		}
		for i, id := range x.Names {
			if v, ok := s.p.TypesInfo.Defs[id].(*types.Var); ok {
				give(t.key(s.p.Fset, v.Pos()), x.Values[i])
			}
		}
	case *ast.ReturnStmt:
		fd := enclosing(stack)
		if fd == nil {
			break
		}
		fn, ok := s.p.TypesInfo.Defs[fd.Name].(*types.Func)
		if !ok {
			break
		}
		results := fn.Type().(*types.Signature).Results()
		if len(x.Results) != results.Len() {
			break
		}
		for i, value := range x.Results {
			give(t.key(s.p.Fset, results.At(i).Pos()), value)
		}
	}
}
