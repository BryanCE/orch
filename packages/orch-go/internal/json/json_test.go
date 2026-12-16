package json_test

import (
	"testing"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
)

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
