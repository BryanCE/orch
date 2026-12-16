package gate

import "io"

// Pattern is how the code fixes one kind of finding: the pattern's name, the shape the code takes, and
// the shapes that lower the count and leave the problem.
type Pattern struct {
	Name   string
	Shape  string
	NotFix string
}

// Guard is one kind of finding. It is a Habit, a Linter or a Check, and each one names its Pattern.
type Guard interface {
	// Pattern is how the code fixes a finding of this guard, and false for a name that is no guard.
	Pattern() (Pattern, bool)
	sealed()
}

// Habit is one count of tools/habits.
type Habit string

const (
	HabitAny          Habit = "any"
	HabitAssert       Habit = "assert"
	HabitDeps         Habit = "deps"
	HabitDiscard      Habit = "discard"
	HabitForwarder    Habit = "forwarder"
	HabitGetter       Habit = "getter"
	HabitMembership   Habit = "membership"
	HabitNolint       Habit = "nolint"
	HabitPanic        Habit = "panic"
	HabitPointerField Habit = "pointer-field"
	HabitRecover      Habit = "recover"
	HabitReshape      Habit = "reshape"
	HabitStringID     Habit = "string-id"
)

// Linter is one ready-made linter of .golangci.yml, which tools/lint counts.
type Linter string

const (
	LinterCyclop           Linter = "cyclop"
	LinterDepguard         Linter = "depguard"
	LinterErrcheck         Linter = "errcheck"
	LinterExhaustive       Linter = "exhaustive"
	LinterForbidigo        Linter = "forbidigo"
	LinterForcetypeassert  Linter = "forcetypeassert"
	LinterGochecknoglobals Linter = "gochecknoglobals"
	LinterGochecksumtype   Linter = "gochecksumtype"
	LinterInterfacebloat   Linter = "interfacebloat"
	LinterIreturn          Linter = "ireturn"
	LinterTestpackage      Linter = "testpackage"
	LinterUnparam          Linter = "unparam"
	LinterUnused           Linter = "unused"
)

// Check is one check tool of this module that reports findings of one kind.
type Check string

const (
	CheckDupes     Check = "dupes"
	CheckExported  Check = "exported"
	CheckFloatverb Check = "floatverb"
	CheckLayers    Check = "layers"
	CheckNilfunc   Check = "nilfunc"
	CheckOneimpl   Check = "oneimpl"
	CheckSeams     Check = "seams"
	CheckSumswitch Check = "sumswitch"
	CheckTwins     Check = "twins"
	CheckUnitctx   Check = "unitctx"
)

func (Habit) sealed()  {}
func (Linter) sealed() {}
func (Check) sealed()  {}

// Pattern is how the code fixes a finding of the habit. A string that names no habit has none.
func (h Habit) Pattern() (Pattern, bool) {
	switch h {
	case HabitAny:
		return Pattern{
			Name:   "Parse at the boundary",
			Shape:  "The struct for one known shape. A sealed interface for a closed set. json.RawMessage, decoded one time at the boundary, for JSON not decoded yet. orchd.JsonValue for JSON the contract leaves open. A type parameter for a container.",
			NotFix: "interface{}, a type parameter that stands for one type, a raw value passed inward.",
		}, true
	case HabitAssert:
		return checkedVariant(), true
	case HabitDeps:
		return consumerInterface(), true
	case HabitForwarder:
		return Pattern{
			Name:   "Remove the middle man",
			Shape:  "Each caller calls the target function. Delete the forwarder.",
			NotFix: "a new name for the forwarder.",
		}, true
	case HabitGetter:
		return Pattern{
			Name:   "A table is data",
			Shape:  "A function with no parameter that only returns a table is a package variable with a new name. Give the line the shape it had before the edit.",
			NotFix: "a visitor over the table, a switch that restates the table.",
		}, true
	case HabitMembership:
		return Pattern{
			Name:   "The standard library owns membership",
			Shape:  "slices.Contains for a value, slices.ContainsFunc for a field or a test. A domain query keeps its name and returns one of them.",
			NotFix: "a range loop that returns true on a match and false after it, a helper that renames slices.Contains.",
		}, true
	case HabitNolint:
		return Pattern{
			Name:   "Fix the finding",
			Shape:  "Delete the nolint comment. Fix the line with the pattern its linter prints.",
			NotFix: "a nolint comment with a reason.",
		}, true
	case HabitDiscard, HabitPanic, HabitRecover:
		return errorValue(), true
	case HabitPointerField:
		return Pattern{
			Name:   "An optional is not a pointer",
			Shape:  "A new optional string, number or bool uses its zero value, or a small type that says the value is absent. A field that exists stays: go-port/todo.md chunk 3 decides its pattern.",
			NotFix: "a pointer to a string, a number or a bool.",
		}, true
	case HabitReshape:
		return Pattern{
			Name:   "Typed mapper",
			Shape:  "One function builds the target type field by field.",
			NotFix: "a marshal and unmarshal trip.",
		}, true
	case HabitStringID:
		return Pattern{
			Name:   "Named id",
			Shape:  "An id takes its named type from internal/types.",
			NotFix: "a hand-written copy of a generated type.",
		}, true
	}
	return Pattern{}, false
}

// Pattern is how the code fixes a finding of the linter.
func (l Linter) Pattern() (Pattern, bool) {
	switch l {
	case LinterCyclop:
		return Pattern{
			Name:   "One function, one thing",
			Shape:  "Split the function. Each part becomes a function that does one thing, with a name of two to four words. A switch over a closed set becomes a method on the type.",
			NotFix: "a table of closures, a flag parameter, the same branches moved into one helper.",
		}, true
	case LinterDepguard:
		return Pattern{
			Name:   "Standard library first",
			Shape:  "Use the standard library. The depguard list in .golangci.yml holds the libraries go-port/plan.md allows.",
			NotFix: "a new line in the allow list without Bryan's yes, a copy of the library's code.",
		}, true
	case LinterErrcheck, LinterForbidigo:
		return errorValue(), true
	case LinterExhaustive, LinterGochecksumtype:
		return exhaustiveMatch(), true
	case LinterForcetypeassert:
		return checkedVariant(), true
	case LinterGochecknoglobals:
		return Pattern{
			Name:   "Composition root",
			Shape:  "State that changes is a field of one owner struct. The root, internal/daemon/server/orchd, builds the owner one time and passes it to each function that needs it. A value that never changes is a const.",
			NotFix: "a setter, a package default, a function that returns the table, a visitor over a literal, a switch that restates a table. A table that nothing writes has no decided pattern: leave it.",
		}, true
	case LinterInterfacebloat, LinterIreturn:
		return consumerInterface(), true
	case LinterTestpackage:
		return Pattern{
			Name:  "Black-box test",
			Shape: "The test file says `package x_test` and uses the exported names of the package.",
		}, true
	case LinterUnparam, LinterUnused:
		return Pattern{
			Name:   "Dead code",
			Shape:  "Delete the code, or the parameter or result that is always the same, and change each caller.",
			NotFix: "`_` in place of the name, a use added to keep the code.",
		}, true
	default:
		return Pattern{}, false
	}
}

// Pattern is how the code fixes a finding of the check.
func (c Check) Pattern() (Pattern, bool) {
	switch c {
	case CheckDupes:
		return Pattern{
			Name:   "One owner",
			Shape:  "One function holds the code. Each other place calls it.",
			NotFix: "a changed token that hides the copy.",
		}, true
	case CheckExported:
		return Pattern{
			Name:   "Information hiding",
			Shape:  "A name is exported only when another package uses it. A test reaches an unexported name through the exported entry, or through the package's export_test.go.",
			NotFix: "a name exported for one test.",
		}, true
	case CheckFloatverb:
		return Pattern{
			Name:   "One number formatter",
			Shape:  "State the integer type in the schema, or format the number with the one number formatter.",
			NotFix: "%v or %g on a float64.",
		}, true
	case CheckLayers:
		return Pattern{
			Name:   "Dependency rule",
			Shape:  "Server code moves into orchd behind an RPC, or into shared when it does no I/O on an agent. database/sql and the SQLite driver are imported in internal/store only.",
			NotFix: "an exception in the check.",
		}, true
	case CheckNilfunc:
		return Pattern{
			Name:   "Required dependency",
			Shape:  "The parameter is required, and the callee has no nil check. A real case of nothing to do is one named no-op function in the callee's package.",
			NotFix: "`if f == nil`, a default inside the callee.",
		}, true
	case CheckOneimpl:
		return consumerInterface(), true
	case CheckSeams:
		return Pattern{
			Name:  "Machine facts at the root",
			Shape: "A command writes through the out it is given, and orchd reads the machine through the machine.Facts cmd/orchd builds. Nothing below the root reaches os.Stdout, os.Getenv or a package-level output.",
		}, true
	case CheckSumswitch:
		return exhaustiveMatch(), true
	case CheckTwins:
		return Pattern{
			Name:   "One declaration",
			Shape:  "`type X = orchd.Y` in internal/types. Delete the hand declaration and the code that converts between the two.",
			NotFix: "a converter, a wrapper, the same shape under a new name.",
		}, true
	case CheckUnitctx:
		return Pattern{
			Name:   "Unit of work",
			Shape:  "The store call takes the context that Store.Atomically hands to run, so the call joins the transaction.",
			NotFix: "context.Background(), a context from outside the unit.",
		}, true
	default:
		return Pattern{}, false
	}
}

func errorValue() Pattern {
	return Pattern{
		Name:   "Errors are values",
		Shape:  "The function returns error, wrapped with %w. Each caller acts on the error or returns it.",
		NotFix: "a blank discard of a result a caller can act on, recover, a log line in place of a return.",
	}
}

func exhaustiveMatch() Pattern {
	return Pattern{
		Name:   "Sum type, exhaustive match",
		Shape:  "A sealed interface with an unexported marker method, one struct for each variant, and one case for each variant or enum value.",
		NotFix: "a default that stands for a variant.",
	}
}

func checkedVariant() Pattern {
	return Pattern{
		Name:   "Sum type",
		Shape:  "A type switch over a sealed interface, with a case for each variant. At a boundary, the two-value form with an error return.",
		NotFix: "an assertion on a value the code built itself.",
	}
}

func consumerInterface() Pattern {
	return Pattern{
		Name:   "Accept interfaces, return structs",
		Shape:  "The package that uses a dependency declares a small interface for what it calls, or takes one function value. A constructor returns the concrete type. An interface stays when a second implementation exists.",
		NotFix: "a Deps struct, an interface with one implementation, an interface the implementing package declares for itself.",
	}
}

// Explain writes, after the findings of tool, how the code fixes a finding of guard. It reports whether
// the guard has a pattern: a guard with none fails its check.
func Explain(out io.Writer, tool string, guard Guard) bool {
	pattern, known := guard.Pattern()
	if !known {
		Say(out, "check:%s FAIL %v has no pattern in tools/gate/pattern.go. A guard lands with its pattern.\n", tool, guard)
		return false
	}
	Say(out, "check:%s FIX %v with %q: %s\n", tool, guard, pattern.Name, pattern.Shape)
	if pattern.NotFix != "" {
		Say(out, "check:%s NOT A FIX for %v: %s\n", tool, guard, pattern.NotFix)
	}
	return true
}
