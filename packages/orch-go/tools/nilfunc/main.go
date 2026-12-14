// nilfunc holds one rule: no call passes nil where the callee takes a function value. A function
// parameter that may be nil is a type too weak: its callee either checks it on every use or crashes
// orchd on the call that forgot. The calls that predate the gate live in nilfunc-baseline.json, which
// only shrinks.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/tools/baseline"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// scanned are the package patterns whose non-test, hand-written Go files the rule covers.
var scanned = []string{"./cmd/...", "./internal/..."}

func main() {
	path := flag.String("baseline", "nilfunc-baseline.json", "the calls that predate the gate")
	prune := flag.Bool("prune", false, "delete baseline calls gone from the code")
	flag.Parse()
	os.Exit(check(".", *path, *prune, os.Stdout))
}

// check runs the rule on the module at root, writes its findings to out, and returns the exit code.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	found, err := nilFunctionCalls(root)
	if err != nil {
		fmt.Fprintf(out, "check:nilfunc FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	held, err := baseline.Read(baselinePath, `"<file> -> <callee>(<parameter>)"`)
	if err != nil {
		fmt.Fprintf(out, "check:nilfunc FAIL %v\n", err)
		return 1
	}
	added, stale := baseline.Ratchet(found, held)
	if prune && len(stale) > 0 {
		kept := slices.DeleteFunc(slices.Clone(held), func(line string) bool { return slices.Contains(stale, line) })
		if err := baseline.Write(baselinePath, kept); err != nil {
			fmt.Fprintf(out, "check:nilfunc FAIL %v\n", err)
			return 1
		}
		fmt.Fprintf(out, "check:nilfunc pruned %d calls gone from the code\n", len(stale))
		stale = nil
	}
	for _, line := range added {
		fmt.Fprintf(out, "check:nilfunc FAIL %s: nil for a function value. Pass a function, or give the callee a second function for the work that is optional. Never add it to the baseline.\n", line)
	}
	for _, line := range stale {
		fmt.Fprintf(out, "check:nilfunc FAIL %s: gone from the code; run go run ./tools/nilfunc -prune\n", line)
	}
	if len(added) > 0 || len(stale) > 0 {
		return 1
	}
	fmt.Fprintf(out, "check:nilfunc ok: %d baseline calls left\n", len(found))
	return 0
}

// nilFunctionCalls is each "<file> -> <callee>(<parameter>)" where a call in file passes nil for that
// function parameter, sorted and unique.
func nilFunctionCalls(root string) ([]string, error) {
	loaded, err := loader.Load(root, false, scanned...)
	if err != nil {
		return nil, err
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	found := []string{}
	for _, pkg := range loaded {
		for _, file := range pkg.Syntax {
			name, err := filepath.Rel(absolute, pkg.Fset.Position(file.Pos()).Filename)
			if err != nil {
				return nil, err
			}
			if strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, ".gen.go") {
				continue
			}
			for _, call := range nilFunctionArguments(pkg.TypesInfo, file) {
				found = append(found, filepath.ToSlash(name)+" -> "+call)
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
