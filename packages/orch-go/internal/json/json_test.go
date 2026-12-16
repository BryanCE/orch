package json_test

import (
	"encoding/json"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestJSONParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/json.ts") {
		switch call.Fn {
		case "stringify":
			got, err := orchjson.Stringify(parity.Arg[any](t, call, 0), false)
			if err != nil {
				t.Fatalf("stringify: %v", err)
			}
			parity.Same(t, call, got)
		case "valueAtPath":
			var root orchd.JsonValue
			if err := json.Unmarshal(call.Args[0], &root); err != nil {
				t.Fatal(err)
			}
			value, ok := orchjson.ValueAt(root, orchjson.Key("nested"), orchjson.Index(1))
			if !ok {
				t.Fatal("value at path is absent")
			}
			parity.Same(t, call, value)
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}

func TestStringifyKeepsLineSeparatorsAsJSONStringifyDoes(t *testing.T) {
	if got, err := orchjson.Stringify("a b ", false); err != nil || got != "\"a b \"" {
		t.Fatalf("Stringify(U+2028, U+2029) = %q, %v", got, err)
	}
	if got, err := orchjson.Stringify("\\u2028", false); err != nil || got != `"\\u2028"` {
		t.Fatalf("Stringify of a backslash then u2028 = %q, %v", got, err)
	}
}

func TestStringifyMatchesJSONStringify(t *testing.T) {
	value := map[string]any{"a": []any{}, "b": map[string]any{}, "c": "<&>"}
	if got, err := orchjson.Stringify(value, true); err != nil || got != "{\n  \"a\": [],\n  \"b\": {},\n  \"c\": \"<&>\"\n}" {
		t.Fatalf("Stringify(indent) = %q, %v", got, err)
	}
	if got, err := orchjson.Stringify(value, false); err != nil || got != `{"a":[],"b":{},"c":"<&>"}` {
		t.Fatalf("Stringify = %q, %v", got, err)
	}
	if got := orchjson.Text(func() {}, false); got != "null" {
		t.Fatalf("Text(func) = %q, want null", got)
	}
	if got := orchjson.TextIndent(map[string]any{"a": 1}, "  "); got != "{\n    \"a\": 1\n  }" {
		t.Fatalf("TextIndent = %q", got)
	}
}
