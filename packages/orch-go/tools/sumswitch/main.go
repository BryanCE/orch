// sumswitch holds one rule: a switch over a closed type names every member of it. A closed type is a
// sealed interface (one with an unexported method, so its variants are the named types of this module that
// implement it) or a named string or integer type with two or more constants. Go's compiler does not
// check such a switch, so a new variant compiles with no case for it. A default clause does not excuse a
// missing member. The switches that predate the gate live in sumswitch-baseline.json, which only shrinks.
package sumswitch

import (
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// check loads the module at root and runs the rule on it.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	module, err := loader.LoadModule(root)
	if err != nil {
		gate.Say(out, "check:sumswitch FAIL %v\n", err)
		return 1
	}
	return Check(module, baselinePath, prune, out)
}

// Check runs the rule on module, writes its findings to out, and returns the exit code.
func Check(module loader.Module, baselinePath string, prune bool, out io.Writer) int {
	root, loaded := module.Root, module.Shipped()
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	scan := newScan(loaded)
	found, counts, err := scan.findings(root, loaded)
	if err != nil {
		gate.Say(out, "check:sumswitch FAIL %v\n", err)
		return 1
	}
	return gate.Run(out, gate.Report{
		Check:    gate.CheckSumswitch,
		Path:     baselinePath,
		Shape:    `"<file> <function>: <type> lacks <members>"`,
		Found:    found,
		Summary:  fmt.Sprintf("%d switches over closed types (%d type switches, %d value switches)", counts.typeSwitches+counts.valueSwitches, counts.typeSwitches, counts.valueSwitches),
		PruneCmd: "go run ./tools/typed -prune",
	}, prune)
}

// counts is how many switches over closed types the scan checked.
type counts struct{ typeSwitches, valueSwitches int }

// scan holds what the module declares that a switch can be closed over.
type scan struct {
	module   map[string]bool
	variants []*types.Named
	kinds    map[*types.Named][]member
}

// member is one value of a closed kind: the names of the constants that hold it.
type member struct {
	value string
	names []string
}

func newScan(loaded []*packages.Package) *scan {
	s := &scan{module: map[string]bool{}, kinds: map[*types.Named][]member{}}
	for _, pkg := range loaded {
		s.module[pkg.PkgPath] = true
	}
	for _, pkg := range loaded {
		s.collect(pkg)
	}
	for named, members := range s.kinds {
		if len(members) < 2 {
			delete(s.kinds, named)
		}
	}
	return s
}

// collect adds the named types and the constants of a package to the scan.
func (s *scan) collect(pkg *packages.Package) {
	scope := pkg.Types.Scope()
	for _, name := range scope.Names() {
		switch object := scope.Lookup(name).(type) {
		case *types.TypeName:
			if named, ok := object.Type().(*types.Named); ok && !object.IsAlias() && named.TypeParams().Len() == 0 {
				if _, isInterface := named.Underlying().(*types.Interface); !isInterface {
					s.variants = append(s.variants, named)
				}
			}
		case *types.Const:
			s.addConstant(object)
		}
	}
}

// addConstant records a constant of a named basic type under the value it holds.
func (s *scan) addConstant(object *types.Const) {
	named, ok := object.Type().(*types.Named)
	if !ok || named.Obj().Pkg() == nil || !s.module[named.Obj().Pkg().Path()] {
		return
	}
	if _, basic := named.Underlying().(*types.Basic); !basic {
		return
	}
	value := object.Val().ExactString()
	members := s.kinds[named]
	for i := range members {
		if members[i].value == value {
			members[i].names = append(members[i].names, object.Name())
			return
		}
	}
	s.kinds[named] = append(members, member{value: value, names: []string{object.Name()}})
}

// findings is every switch over a closed type that lacks a member, and how many switches it checked.
func (s *scan) findings(root string, loaded []*packages.Package) ([]gate.Finding, counts, error) {
	var found []gate.Finding
	var total counts
	seen := map[string]int{}
	for _, pkg := range loaded {
		for _, file := range pkg.Syntax {
			name, err := gate.File(root, pkg.Fset.Position(file.Pos()).Filename)
			if err != nil {
				return nil, total, err
			}
			if !loader.Scanned(name) {
				continue
			}
			for _, declaration := range file.Decls {
				function, ok := declaration.(*ast.FuncDecl)
				if !ok || function.Body == nil {
					continue
				}
				ast.Inspect(function.Body, func(node ast.Node) bool {
					subject, missing, checked := s.inspect(pkg, node)
					if !checked {
						return true
					}
					if _, isType := node.(*ast.TypeSwitchStmt); isType {
						total.typeSwitches++
					} else {
						total.valueSwitches++
					}
					if len(missing) > 0 {
						found = append(found, finding(pkg, name, function, node, subject, missing, seen))
					}
					return true
				})
			}
		}
	}
	return found, total, nil
}

// finding is the finding for a switch node in function that lacks the missing members of subject.
func finding(pkg *packages.Package, file string, function *ast.FuncDecl, node ast.Node, subject string, missing []string, seen map[string]int) gate.Finding {
	key := fmt.Sprintf("%s %s: %s lacks %s", file, function.Name.Name, subject, strings.Join(missing, ", "))
	seen[key]++
	if seen[key] > 1 {
		key = fmt.Sprintf("%s (#%d)", key, seen[key])
	}
	position := pkg.Fset.Position(node.Pos())
	return gate.Finding{Key: key, Message: fmt.Sprintf("%s:%d: switch over %s has no case for %s", file, position.Line, subject, strings.Join(missing, ", "))}
}

// inspect reports, for a node that is a switch over a closed type, the type's name and the members the
// switch lacks. checked is false for any other node.
func (s *scan) inspect(pkg *packages.Package, node ast.Node) (subject string, missing []string, checked bool) {
	switch statement := node.(type) {
	case *ast.TypeSwitchStmt:
		return s.inspectTypeSwitch(pkg.TypesInfo, statement)
	case *ast.SwitchStmt:
		return s.inspectValueSwitch(pkg.TypesInfo, statement)
	}
	return "", nil, false
}

// inspectTypeSwitch checks a type switch whose subject is a sealed interface of the module.
func (s *scan) inspectTypeSwitch(info *types.Info, statement *ast.TypeSwitchStmt) (string, []string, bool) {
	assertion := typeSwitchSubject(statement)
	if assertion == nil {
		return "", nil, false
	}
	named, ok := types.Unalias(info.TypeOf(assertion.X)).(*types.Named)
	if !ok {
		return "", nil, false
	}
	iface, closed := s.closedInterface(named)
	if !closed {
		return "", nil, false
	}
	var cases []types.Type
	for _, expression := range caseExpressions(statement.Body) {
		if caseType := info.TypeOf(expression); caseType != nil && !isNilType(caseType) {
			cases = append(cases, caseType)
		}
	}
	var missing []string
	for _, variant := range s.variantsOf(iface) {
		if !covered(variant, cases) {
			missing = append(missing, variant.Obj().Name())
		}
	}
	slices.Sort(missing)
	return named.Obj().Name(), missing, true
}

// typeSwitchSubject is the x.(type) expression of a type switch.
func typeSwitchSubject(statement *ast.TypeSwitchStmt) *ast.TypeAssertExpr {
	switch assign := statement.Assign.(type) {
	case *ast.ExprStmt:
		assertion, _ := assign.X.(*ast.TypeAssertExpr)
		return assertion
	case *ast.AssignStmt:
		assertion, _ := assign.Rhs[0].(*ast.TypeAssertExpr)
		return assertion
	}
	return nil
}

func isNilType(t types.Type) bool {
	basic, ok := t.(*types.Basic)
	return ok && basic.Kind() == types.UntypedNil
}

// caseExpressions is every expression the case clauses of a switch body name.
func caseExpressions(body *ast.BlockStmt) []ast.Expr {
	var expressions []ast.Expr
	for _, statement := range body.List {
		if clause, ok := statement.(*ast.CaseClause); ok {
			expressions = append(expressions, clause.List...)
		}
	}
	return expressions
}

// closedInterface is named's interface when named is an interface of the module with an unexported method.
func (s *scan) closedInterface(named *types.Named) (*types.Interface, bool) {
	if named.Obj().Pkg() == nil || !s.module[named.Obj().Pkg().Path()] || named.TypeParams().Len() > 0 {
		return nil, false
	}
	return sealedInterface(named.Underlying())
}

// sealedInterface is the interface underlying a type when it has an unexported method.
func sealedInterface(underlying types.Type) (*types.Interface, bool) {
	iface, ok := underlying.(*types.Interface)
	if !ok {
		return nil, false
	}
	for i := 0; i < iface.NumMethods(); i++ {
		if !iface.Method(i).Exported() {
			return iface, true
		}
	}
	return nil, false
}

// variantsOf is the named types of the module that implement the closed interface. A struct that embeds a
// value of the interface carries the methods along but is a wrapper, not a variant.
func (s *scan) variantsOf(iface *types.Interface) []*types.Named {
	var variants []*types.Named
	for _, candidate := range s.variants {
		if implements(candidate, iface) && !embedsImplementation(candidate, iface) {
			variants = append(variants, candidate)
		}
	}
	return variants
}

// implements says whether the named type, or a pointer to it, implements iface.
func implements(named *types.Named, iface *types.Interface) bool {
	return types.Implements(named, iface) || types.Implements(types.NewPointer(named), iface)
}

// embedsImplementation says whether the named type is a struct with an embedded field that itself
// implements iface.
func embedsImplementation(named *types.Named, iface *types.Interface) bool {
	structure, ok := named.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := 0; i < structure.NumFields(); i++ {
		field := structure.Field(i)
		if field.Embedded() && (types.Implements(field.Type(), iface) || types.Implements(types.NewPointer(field.Type()), iface)) {
			return true
		}
	}
	return false
}

// covered says whether some case names the variant, as a value or a pointer, or names a closed
// interface the variant implements.
func covered(variant *types.Named, cases []types.Type) bool {
	for _, caseType := range cases {
		if pointer, ok := caseType.(*types.Pointer); ok {
			caseType = pointer.Elem()
		}
		if types.Identical(caseType, variant) {
			return true
		}
		if named, ok := caseType.(*types.Named); ok {
			if iface, sealed := sealedInterface(named.Underlying()); sealed && implements(variant, iface) {
				return true
			}
		}
	}
	return false
}

// inspectValueSwitch checks an expression switch whose tag is a closed kind of the module.
func (s *scan) inspectValueSwitch(info *types.Info, statement *ast.SwitchStmt) (string, []string, bool) {
	if statement.Tag == nil {
		return "", nil, false
	}
	named, ok := types.Unalias(info.TypeOf(statement.Tag)).(*types.Named)
	if !ok || s.kinds[named] == nil {
		return "", nil, false
	}
	coveredValues := map[string]bool{}
	for _, expression := range caseExpressions(statement.Body) {
		if value := info.Types[expression].Value; value != nil {
			coveredValues[value.ExactString()] = true
		}
	}
	var missing []string
	for _, each := range s.kinds[named] {
		if !coveredValues[each.value] {
			missing = append(missing, each.names[0])
		}
	}
	slices.Sort(missing)
	return named.Obj().Name(), missing, true
}
