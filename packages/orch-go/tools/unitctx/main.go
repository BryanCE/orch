// unitctx holds one rule: inside a function literal passed to Store.Atomically, every call argument of
// type context.Context is the literal's own context parameter, or a variable assigned in that body from a
// call that takes it. Any other context there, context.Background(), a field, an outer variable, is a call
// that does not join the unit of work, and waits on it. The rule has no baseline.
package unitctx

import (
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
	"golang.org/x/tools/go/packages"
)

// check loads the module at root and runs the rule on it.
func check(root string, out io.Writer) int {
	module, err := loader.LoadModule(root)
	if err != nil {
		fmt.Fprintf(out, "check:unitctx FAIL %v\n", err)
		return 1
	}
	return Check(module, out)
}

// Check runs the rule on module, writes its findings to out, and returns the exit code.
func Check(module loader.Module, out io.Writer) int {
	found, err := foreignContexts(module)
	if err != nil {
		fmt.Fprintf(out, "check:unitctx FAIL %v\n", err)
		return 1
	}
	for _, line := range found {
		fmt.Fprintf(out, "check:unitctx FAIL %s: not the unit's context. Pass the context the Atomically function receives, so the call joins the unit of work.\n", line)
	}
	if len(found) > 0 {
		return 1
	}
	fmt.Fprintln(out, "check:unitctx ok")
	return 0
}

// foreignContexts is each "<file>:<line>: <expression>" that passes a context other than the unit's.
func foreignContexts(module loader.Module) ([]string, error) {
	found := []string{}
	for _, pkg := range module.All {
		for _, file := range pkg.Syntax {
			position := pkg.Fset.Position(file.Pos())
			name, err := gate.File(module.Root, position.Filename)
			if err != nil {
				return nil, err
			}
			for _, expression := range foreignInFile(pkg, file) {
				line := pkg.Fset.Position(expression.Pos()).Line
				found = append(found, fmt.Sprintf("%s:%d: %s", name, line, types.ExprString(expression)))
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found), nil
}

// foreignInFile is each context argument, in the literals of file passed to Atomically, that is not the unit's.
func foreignInFile(pkg *packages.Package, file *ast.File) []ast.Expr {
	var foreign []ast.Expr
	ast.Inspect(file, func(node ast.Node) bool {
		literal := atomicallyLiteral(pkg.TypesInfo, node)
		if literal != nil {
			foreign = append(foreign, foreignInBody(pkg.TypesInfo, literal)...)
		}
		return true
	})
	return foreign
}

// atomicallyLiteral is the function literal a call of Store.Atomically passes, or nil when node is no such call.
func atomicallyLiteral(info *types.Info, node ast.Node) *ast.FuncLit {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return nil
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Atomically" {
		return nil
	}
	function, ok := info.Uses[selector.Sel].(*types.Func)
	if !ok || function.Pkg() == nil || !strings.HasSuffix(function.Pkg().Path(), "/internal/store") {
		return nil
	}
	literal, _ := call.Args[len(call.Args)-1].(*ast.FuncLit)
	return literal
}

// foreignInBody is each context argument in the body of literal that is not its parameter, a context a nested
// Atomically literal receives, or a variable assigned in the body from a call that takes one of those.
func foreignInBody(info *types.Info, literal *ast.FuncLit) []ast.Expr {
	allowed := map[types.Object]bool{}
	addParameters(info, literal, allowed)
	var foreign []ast.Expr
	ast.Inspect(literal.Body, func(node ast.Node) bool {
		if nested := atomicallyLiteral(info, node); nested != nil {
			addParameters(info, nested, allowed)
		}
		if assignment, ok := node.(*ast.AssignStmt); ok {
			allowFromCalls(info, assignment, allowed)
		}
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		for _, argument := range call.Args {
			if isContext(info.TypeOf(argument)) && !isAllowed(info, argument, allowed) {
				foreign = append(foreign, argument)
			}
		}
		return true
	})
	return foreign
}

// addParameters allows each context parameter of literal.
func addParameters(info *types.Info, literal *ast.FuncLit, allowed map[types.Object]bool) {
	for _, field := range literal.Type.Params.List {
		for _, name := range field.Names {
			if object := info.Defs[name]; object != nil && isContext(object.Type()) {
				allowed[object] = true
			}
		}
	}
}

// allowFromCalls allows each context variable that assignment sets from a call taking an allowed context.
func allowFromCalls(info *types.Info, assignment *ast.AssignStmt, allowed map[types.Object]bool) {
	for _, right := range assignment.Rhs {
		call, ok := right.(*ast.CallExpr)
		if !ok || !slices.ContainsFunc(call.Args, func(argument ast.Expr) bool { return isAllowed(info, argument, allowed) }) {
			continue
		}
		for _, left := range assignment.Lhs {
			identifier, ok := left.(*ast.Ident)
			if !ok {
				continue
			}
			object := info.Defs[identifier]
			if object == nil {
				object = info.Uses[identifier]
			}
			if object != nil && isContext(object.Type()) {
				allowed[object] = true
			}
		}
	}
}

// isAllowed reports whether argument is an allowed context variable.
func isAllowed(info *types.Info, argument ast.Expr, allowed map[types.Object]bool) bool {
	identifier, ok := argument.(*ast.Ident)
	return ok && allowed[info.Uses[identifier]]
}

// isContext reports whether t is context.Context.
func isContext(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "context" && named.Obj().Name() == "Context"
}
