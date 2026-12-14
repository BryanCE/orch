// Package floatverb holds one rule: no format call prints a float with %v. Go writes a large float as
// 1.073008e+06, so a process id or a count that the protocol carries as a number prints wrong. The calls
// that predate the gate live in floatverb-baseline.json, which only shrinks.
package floatverb

import (
	"go/ast"
	"go/constant"
	"go/types"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// Check runs the rule on module, writes its findings to out, and returns the exit code.
func Check(module loader.Module, baselinePath string, prune bool, out io.Writer) int {
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(module.Root, baselinePath)
	}
	found, err := floatsPrintedLoose(module)
	if err != nil {
		return gate.Fail(out, "floatverb", err)
	}
	return gate.Run(out, gate.Report{
		Tool:     "floatverb",
		Path:     baselinePath,
		Shape:    `"<file> <function>: %v of <expression>"`,
		Found:    found,
		Summary:  strconv.Itoa(len(found)) + " baseline calls left",
		PruneCmd: "go run ./tools/typed -prune",
	}, prune)
}

// floatsPrintedLoose is one finding for each float a format call of the shipped code prints with %v.
func floatsPrintedLoose(module loader.Module) ([]gate.Finding, error) {
	found := []gate.Finding{}
	for _, pkg := range module.Shipped() {
		for _, file := range pkg.Syntax {
			name, err := gate.File(module.Root, pkg.Fset.Position(file.Pos()).Filename)
			if err != nil {
				return nil, err
			}
			if !loader.Scanned(name) {
				continue
			}
			for _, declaration := range file.Decls {
				function, isFunction := declaration.(*ast.FuncDecl)
				if !isFunction || function.Body == nil {
					continue
				}
				for _, printed := range looseFloats(pkg, function.Body) {
					key := name + " " + function.Name.Name + ": %v of " + types.ExprString(printed)
					found = append(found, gate.Finding{Key: key, Message: key + ". State the integer type in the schema, or format the number with the one number formatter. Never add it to the baseline."})
				}
			}
		}
	}
	slices.SortFunc(found, func(a, b gate.Finding) int { return strings.Compare(a.Key, b.Key) })
	return slices.CompactFunc(found, func(a, b gate.Finding) bool { return a.Key == b.Key }), nil
}

// looseFloats is each argument of a fmt format call in body that is a float and meets a %v verb.
func looseFloats(pkg *packages.Package, body *ast.BlockStmt) []ast.Expr {
	var loose []ast.Expr
	ast.Inspect(body, func(node ast.Node) bool {
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			return true
		}
		format, arguments, isFormat := formatCall(pkg.TypesInfo, call)
		if !isFormat {
			return true
		}
		for index, verb := range verbs(format) {
			if verb == 'v' && index < len(arguments) && isFloat(pkg.TypesInfo.TypeOf(arguments[index])) {
				loose = append(loose, arguments[index])
			}
		}
		return true
	})
	return loose
}

// formatCall is the constant format of a call to a fmt format function, and the arguments after it.
func formatCall(info *types.Info, call *ast.CallExpr) (string, []ast.Expr, bool) {
	selector, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return "", nil, false
	}
	callee, isFunction := info.Uses[selector.Sel].(*types.Func)
	if !isFunction || callee.Pkg() == nil || callee.Pkg().Path() != "fmt" {
		return "", nil, false
	}
	at, takesFormat := formatIndex(callee.Name())
	if !takesFormat || len(call.Args) <= at {
		return "", nil, false
	}
	stated := info.Types[call.Args[at]].Value
	if stated == nil || stated.Kind() != constant.String {
		return "", nil, false
	}
	return constant.StringVal(stated), call.Args[at+1:], true
}

// formatIndex is the index of the format argument of the fmt function called name, when it takes one.
func formatIndex(name string) (int, bool) {
	switch name {
	case "Sprintf", "Printf", "Errorf":
		return 0, true
	case "Fprintf", "Appendf":
		return 1, true
	}
	return 0, false
}

// verbs is the verb of each argument a format consumes, in argument order. A star width consumes an
// argument and counts as the verb '*'.
func verbs(format string) []rune {
	var found []rune
	inVerb := false
	for _, char := range format {
		switch {
		case !inVerb:
			inVerb = char == '%'
		case char == '%':
			inVerb = false
		case char == '*':
			found = append(found, '*')
		case strings.ContainsRune("+-# 0123456789.[]", char):
		default:
			found = append(found, char)
			inVerb = false
		}
	}
	return found
}

func isFloat(printed types.Type) bool {
	if printed == nil {
		return false
	}
	basic, isBasic := printed.Underlying().(*types.Basic)
	return isBasic && basic.Info()&types.IsFloat != 0
}
