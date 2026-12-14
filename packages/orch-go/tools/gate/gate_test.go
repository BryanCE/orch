package gate_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
)

// declaredGuards is each guard constant that pattern.go declares, read from the source so that a new
// constant is in the list without an edit here.
func declaredGuards(t *testing.T) []gate.Guard {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "pattern.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	guards := []gate.Guard{}
	ast.Inspect(file, func(node ast.Node) bool {
		constant, isValue := node.(*ast.ValueSpec)
		if !isValue || len(constant.Values) != 1 {
			return true
		}
		kind, isNamed := constant.Type.(*ast.Ident)
		literal, isLiteral := constant.Values[0].(*ast.BasicLit)
		if !isNamed || !isLiteral {
			return true
		}
		name, err := strconv.Unquote(literal.Value)
		if err != nil {
			t.Fatal(err)
		}
		switch kind.Name {
		case "Habit":
			guards = append(guards, gate.Habit(name))
		case "Linter":
			guards = append(guards, gate.Linter(name))
		case "Check":
			guards = append(guards, gate.Check(name))
		}
		return true
	})
	return guards
}

func TestEveryGuardHasItsPattern(t *testing.T) {
	guards := declaredGuards(t)
	if len(guards) < 35 {
		t.Fatalf("read %d guards from pattern.go, want each declared one", len(guards))
	}
	for _, guard := range guards {
		pattern, known := guard.Pattern()
		if !known || pattern.Name == "" || pattern.Shape == "" {
			t.Errorf("%v has no pattern: %+v", guard, pattern)
		}
	}
}

func TestANewFindingPrintsThePatternThatFixesIt(t *testing.T) {
	var out bytes.Buffer
	code := gate.Run(&out, gate.Report{
		Check:    gate.CheckNilfunc,
		Path:     filepath.Join(t.TempDir(), "baseline.json"),
		Found:    []gate.Finding{{Key: "a.go -> run(hook)", Message: "a.go -> run(hook): nil for a function value"}},
		PruneCmd: "prune",
	}, false)
	printed := out.String()
	if code != 1 || !strings.Contains(printed, `check:nilfunc FIX nilfunc with "Required dependency": `) || !strings.Contains(printed, "check:nilfunc NOT A FIX for nilfunc: ") {
		t.Fatalf("exit %d:\n%s", code, printed)
	}
}

func counted(key string, count int, guard gate.Guard) gate.Counted {
	return gate.Counted{Tally: gate.Tally{Key: key, Count: count}, Guard: guard}
}

func TestACountThatRosePrintsThePatternOfItsGuardOneTime(t *testing.T) {
	var out bytes.Buffer
	code := gate.RunCounts(&out, gate.Counts{
		Tool: "habits",
		Path: filepath.Join(t.TempDir(), "baseline.json"),
		Found: []gate.Counted{
			counted("internal/a any", 2, gate.HabitAny),
			counted("internal/b any", 1, gate.HabitAny),
			counted("internal/a panic", 1, gate.HabitPanic),
		},
		PruneCmd: "prune",
	}, false)
	printed := out.String()
	if code != 1 || strings.Count(printed, `check:habits FIX any with "Parse at the boundary": `) != 1 || strings.Count(printed, `check:habits FIX panic with "Errors are values": `) != 1 {
		t.Fatalf("exit %d:\n%s", code, printed)
	}
}

func TestAGuardWithNoPatternFailsItsCheck(t *testing.T) {
	path := filepath.Join(t.TempDir(), "baseline.json")
	for _, prune := range []bool{false, true} {
		var out bytes.Buffer
		code := gate.RunCounts(&out, gate.Counts{Tool: "lint", Path: path, Found: []gate.Counted{counted("internal/a nolintlint", 1, gate.Linter("nolintlint"))}, PruneCmd: "prune"}, prune)
		if printed := out.String(); code != 1 || !strings.Contains(printed, "check:lint FAIL nolintlint has no pattern in tools/gate/pattern.go") {
			t.Fatalf("prune %v, exit %d:\n%s", prune, code, printed)
		}
	}
	var out bytes.Buffer
	if code := gate.Run(&out, gate.Report{Check: gate.Check("made-up"), Path: path, PruneCmd: "prune"}, false); code != 1 || !strings.Contains(out.String(), "check:made-up FAIL made-up has no pattern") {
		t.Fatalf("exit %d:\n%s", code, out.String())
	}
}

func TestAGuardLandsOneTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "baseline.json")
	report := gate.Counts{Tool: "habits", Path: path, Found: []gate.Counted{counted("internal/a any", 2, gate.HabitAny)}, PruneCmd: "prune"}
	var out bytes.Buffer
	if code := gate.RunCounts(&out, report, true); code != 0 {
		t.Fatalf("the first prune writes the baseline: %d %s", code, out.String())
	}
	report.Found = append(report.Found, counted("internal/a discard 3", 3, gate.HabitDiscard), counted("internal/b discard 1", 1, gate.HabitDiscard))
	out.Reset()
	if code := gate.RunCounts(&out, report, false); code != 1 {
		t.Fatalf("a guard that did not land fails: %d %s", code, out.String())
	}
	out.Reset()
	if code := gate.LandCounts(&out, report, gate.HabitDiscard); code != 0 || !strings.Contains(out.String(), "check:habits landed discard: 2 lines") {
		t.Fatalf("the guard lands: %d %s", code, out.String())
	}
	out.Reset()
	if code := gate.RunCounts(&out, report, false); code != 0 {
		t.Fatalf("the landed guard passes: %d %s", code, out.String())
	}
	out.Reset()
	if code := gate.LandCounts(&out, report, gate.HabitDiscard); code != 1 || !strings.Contains(out.String(), "A guard lands one time.") {
		t.Fatalf("a second landing is refused: %d %s", code, out.String())
	}
	out.Reset()
	if code := gate.LandCounts(&out, report, gate.HabitAny); code != 1 {
		t.Fatalf("a guard with baseline lines never lands again: %d %s", code, out.String())
	}
}
