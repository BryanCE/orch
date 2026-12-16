// Package floatverb holds one rule: no format call prints a float with %v or passes a float to
// fmt.Sprint. Go writes a large float as 1.073008e+06, so a process id or a count that the protocol
// carries as a number prints wrong. The calls that predate the gate live in floatverb-baseline.json,
// which only shrinks.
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
		Check:    gate.CheckFloatverb,
		Path:     baselinePath,
		Shape:    `"<file> <function>: %v of <expression>"`,
		Found:    found,
		Summary:  strconv.Itoa(len(found)) + " baseline calls left",
		PruneCmd: "go run ./tools/typed -prune",
	}, prune)
}

// floatsPrintedLoose is one finding for each shipped-code float printed with %v or passed to fmt.Sprint.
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
				for _, loose := range looseFloats(pkg.TypesInfo, function.Body) {
					key := name + " " + function.Name.Name + ": " + loose
					found = append(found, gate.Finding{Key: key, Message: key + "."})
				}
			}
		}
	}
	slices.SortFunc(found, func(a, b gate.Finding) int { return strings.Compare(a.Key, b.Key) })
	return slices.CompactFunc(found, func(a, b gate.Finding) bool { return a.Key == b.Key }), nil
}

// looseFloats names each float in body printed with %v or passed to fmt.Sprint and its kin.
func looseFloats(info *types.Info, body *ast.BlockStmt) []string {
	var loose []string
	ast.Inspect(body, func(node ast.Node) bool {
		if call, isCall := node.(*ast.CallExpr); isCall {
			loose = append(loose, looseInCall(info, call)...)
		}
		return true
	})
	return loose
}

// looseInCall names each float one fmt call prints loose.
func looseInCall(info *types.Info, call *ast.CallExpr) []string {
	var loose []string
	for _, printed := range printedFloats(info, call) {
		loose = append(loose, "a float passed to fmt.Sprint ("+types.ExprString(printed)+")")
	}
	format, arguments, isFormat := formatCall(info, call)
	if !isFormat {
		return loose
	}
	for _, each := range placedVerbs(format) {
		if each.verb == 'v' && each.argument < len(arguments) && isFloat(info.TypeOf(arguments[each.argument])) {
			loose = append(loose, "%v of "+types.ExprString(arguments[each.argument]))
		}
	}
	return loose
}

// printedFloats is each float argument to a fmt printing function without a format string.
func printedFloats(info *types.Info, call *ast.CallExpr) []ast.Expr {
	callee, isFmt := fmtCallee(info, call)
	if !isFmt {
		return nil
	}
	start := 0
	switch callee.Name() {
	case "Sprint", "Sprintln", "Print", "Println":
	case "Fprint", "Fprintln":
		start = 1
	default:
		return nil
	}
	var floats []ast.Expr
	for _, argument := range call.Args[min(start, len(call.Args)):] {
		if isFloat(info.TypeOf(argument)) {
			floats = append(floats, argument)
		}
	}
	return floats
}

// fmtCallee is the fmt function call calls, when it calls one.
func fmtCallee(info *types.Info, call *ast.CallExpr) (*types.Func, bool) {
	selector, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return nil, false
	}
	callee, isFunction := info.Uses[selector.Sel].(*types.Func)
	if !isFunction || callee.Pkg() == nil || callee.Pkg().Path() != "fmt" {
		return nil, false
	}
	return callee, true
}

// formatCall is the constant format of a call to a fmt format function, and the arguments after it.
func formatCall(info *types.Info, call *ast.CallExpr) (string, []ast.Expr, bool) {
	callee, isFmt := fmtCallee(info, call)
	if !isFmt {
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

// placed is one verb of a format and the index of the argument it prints.
type placed struct {
	argument int
	verb     rune
}

// placedVerbs is each verb of format with the argument it prints. A star width takes one argument, and
// an explicit index such as %[2]v names the argument. It stops at an index that is no number.
func placedVerbs(format string) []placed {
	var found []placed
	chars := []rune(format)
	next, inVerb := 0, false
	for at := 0; at < len(chars); at++ {
		char := chars[at]
		switch {
		case !inVerb:
			inVerb = char == '%'
		case char == '%':
			inVerb = false
		case char == '*':
			next++
		case char == '[':
			index, end, isIndex := explicitIndex(chars, at)
			if !isIndex {
				return found
			}
			next, at = index, end
		case strings.ContainsRune("+-# 0123456789.", char):
		default:
			found = append(found, placed{argument: next, verb: char})
			next++
			inVerb = false
		}
	}
	return found
}

// explicitIndex reads the [n] that opens at chars[open]: the argument index it names, counted from zero,
// and the position of its closing bracket.
func explicitIndex(chars []rune, open int) (index int, end int, isIndex bool) {
	end = open + 1
	for end < len(chars) && chars[end] != ']' {
		end++
	}
	if end == len(chars) {
		return 0, 0, false
	}
	number, err := strconv.Atoi(string(chars[open+1 : end]))
	if err != nil || number < 1 {
		return 0, 0, false
	}
	return number - 1, end, true
}

func isFloat(printed types.Type) bool {
	if printed == nil {
		return false
	}
	basic, isBasic := printed.Underlying().(*types.Basic)
	return isBasic && basic.Info()&types.IsFloat != 0
}
