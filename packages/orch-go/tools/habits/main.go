// Command habits counts, in each package, the habits the port carried over from TypeScript and that Go
// does without. Each count lives in habits-baseline.json, which only shrinks.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// scanned are the directories whose hand-written Go files the counts cover.
var scanned = []string{"cmd", "internal"}

// habit is one habit and how many times a syntax node shows it.
type habit struct {
	name  string
	count func(ast.Node) int
}

var habits = []habit{
	{"any", untypedValue},
	{"assert", typeAssertion},
	{"deps", depsStruct},
	{"forwarder", forwarder},
	{"panic", callTo("panic")},
	{"pointer-field", pointerFields},
	{"recover", callTo("recover")},
	{"reshape", callTo("Reshape")},
	{"string-id", stringIds},
}

func main() {
	path := flag.String("baseline", "habits-baseline.json", "the count of each habit per package that predates the gate")
	prune := flag.Bool("prune", false, "lower the baseline to the current counts, or create it")
	flag.Parse()
	os.Exit(check(".", *path, *prune, os.Stdout))
}

// check counts the module at root, writes the report to out, and returns the exit code.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	byPackage, err := countPackages(root)
	if err != nil {
		fmt.Fprintf(out, "check:habits FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	return gate.RunCounts(out, gate.Counts{
		Tool:     "habits",
		Path:     baselinePath,
		Shape:    `"<dir> <habit> <count>"`,
		Lines:    countLines(byPackage),
		Summary:  totals(byPackage),
		Rose:     "State the type, return the error, or pass the one thing the function needs.",
		PruneCmd: "go run ./tools/habits -prune",
	}, prune)
}

// countPackages is the count of each habit in each package directory under root.
func countPackages(root string) (map[string]map[string]int, error) {
	byPackage := map[string]map[string]int{}
	for _, dir := range scanned {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return fs.SkipAll
			}
			if err != nil || entry.IsDir() || !loader.HandWritten(path) {
				return err
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			name, err := gate.File(root, filepath.Dir(path))
			if err != nil {
				return err
			}
			if byPackage[name] == nil {
				byPackage[name] = map[string]int{}
			}
			countFile(parsed, byPackage[name])
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return byPackage, nil
}

// countFile adds each habit's count in file to counts. A type parameter list is skipped: `any` there is
// a constraint, not a value with no type.
func countFile(file *ast.File, counts map[string]int) {
	constraints := map[*ast.FieldList]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncType:
			constraints[typed.TypeParams] = true
		case *ast.TypeSpec:
			constraints[typed.TypeParams] = true
		case *ast.FieldList:
			if constraints[typed] {
				return false
			}
		}
		for _, each := range habits {
			counts[each.name] += each.count(node)
		}
		return true
	})
}

func untypedValue(node ast.Node) int {
	switch typed := node.(type) {
	case *ast.Ident:
		if typed.Name == "any" {
			return 1
		}
	case *ast.InterfaceType:
		if typed.Methods == nil || len(typed.Methods.List) == 0 {
			return 1
		}
	}
	return 0
}

// typeAssertion counts x.(T). The x.(type) of a type switch has no T and does not count.
func typeAssertion(node ast.Node) int {
	if assertion, ok := node.(*ast.TypeAssertExpr); ok && assertion.Type != nil {
		return 1
	}
	return 0
}

func depsStruct(node ast.Node) int {
	spec, ok := node.(*ast.TypeSpec)
	if !ok || !strings.HasSuffix(spec.Name.Name, "Deps") {
		return 0
	}
	if _, isStruct := spec.Type.(*ast.StructType); isStruct {
		return 1
	}
	return 0
}

// basics are the types a struct field holds by value in Go; a pointer to one is an optional carried over
// from a TypeScript `T | null`.
var basics = []string{"bool", "float64", "int", "int64", "string"}

func pointerFields(node ast.Node) int {
	structure, ok := node.(*ast.StructType)
	if !ok {
		return 0
	}
	fields := 0
	for _, field := range structure.Fields.List {
		pointer, isPointer := field.Type.(*ast.StarExpr)
		if !isPointer {
			continue
		}
		if target, isName := pointer.X.(*ast.Ident); isName && slices.Contains(basics, target.Name) {
			fields += max(1, len(field.Names))
		}
	}
	return fields
}

// forwarder counts a plain function whose whole body is one call that passes its own parameters, in
// their order. A method does not count: it can exist to meet an interface.
func forwarder(node ast.Node) int {
	function, ok := node.(*ast.FuncDecl)
	if !ok || function.Recv != nil || function.Body == nil || len(function.Body.List) != 1 {
		return 0
	}
	call := soleCall(function.Body.List[0])
	if call == nil || !slices.Equal(argumentNames(call), passedOn(call, parameterNames(function.Type.Params))) {
		return 0
	}
	return 1
}

// passedOn is the parameters a forwarder passes as arguments: all of them, or all but the first when the
// call is a method of the first.
func passedOn(call *ast.CallExpr, parameters []string) []string {
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(parameters) == 0 {
		return parameters
	}
	if owner, isName := method.X.(*ast.Ident); isName && owner.Name == parameters[0] {
		return parameters[1:]
	}
	return parameters
}

// soleCall is the call a statement returns or runs, when the statement is that call and nothing else.
func soleCall(statement ast.Stmt) *ast.CallExpr {
	var called ast.Expr
	switch typed := statement.(type) {
	case *ast.ReturnStmt:
		if len(typed.Results) == 1 {
			called = typed.Results[0]
		}
	case *ast.ExprStmt:
		called = typed.X
	}
	call, _ := called.(*ast.CallExpr)
	return call
}

// argumentNames is the name of each argument of call, or one empty name for an argument that is not a
// plain name.
func argumentNames(call *ast.CallExpr) []string {
	names := []string{}
	for _, argument := range call.Args {
		name := ""
		if plain, ok := argument.(*ast.Ident); ok {
			name = plain.Name
		}
		names = append(names, name)
	}
	return names
}

func parameterNames(parameters *ast.FieldList) []string {
	names := []string{}
	for _, field := range parameters.List {
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
	}
	return names
}

// stringIds counts each struct field and parameter whose name says it is an id and whose type is a plain
// string: one id can then go where another belongs.
func stringIds(node ast.Node) int {
	list, ok := node.(*ast.FieldList)
	if !ok {
		return 0
	}
	ids := 0
	for _, field := range list.List {
		if !isPlainString(field.Type) {
			continue
		}
		for _, name := range field.Names {
			if strings.HasSuffix(name.Name, "Id") || strings.HasSuffix(name.Name, "ID") {
				ids++
			}
		}
	}
	return ids
}

func isPlainString(fieldType ast.Expr) bool {
	if pointer, ok := fieldType.(*ast.StarExpr); ok {
		fieldType = pointer.X
	}
	name, ok := fieldType.(*ast.Ident)
	return ok && name.Name == "string"
}

// callTo counts the calls of the function called name, plain, qualified or with type arguments.
func callTo(name string) func(ast.Node) int {
	return func(node ast.Node) int {
		if call, ok := node.(*ast.CallExpr); ok && calleeName(call.Fun) == name {
			return 1
		}
		return 0
	}
}

func calleeName(callee ast.Expr) string {
	switch typed := callee.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.SelectorExpr:
		return typed.Sel.Name
	case *ast.IndexExpr:
		return calleeName(typed.X)
	case *ast.IndexListExpr:
		return calleeName(typed.X)
	}
	return ""
}

// countLines is each count above zero as a "<dir> <habit> <count>" line, sorted.
func countLines(byPackage map[string]map[string]int) []string {
	lines := []string{}
	for dir, counts := range byPackage {
		for name, count := range counts {
			if count > 0 {
				lines = append(lines, dir+" "+name+" "+strconv.Itoa(count))
			}
		}
	}
	slices.Sort(lines)
	return lines
}

// totals is the module's count of each habit, as "any 565, assert 310".
func totals(byPackage map[string]map[string]int) string {
	parts := make([]string, len(habits))
	for i, each := range habits {
		sum := 0
		for _, counts := range byPackage {
			sum += counts[each.name]
		}
		parts[i] = each.name + " " + strconv.Itoa(sum)
	}
	return strings.Join(parts, ", ")
}
