package util

import (
	"encoding/json"
	"os"
	"regexp"
	"runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/util.ts") {
		switch call.Fn {
		case "shellQuote":
			parity.Same(t, call, ShellQuote(parity.Arg[string](t, call, 0)))
		case "shellLine":
			parity.Same(t, call, ShellLine(parity.Arg[[]string](t, call, 0)))
		case "collapse":
			parity.Same(t, call, Collapse(parity.Arg[string](t, call, 0)))
		case "errorMessage":
			parity.Same(t, call, ErrorMessage(parity.Arg[any](t, call, 0)))
		case "errnoCode":
			var value map[string]any
			if err := json.Unmarshal(call.Args[0], &value); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, value["code"])
		case "valueAtPath":
			var root any
			if err := json.Unmarshal(call.Args[0], &root); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, ValueAtPath(root, []any{"nested", 1}))
		case "isUnknownArray":
			parity.Same(t, call, IsUnknownArray(parity.Arg[[]any](t, call, 0)))
		case "isRecord":
			parity.Same(t, call, IsRecord(parity.Arg[map[string]any](t, call, 0)))
		case "definedEnv":
			var values map[string]*string
			if err := json.Unmarshal(call.Args[0], &values); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, DefinedEnv(values))
		case "optionalString":
			parity.Same(t, call, OptionalString(parity.Arg[any](t, call, 0)))
		case "countOf":
			parity.Same(t, call, CountOf(parity.Arg[float64](t, call, 0), parity.Arg[string](t, call, 1)))
		case "binaryPath":
			getenv := func(key string) string { return os.Getenv(key) }
			parity.Same(t, call, BinaryPath(getenv, parity.Arg[string](t, call, 0), runtime.GOOS))
		case "sessionFilePath":
			parity.Same(t, call, SessionFilePath(parity.Arg[any](t, call, 0)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

func TestRandomUUIDIsAFreshVersion4UUID(t *testing.T) {
	version4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first, second := RandomUUID(), RandomUUID()
	if !version4.MatchString(first) || !version4.MatchString(second) {
		t.Fatalf("RandomUUID() = %q, %q; want version 4 UUIDs", first, second)
	}
	if first == second {
		t.Fatalf("RandomUUID() gave %q twice", first)
	}
}
