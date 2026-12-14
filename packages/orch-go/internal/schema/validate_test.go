package schema

import (
	"math"
	"testing"
)

// document is a small protocol document that has one node of each kind the validator reads.
const document = `{
  "components": {"schemas": {
    "Name": {"type": "string", "minLength": 1},
    "Count": {"type": "integer", "exclusiveMinimum": 0, "maximum": 9007199254740991},
    "Lane": {"type": "string", "pattern": "^\\S(?:.*\\S)?$"},
    "Strict": {"type": "object", "properties": {"name": {"$ref": "#/components/schemas/Name"}, "count": {"$ref": "#/components/schemas/Count"}, "note": {"type": ["string", "null"]}}, "required": ["name"], "additionalProperties": false},
    "Loose": {"type": "object", "properties": {"text": {"type": "string", "x-orch-check": "non-blank"}, "detail": {"type": "string", "x-orch-check": "empty-is-absent"}}, "required": ["text"]},
    "Stop": {"oneOf": [
      {"type": "object", "properties": {"kind": {"type": "string", "const": "rounds"}, "rounds": {"type": "integer", "exclusiveMinimum": 0, "maximum": 9007199254740991}}, "required": ["kind", "rounds"]},
      {"type": "object", "properties": {"kind": {"type": "string", "const": "score"}}, "required": ["kind"]}]},
    "Pair": {"type": "array", "prefixItems": [{"type": "string"}, {"type": "string"}], "items": false, "minItems": 2, "maxItems": 2},
    "ByHarness": {"type": "object", "propertyNames": {"type": "string", "enum": ["pi", "claude"]}, "additionalProperties": {"type": "string"}},
    "Command": {"anyOf": [{"type": "string", "minLength": 1}, {"type": "array", "items": {"type": "string"}}]},
    "HostId": {"type": "string", "minLength": 1, "x-orch-check": "host-id"},
    "Titled": {"type": "string", "pattern": "^[a-z]+$", "x-orch-pattern-message": "a title is lowercase letters"},
    "Reported": {"type": "object", "properties": {"input": {"type": "number", "x-orch-nonoptional": true}}, "required": ["input"]}
  }},
  "x-orch-methods": {
    "ping": {"params": {"type": "null"}, "result": {"type": "object", "properties": {"ok": {"type": "boolean", "const": true}}, "required": ["ok"]}},
    "say": {"params": {"$ref": "#/components/schemas/Loose"}, "result": {"type": "null"}},
    "list": {"params": {"$ref": "#/components/schemas/Loose"}, "result": {"type": "null"}, "paramsOptional": true}
  },
  "x-orch-checks": [{"name": "non-blank", "message": "must not be blank"}, {"name": "empty-is-absent"}, {"name": "host-id", "message": "must be a host id"}]
}`

func load(t *testing.T) *Document {
	t.Helper()
	loaded, err := Load([]byte(document))
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

// message is the error text for a value against a component, or "" when the value passes.
func message(t *testing.T, loaded *Document, component, value string) string {
	t.Helper()
	decoded, err := Decode([]byte(value))
	if err != nil {
		t.Fatal(err)
	}
	issues := loaded.Validate(loaded.Schema(component), decoded)
	if len(issues) == 0 {
		return ""
	}
	return Message(issues)
}

func TestIssuesPrintAsZodPrintsThem(t *testing.T) {
	loaded := load(t)
	cases := []struct {
		name      string
		component string
		value     string
		want      string
	}{
		// $ZodString's parse pushes {expected, code}; finalizeIssue appends path and message.
		{"a number for a string", "Name", `7`, "[\n  {\n    \"expected\": \"string\",\n    \"code\": \"invalid_type\",\n    \"path\": [],\n    \"message\": \"Invalid input: expected string, received number\"\n  }\n]"},
		// $ZodCheckMinLength pushes {origin, code, minimum, inclusive}.
		{"an empty string under a minimum length", "Name", `""`, "[\n  {\n    \"origin\": \"string\",\n    \"code\": \"too_small\",\n    \"minimum\": 1,\n    \"inclusive\": true,\n    \"path\": [],\n    \"message\": \"Too small: expected string to have >=1 characters\"\n  }\n]"},
		// The length check runs on anything with a length, so an array gets both issues.
		{"an empty array for a string with a minimum length", "Name", `[]`, "[\n  {\n    \"expected\": \"string\",\n    \"code\": \"invalid_type\",\n    \"path\": [],\n    \"message\": \"Invalid input: expected string, received array\"\n  },\n  {\n    \"origin\": \"array\",\n    \"code\": \"too_small\",\n    \"minimum\": 1,\n    \"inclusive\": true,\n    \"path\": [],\n    \"message\": \"Too small: expected array to have >=1 items\"\n  }\n]"},
		// $ZodCheckNumberFormat pushes {expected, format, code} and stops the checks after it.
		{"a fraction for an integer", "Count", `1.5`, "[\n  {\n    \"expected\": \"int\",\n    \"format\": \"safeint\",\n    \"code\": \"invalid_type\",\n    \"path\": [],\n    \"message\": \"Invalid input: expected int, received number\"\n  }\n]"},
		// $ZodCheckGreaterThan pushes {origin, code, minimum, inclusive}.
		{"zero for a positive integer", "Count", `0`, "[\n  {\n    \"origin\": \"number\",\n    \"code\": \"too_small\",\n    \"minimum\": 0,\n    \"inclusive\": false,\n    \"path\": [],\n    \"message\": \"Too small: expected number to be >0\"\n  }\n]"},
		// $ZodCheckRegex pushes {origin, code, format, pattern}.
		{"a string its pattern refuses", "Lane", `" a"`, "[\n  {\n    \"origin\": \"string\",\n    \"code\": \"invalid_format\",\n    \"format\": \"regex\",\n    \"pattern\": \"/^\\\\S(?:.*\\\\S)?$/\",\n    \"path\": [],\n    \"message\": \"Invalid string: must match pattern /^\\\\S(?:.*\\\\S)?$/\"\n  }\n]"},
		// $ZodObject runs each property in shape order, then handleCatchall names the unknown keys.
		{"a strict object with a missing key and an unknown one", "Strict", `{"zz": 1, "count": "x"}`, "[\n  {\n    \"expected\": \"string\",\n    \"code\": \"invalid_type\",\n    \"path\": [\n      \"name\"\n    ],\n    \"message\": \"Invalid input: expected string, received undefined\"\n  },\n  {\n    \"expected\": \"number\",\n    \"code\": \"invalid_type\",\n    \"path\": [\n      \"count\"\n    ],\n    \"message\": \"Invalid input: expected number, received string\"\n  },\n  {\n    \"code\": \"unrecognized_keys\",\n    \"keys\": [\n      \"zz\"\n    ],\n    \"path\": [],\n    \"message\": \"Unrecognized key: \\\"zz\\\"\"\n  }\n]"},
		// A refinement raises {code: "custom"} with the refinement's own message.
		{"a blank string under the non-blank check", "Loose", `{"text": "  "}`, "[\n  {\n    \"code\": \"custom\",\n    \"path\": [\n      \"text\"\n    ],\n    \"message\": \"must not be blank\"\n  }\n]"},
		// $ZodDiscriminatedUnion pushes {code, errors, note, discriminator, options} at path [discriminator].
		{"an unknown discriminator", "Stop", `{"kind": "never"}`, "[\n  {\n    \"code\": \"invalid_union\",\n    \"errors\": [],\n    \"note\": \"No matching discriminator\",\n    \"discriminator\": \"kind\",\n    \"options\": [\n      \"rounds\",\n      \"score\"\n    ],\n    \"path\": [\n      \"kind\"\n    ],\n    \"message\": \"Invalid discriminator value. Expected 'rounds' | 'score'\"\n  }\n]"},
		// $ZodDiscriminatedUnion pushes {code, expected} for a value that is not an object.
		{"a string for a discriminated union", "Stop", `"x"`, "[\n  {\n    \"code\": \"invalid_type\",\n    \"expected\": \"object\",\n    \"path\": [],\n    \"message\": \"Invalid input: expected object, received string\"\n  }\n]"},
		// $ZodTuple pushes {code, minimum, inclusive, origin} and stops.
		{"a short tuple", "Pair", `["a"]`, "[\n  {\n    \"code\": \"too_small\",\n    \"minimum\": 2,\n    \"inclusive\": true,\n    \"origin\": \"array\",\n    \"path\": [],\n    \"message\": \"Too small: expected array to have >=2 items\"\n  }\n]"},
		// $ZodRecord names a key its enum key schema refuses as unrecognized.
		{"a record key outside its enum", "ByHarness", `{"pi": "a", "zed": "b"}`, "[\n  {\n    \"code\": \"unrecognized_keys\",\n    \"keys\": [\n      \"zed\"\n    ],\n    \"path\": [],\n    \"message\": \"Unrecognized key: \\\"zed\\\"\"\n  }\n]"},
		// handleUnionResults reports every option's issues when no option is close.
		{"a value no union option takes", "Command", `7`, "[\n  {\n    \"code\": \"invalid_union\",\n    \"errors\": [\n      [\n        {\n          \"expected\": \"string\",\n          \"code\": \"invalid_type\",\n          \"path\": [],\n          \"message\": \"Invalid input: expected string, received number\"\n        }\n      ],\n      [\n        {\n          \"expected\": \"array\",\n          \"code\": \"invalid_type\",\n          \"path\": [],\n          \"message\": \"Invalid input: expected array, received number\"\n        }\n      ]\n    ],\n    \"path\": [],\n    \"message\": \"Invalid input\"\n  }\n]"},
		// handleUnionResults returns the one option that failed only on a check that does not stop a parse.
		{"a union option that fails only its length check", "Command", `""`, "[\n  {\n    \"origin\": \"string\",\n    \"code\": \"too_small\",\n    \"minimum\": 1,\n    \"inclusive\": true,\n    \"path\": [],\n    \"message\": \"Too small: expected string to have >=1 characters\"\n  }\n]"},
		// z.custom raises {code: "custom"} with its own message, for any value its predicate refuses.
		{"a number for a host id", "HostId", `7`, "[\n  {\n    \"code\": \"custom\",\n    \"path\": [],\n    \"message\": \"must be a host id\"\n  }\n]"},
		// A regex given its own message reports that message in place of zod's.
		{"a string its pattern refuses with the pattern's own message", "Titled", `"A"`, "[\n  {\n    \"origin\": \"string\",\n    \"code\": \"invalid_format\",\n    \"format\": \"regex\",\n    \"pattern\": \"/^[a-z]+$/\",\n    \"path\": [],\n    \"message\": \"a title is lowercase letters\"\n  }\n]"},
		// $ZodNonOptional pushes {code, expected} for a .required() key that was left out.
		{"a required key over an optional schema left out", "Reported", `{}`, "[\n  {\n    \"code\": \"invalid_type\",\n    \"expected\": \"nonoptional\",\n    \"path\": [\n      \"input\"\n    ],\n    \"message\": \"Invalid input: expected nonoptional, received undefined\"\n  }\n]"},
		{"a nullable string given null", "Strict", `{"name": "a", "note": null}`, ""},
		{"a full tuple", "Pair", `["a", "b"]`, ""},
		{"a known discriminator", "Stop", `{"kind": "rounds", "rounds": 3}`, ""},
	}
	for _, each := range cases {
		t.Run(each.name, func(t *testing.T) {
			if got := message(t, loaded, each.component, each.value); got != each.want {
				t.Fatalf("message:\n got %s\nwant %s", got, each.want)
			}
		})
	}
}

func TestParamsOutputWhatZodOutputs(t *testing.T) {
	loaded := load(t)
	// An object that is not strict drops unknown keys, and an empty string under empty-is-absent is dropped.
	got, err := loaded.Params("say", []byte(`{"zz": 1, "detail": "", "text": "hi"}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"text":"hi"}` {
		t.Fatalf("params: got %s", got)
	}
}

func TestAMethodWithoutParamsTakesNone(t *testing.T) {
	loaded := load(t)
	if got, err := loaded.Params("ping", nil); err != nil || got != nil {
		t.Fatalf("no params: got %s, %v", got, err)
	}
	_, err := loaded.Params("ping", []byte(`null`))
	want := "[\n  {\n    \"expected\": \"undefined\",\n    \"code\": \"invalid_type\",\n    \"path\": [],\n    \"message\": \"Invalid input: expected undefined, received null\"\n  }\n]"
	if err == nil || err.Error() != want {
		t.Fatalf("null params:\n got %v\nwant %s", err, want)
	}
}

func TestAnUnknownMethodIsAnError(t *testing.T) {
	if _, err := load(t).Params("nope", nil); err == nil {
		t.Fatal("an unknown method passed")
	}
}

func TestObjectKeysKeepJavaScriptOrder(t *testing.T) {
	decoded, err := Decode([]byte(`{"b": 1, "10": 2, "a": 3, "2": 4, "b": 5}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(Encode(decoded)); got != `{"2":4,"10":2,"b":5,"a":3}` {
		t.Fatalf("order: got %s", got)
	}
}

func TestNumbersPrintAsJavaScriptPrintsThem(t *testing.T) {
	for value, want := range map[float64]string{0: "0", 1: "1", -2.5: "-2.5", 9007199254740991: "9007199254740991", 1e21: "1e+21", 1e-7: "1e-7", 123456789012345680000: "123456789012345680000"} {
		if got := javascriptNumber(value); got != want {
			t.Errorf("%v: got %s, want %s", value, got, want)
		}
	}
}

func TestJSNumberPrintsAsJavaScriptStringPrintsIt(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{120000, "120000"},
		{1000000, "1000000"},
		{1.5, "1.5"},
		{-0.0, "0"},
		{1e21, "1e+21"},
		{1e-7, "1e-7"},
		{0.000001, "0.000001"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
	}
	for _, tt := range tests {
		if got := JSNumber(tt.value); got != tt.want {
			t.Errorf("JSNumber(%v) = %s, want %s", tt.value, got, tt.want)
		}
	}
}

func TestJavaScriptStringEscapesOnlyWhatJSONStringifyEscapes(t *testing.T) {
	if got := JavaScriptString("a <&>\x01\b\f\n\r\t\"\\  "); got != "\"a <&>\\u0001\\b\\f\\n\\r\\t\\\"\\\\  \"" {
		t.Fatalf("JavaScriptString = %q", got)
	}
}

func TestDecodeRejectsWhatJSONParseRejects(t *testing.T) {
	for _, data := range []string{``, `{"a":1} x`, `[1,`} {
		if _, err := Decode([]byte(data)); err == nil {
			t.Errorf("Decode(%q) gave no error", data)
		}
	}
}

func TestOptionalParamsMayBeLeftOut(t *testing.T) {
	loaded := load(t)
	if got, err := loaded.Params("list", nil); err != nil || got != nil {
		t.Fatalf("Params(list) = %s, %v", got, err)
	}
	if _, err := loaded.Params("say", nil); err == nil {
		t.Fatal("Params(say) took a request without the params it requires")
	}
}
