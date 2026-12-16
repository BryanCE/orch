// Command habits counts, in each package, the habits the port carried over from TypeScript and that Go
// does without. Each count lives in habits-baseline.json, which only shrinks.
package main

import (
	"flag"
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
	name  gate.Habit
	count func(ast.Node) int
}

// habitCounts is how many times each habit shows in the package directories, keyed by directory.
type habitCounts map[string]map[gate.Habit]int

var habits = []habit{
	{gate.HabitAny, untypedValue},
	{gate.HabitAssert, typeAssertion},
	{gate.HabitDeps, depsStruct},
	{gate.HabitDiscard, blankDiscard},
	{gate.HabitForwarder, forwarder},
	{gate.HabitGetter, getter},
	{gate.HabitMembership, membershipLoops},
	{gate.HabitNolint, silencedLinters},
	{gate.HabitPanic, callTo("panic")},
	{gate.HabitPointerField, pointerFields},
	{gate.HabitRecover, callTo("recover")},
	{gate.HabitReshape, callTo("Reshape")},
	{gate.HabitStringID, stringIds},
}

func main() {
	path := flag.String("baseline", "habits-baseline.json", "the count of each habit per package that predates the gate")
	prune := flag.Bool("prune", false, "lower the baseline to the current counts, or create it")
	landing := flag.String("land", "", "write the first baseline lines of this habit, in the change that adds it")
	flag.Parse()
	if *landing != "" {
		os.Exit(land(".", *path, gate.Habit(*landing), os.Stdout))
	}
	os.Exit(check(".", *path, *prune, os.Stdout))
}

// check counts the module at root, writes the report to out, and returns the exit code.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	counts, err := counted(root, baselinePath)
	if err != nil {
		return gate.Fail(out, "habits", err)
	}
	return gate.RunCounts(out, counts, prune)
}

// land counts the module at root and writes the first baseline lines of habit.
func land(root string, baselinePath string, habit gate.Habit, out io.Writer) int {
	counts, err := counted(root, baselinePath)
	if err != nil {
		return gate.Fail(out, "habits", err)
	}
	return gate.LandCounts(out, counts, habit)
}

// counted is the count of each habit in the module at root, against the baseline at baselinePath.
func counted(root string, baselinePath string) (gate.Counts, error) {
	byPackage, err := countPackages(root)
	if err != nil {
		return gate.Counts{}, err
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	return gate.Counts{
		Tool:     "habits",
		Path:     baselinePath,
		Shape:    `"<dir> <habit> <count>"`,
		Found:    tallies(byPackage),
		Summary:  totals(byPackage),
		PruneCmd: "go run ./tools/habits -prune",
	}, nil
}

// countPackages is the count of each habit in each package directory under root.
func countPackages(root string) (habitCounts, error) {
	byPackage := habitCounts{}
	for _, dir := range scanned {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return fs.SkipAll
			}
			if err != nil || entry.IsDir() || !loader.HandWritten(path) {
				return err
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution|parser.ParseComments)
			if err != nil {
				return err
			}
			name, err := gate.File(root, filepath.Dir(path))
			if err != nil {
				return err
			}
			if byPackage[name] == nil {
				byPackage[name] = zeroCounts()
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

// zeroCounts is a count of zero for each habit of the table.
func zeroCounts() map[gate.Habit]int {
	counts := make(map[gate.Habit]int, len(habits))
	for _, each := range habits {
		counts[each.name] = 0
	}
	return counts
}

// countFile adds each habit's count in file to counts. A type parameter list is skipped: `any` there is
// a constraint, not a value with no type.
func countFile(file *ast.File, counts map[gate.Habit]int) {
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
	call, isCall := soleCall(function.Body.List[0])
	if !isCall {
		return 0
	}
	arguments, allPlain := plainArguments(call)
	if !allPlain || !slices.Equal(arguments, passedOn(call, parameterNames(function.Type.Params))) {
		return 0
	}
	return 1
}

// getter counts a plain function with no parameters whose whole body returns one expression: a table or
// value hidden behind a call. A constructor, which returns the address of a new value, does not count.
func getter(node ast.Node) int {
	function, ok := node.(*ast.FuncDecl)
	if !ok || function.Recv != nil || function.Body == nil || len(function.Body.List) != 1 {
		return 0
	}
	if function.Type.TypeParams != nil || len(function.Type.Params.List) > 0 {
		return 0
	}
	returned, isReturn := function.Body.List[0].(*ast.ReturnStmt)
	if !isReturn || len(returned.Results) != 1 {
		return 0
	}
	if address, isUnary := returned.Results[0].(*ast.UnaryExpr); isUnary && address.Op == token.AND {
		return 0
	}
	return 1
}

// membershipLoops counts each range loop whose whole body is `if <match> { return true }` and that a
// `return false` follows: a hand-written slices.Contains or slices.ContainsFunc.
func membershipLoops(node ast.Node) int {
	block, ok := node.(*ast.BlockStmt)
	if !ok {
		return 0
	}
	loops := 0
	for i := 0; i+1 < len(block.List); i++ {
		if loop, isRange := block.List[i].(*ast.RangeStmt); isRange && returnsTrueOnMatch(loop.Body) && returnsBool(block.List[i+1], "false") {
			loops++
		}
	}
	return loops
}

// returnsTrueOnMatch reports whether a loop body is one if, with no else, whose whole body is `return true`.
func returnsTrueOnMatch(body *ast.BlockStmt) bool {
	if len(body.List) != 1 {
		return false
	}
	match, isIf := body.List[0].(*ast.IfStmt)
	return isIf && match.Init == nil && match.Else == nil && len(match.Body.List) == 1 && returnsBool(match.Body.List[0], "true")
}

// returnsBool reports whether a statement is `return true` or `return false`, as name says.
func returnsBool(statement ast.Stmt, name string) bool {
	returned, isReturn := statement.(*ast.ReturnStmt)
	if !isReturn || len(returned.Results) != 1 {
		return false
	}
	literal, isName := returned.Results[0].(*ast.Ident)
	return isName && literal.Name == name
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
func soleCall(statement ast.Stmt) (*ast.CallExpr, bool) {
	switch typed := statement.(type) {
	case *ast.ReturnStmt:
		if len(typed.Results) == 1 {
			call, isCall := typed.Results[0].(*ast.CallExpr)
			return call, isCall
		}
	case *ast.ExprStmt:
		call, isCall := typed.X.(*ast.CallExpr)
		return call, isCall
	}
	return nil, false
}

// plainArguments is the name of each argument of call, and whether every argument is a plain name.
func plainArguments(call *ast.CallExpr) ([]string, bool) {
	names := make([]string, 0, len(call.Args))
	for _, argument := range call.Args {
		plain, isName := argument.(*ast.Ident)
		if !isName {
			return nil, false
		}
		names = append(names, plain.Name)
	}
	return names, true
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
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			return 0
		}
		if callee, named := calleeName(call.Fun); named && callee == name {
			return 1
		}
		return 0
	}
}

// calleeName is the name a call names its function by. A call of a function value has none.
func calleeName(callee ast.Expr) (string, bool) {
	switch typed := callee.(type) {
	case *ast.Ident:
		return typed.Name, true
	case *ast.SelectorExpr:
		return typed.Sel.Name, true
	case *ast.IndexExpr:
		return calleeName(typed.X)
	case *ast.IndexListExpr:
		return calleeName(typed.X)
	}
	return "", false
}

// blankDiscard is an assignment that gives each result of a call to the blank name: `_ = f()`.
func blankDiscard(node ast.Node) int {
	assigned, isAssign := node.(*ast.AssignStmt)
	if !isAssign || len(assigned.Rhs) != 1 {
		return 0
	}
	if _, isCall := assigned.Rhs[0].(*ast.CallExpr); !isCall {
		return 0
	}
	for _, target := range assigned.Lhs {
		if name, isName := target.(*ast.Ident); !isName || name.Name != "_" {
			return 0
		}
	}
	return 1
}

// silencedLinters counts the comments of a file that tell the linter program to skip a finding:
// `//nolint`, alone or with a linter list.
func silencedLinters(node ast.Node) int {
	file, isFile := node.(*ast.File)
	if !isFile {
		return 0
	}
	count := 0
	for _, group := range file.Comments {
		for _, comment := range group.List {
			directive, isDirective := strings.CutPrefix(strings.TrimLeft(strings.TrimPrefix(comment.Text, "//"), " \t"), "nolint")
			if isDirective && (directive == "" || strings.ContainsAny(directive[:1], ": \t")) {
				count++
			}
		}
	}
	return count
}

// tallies is each count above zero, keyed "<dir> <habit>", with the habit as its guard.
func tallies(byPackage habitCounts) []gate.Counted {
	found := []gate.Counted{}
	for dir, counts := range byPackage {
		for name, count := range counts {
			if count > 0 {
				found = append(found, gate.Counted{Tally: gate.Tally{Key: dir + " " + string(name), Count: count}, Guard: name})
			}
		}
	}
	return found
}

// totals is the module's count of each habit, as "any 565, assert 310".
func totals(byPackage habitCounts) string {
	parts := make([]string, len(habits))
	for i, each := range habits {
		sum := 0
		for _, counts := range byPackage {
			sum += counts[each.name]
		}
		parts[i] = string(each.name) + " " + strconv.Itoa(sum)
	}
	return strings.Join(parts, ", ")
}
