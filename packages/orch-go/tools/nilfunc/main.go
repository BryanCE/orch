// nilfunc holds one rule: no call passes nil where the callee takes a function value. A function
// parameter that may be nil is a type too weak: its callee either checks it on every use or crashes
// orchd on the call that forgot. The calls that predate the gate live in nilfunc-baseline.json, which
// only shrinks.
package nilfunc

import (
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"path/filepath"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// check loads the module at root and runs the rule on it.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	module, err := loader.LoadModule(root)
	if err != nil {
		fmt.Fprintf(out, "check:nilfunc FAIL %v\n", err)
		return 1
	}
	return Check(module, baselinePath, prune, out)
}

// Check runs the rule on module, writes its findings to out, and returns the exit code.
func Check(module loader.Module, baselinePath string, prune bool, out io.Writer) int {
	found, err := nilFunctionCalls(module)
	if err != nil {
		fmt.Fprintf(out, "check:nilfunc FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(module.Root, baselinePath)
	}
	findings := make([]gate.Finding, len(found))
	for i, call := range found {
		findings[i] = gate.Finding{Key: call, Message: call + ": nil for a function value. Pass a function, or give the callee a second function for the work that is optional. Never add it to the baseline."}
	}
	return gate.Run(out, gate.Report{
		Tool:     "nilfunc",
		Path:     baselinePath,
		Shape:    `"<file> -> <callee>(<parameter>)"`,
		Found:    findings,
		Summary:  fmt.Sprintf("%d baseline calls left", len(found)),
		PruneCmd: "go run ./tools/typed -prune",
	}, prune)
}

// nilFunctionCalls is each "<file> -> <callee>(<parameter>)" where a call in file passes nil for that
// function parameter, sorted and unique.
func nilFunctionCalls(module loader.Module) ([]string, error) {
	found := []string{}
	for _, pkg := range module.Shipped() {
		for _, file := range pkg.Syntax {
			name, err := gate.File(module.Root, pkg.Fset.Position(file.Pos()).Filename)
			if err != nil {
				return nil, err
			}
			if !loader.Scanned(name) {
				continue
			}
			for _, call := range nilFunctionArguments(pkg.TypesInfo, file) {
				found = append(found, name+" -> "+call)
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found), nil
}

// nilFunctionArguments is each "<callee>(<parameter>)" a call in file passes nil for.
func nilFunctionArguments(info *types.Info, file *ast.File) []string {
	calls := []string{}
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		signature, ok := info.TypeOf(call.Fun).(*types.Signature)
		if !ok {
			return true
		}
		for index, argument := range call.Args {
			if takesFunction(signature, index) && isNil(info, argument) {
				calls = append(calls, types.ExprString(call.Fun)+"("+signature.Params().At(index).Name()+")")
			}
		}
		return true
	})
	return calls
}

// takesFunction reports whether the parameter at index is one function value, not the variadic rest.
func takesFunction(signature *types.Signature, index int) bool {
	last := signature.Params().Len() - 1
	if index > last || (signature.Variadic() && index == last) {
		return false
	}
	_, isFunction := signature.Params().At(index).Type().Underlying().(*types.Signature)
	return isFunction
}

// isNil reports whether the expression is the predeclared nil.
func isNil(info *types.Info, expression ast.Expr) bool {
	identifier, ok := expression.(*ast.Ident)
	if !ok {
		return false
	}
	_, predeclared := info.Uses[identifier].(*types.Nil)
	return predeclared
}
