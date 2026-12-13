package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generate runs the generator over a schema document and returns the two files.
func generate(t *testing.T, schema string) (types, codecs string) {
	t.Helper()
	files, err := Generate([]byte(schema))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return string(files["types_gen.go"]), string(files["zz_codec_gen.go"])
}

func requireContains(t *testing.T, what, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s is missing %q\n%s", what, w, text)
		}
	}
}

func requireAbsent(t *testing.T, what, text string, unwanted ...string) {
	t.Helper()
	for _, w := range unwanted {
		if strings.Contains(text, w) {
			t.Errorf("%s contains %q\n%s", what, w, text)
		}
	}
}

func TestRequiredAndOptionalFields(t *testing.T) {
	types, codecs := generate(t, `{"$defs":{
		"Widget":{"type":"object","required":["name"],"properties":{
			"name":{"type":"string"},
			"count":{"type":"integer","format":"uint32"},
			"ratio":{"type":"number"}}}}}`)
	requireContains(t, "types", types,
		"type Widget struct", "Name string `json:\"name\"`", "Count *uint32 `json:\"count,omitempty\"`",
		"Ratio *float64 `json:\"ratio,omitempty\"`", "Extra Extra `json:\"-\"`")
	requireContains(t, "codecs", codecs,
		"func (v *Widget) UnmarshalJSON(data []byte) error", "func (v Widget) MarshalJSON() ([]byte, error)",
		"missing required field", `[...]string{"name"}`,
		`putField(w, "name", v.Name, encodeValue[string])`,
		"if v.Count != nil {")
}

func TestTypeArrayWithNull(t *testing.T) {
	// The schema writes a nullable scalar as "type": ["string", "null"]. A
	// generator that reads "type" as one string cannot even decode this document.
	types, codecs := generate(t, `{"$defs":{
		"Thing":{"type":"object","properties":{"title":{"type":["string","null"]}}}}}`)
	requireContains(t, "types", types, "Title *string")
	requireContains(t, "codecs", codecs, `fields["title"]`, "if !codecIsNull(raw)")
}

func TestAllOfRefAndNullableRef(t *testing.T) {
	types, _ := generate(t, `{"$defs":{
		"Kind":{"oneOf":[{"type":"string","const":"a"},{"type":"string","const":"b"}]},
		"Holder":{"type":"object","required":["kind"],"properties":{
			"kind":{"allOf":[{"$ref":"#/$defs/Kind"}]},
			"maybe":{"anyOf":[{"$ref":"#/$defs/Kind"},{"type":"null"}]},
			"plain":{"allOf":[{"$ref":"#/$defs/Kind"}]}}}}}`)
	requireContains(t, "types", types, "Kind Kind", "Maybe *Kind", "Plain *Kind")
}

func TestEnumFromOneOfConstants(t *testing.T) {
	// Closed enums in the schema are oneOf lists of string consts, not "enum".
	types, _ := generate(t, `{"$defs":{
		"Status":{"description":"State of a job.","oneOf":[
			{"description":"Started.","type":"string","const":"in_progress"},
			{"description":"Done.","type":"string","const":"completed"}]}}}`)
	requireContains(t, "types", types,
		"type Status string", `StatusInProgress Status = "in_progress"`, `StatusCompleted Status = "completed"`,
		"func (v Status) IsKnown() bool", "case StatusInProgress, StatusCompleted:", "State of a job.", "// Started.")
}

func TestOpenEnumKeepsUnknownValues(t *testing.T) {
	types, codecs := generate(t, `{"$defs":{
		"Severity":{"anyOf":[
			{"type":"string","const":"info"},
			{"title":"other","type":"string"}]},
		"Note":{"type":"object","required":["severity"],"properties":{"severity":{"$ref":"#/$defs/Severity"}}}}}`)
	requireContains(t, "types", types, "type Severity string", `SeverityInfo Severity = "info"`, "Severity Severity")
	// An open enum is a plain string type, so any value decodes.
	requireContains(t, "codecs", codecs, "decodeValue[Severity]")
}

func TestPlainEnumList(t *testing.T) {
	types, _ := generate(t, `{"$defs":{"Mode":{"type":"string","enum":["fast","slow-mode"]}}}`)
	requireContains(t, "types", types, `ModeFast Mode = "fast"`, `ModeSlowMode Mode = "slow-mode"`)
}

func TestObjectWithoutPropertiesStillGenerated(t *testing.T) {
	// Capability objects such as {"type":"object"} are advertised as {} and must
	// exist as types, with their unknown members kept.
	types, codecs := generate(t, `{"$defs":{"Caps":{"type":"object"}}}`)
	requireContains(t, "types", types, "type Caps struct", "Extra Extra")
	requireContains(t, "codecs", codecs, "func (v *Caps) UnmarshalJSON", "v.Extra = Extra(fields)")
}

func TestMetaField(t *testing.T) {
	types, codecs := generate(t, `{"$defs":{
		"Widget":{"type":"object","properties":{
			"_meta":{"type":["object","null"],"x-deserialize-default-on-error":true,"additionalProperties":true}}}}}`)
	requireContains(t, "types", types, "Meta Meta `json:\"_meta,omitempty\"`")
	requireAbsent(t, "types", types, "type Meta ", "type Extra ")
	requireContains(t, "codecs", codecs, `fields["_meta"]`, "decodeValue[Meta]", `putField(w, "_meta", v.Meta, encodeValue[Meta])`, "len(v.Meta) > 0")
}

func TestUnknownMembersRoundTrip(t *testing.T) {
	_, codecs := generate(t, `{"$defs":{"Widget":{"type":"object","properties":{"name":{"type":"string"}}}}}`)
	// A decoded member is deleted from the working map, so what is left is
	// exactly the unknown members. Encoding writes them after the known ones.
	requireContains(t, "codecs", codecs, `delete(fields, "name")`, "v.Extra = Extra(fields)", "w.extra(v.Extra)")
}

func TestLenientField(t *testing.T) {
	_, codecs := generate(t, `{"$defs":{"A":{"type":"object","properties":{
		"loose":{"type":"string","x-deserialize-default-on-error":true},
		"strict":{"type":"string"}}}}}`)
	requireContains(t, "codecs", codecs, "if err == nil {", `fmt.Errorf("acp: A.strict: %w", err)`)
	requireAbsent(t, "codecs", codecs, `acp: A.loose`)
}

func TestSkipInvalidItems(t *testing.T) {
	_, codecs := generate(t, `{"$defs":{"A":{"type":"object","required":["items"],"properties":{
		"items":{"type":"array","items":{"type":"string"},"x-deserialize-default-on-error":true,"x-deserialize-skip-invalid-items":true},
		"all":{"type":"array","items":{"type":"string"}}}}}}`)
	requireContains(t, "codecs", codecs,
		"decodeSliceOf(decodeValue[string], true)", "decodeSliceOf(decodeValue[string], false)")
}

func TestNullIsEmpty(t *testing.T) {
	_, codecs := generate(t, `{"$defs":{"A":{"type":"object","properties":{
		"args":{"type":"array","items":{"type":"string"},"x-deserialize-default-on-null":true},
		"env":{"type":"object","additionalProperties":{"type":"string"},"x-deserialize-default-on-null":true}}}}}`)
	requireContains(t, "codecs", codecs, "if codecIsNull(raw) {", "v.Args = []string{}", "v.Env = map[string]string{}")
}

func TestUnionReferencesUseUnionCodecs(t *testing.T) {
	types, codecs := generate(t, `{"$defs":{
		"Block":{"oneOf":[
			{"type":"object","properties":{"type":{"type":"string","const":"text"}},"required":["type"],"allOf":[{"$ref":"#/$defs/Text"}]}],
			"discriminator":{"propertyName":"type"}},
		"Text":{"type":"object","required":["text"],"properties":{"text":{"type":"string"}}},
		"Message":{"type":"object","required":["one","many"],"properties":{
			"one":{"allOf":[{"$ref":"#/$defs/Block"}]},
			"maybe":{"anyOf":[{"$ref":"#/$defs/Block"},{"type":"null"}]},
			"many":{"type":"array","items":{"$ref":"#/$defs/Block"},"x-deserialize-skip-invalid-items":true},
			"byName":{"type":"object","additionalProperties":{"$ref":"#/$defs/Block"}}}}}}`)
	requireContains(t, "types", types, "One Block", "Maybe Block", "Many []Block", "ByName map[string]Block")
	requireAbsent(t, "types", types, "type Block ")
	requireContains(t, "codecs", codecs,
		"unmarshalBlock", "marshalBlock",
		"decodeSliceOf(unmarshalBlock, true)", "encodeSliceOf(marshalBlock)",
		"decodeMapOf(unmarshalBlock)", "encodeMapOf(marshalBlock)",
		"if v.Maybe != nil {")
}

func TestHandWrittenAndIgnoredDefinitionsAreNotGenerated(t *testing.T) {
	types, _ := generate(t, `{"$defs":{
		"SessionNotification":{"type":"object","properties":{"update":{"type":"string"}}},
		"Error":{"type":"object","properties":{"code":{"type":"integer"}}},
		"Envelope":{"type":"object","x-docs-ignore":true,"properties":{"id":{"type":"string"}}},
		"Kept":{"type":"object","properties":{"id":{"type":"string"}}}}}`)
	requireContains(t, "types", types, "type Kept struct")
	requireAbsent(t, "types", types, "type SessionNotification ", "type Error ", "type Envelope ")
}

func TestPatchTypeFieldsAreNullable(t *testing.T) {
	// ToolCallUpdate-style patch objects need absent, null and a value kept apart.
	types, codecs := generate(t, `{"$defs":{
		"ToolCallUpdate":{"type":"object","required":["id"],"properties":{
			"id":{"type":"string"},
			"title":{"type":["string","null"]},
			"rawOutput":{}}}}}`)
	requireContains(t, "types", types, "Title Nullable[string]", "RawOutput Nullable[json.RawMessage]", "`json:\"title,omitzero\"`")
	requireContains(t, "codecs", codecs, "v.Title = Null[string]()", "v.Title = Some(x)", "if v.Title.Set {", "if v.Title.Null {",
		"v.RawOutput = Null[json.RawMessage]()")
}

func TestNonPatchNullableIsPointer(t *testing.T) {
	types, _ := generate(t, `{"$defs":{"Other":{"type":"object","properties":{"title":{"type":["string","null"]}}}}}`)
	requireContains(t, "types", types, "Title *string")
	requireAbsent(t, "types", types, "Nullable[")
}

func TestFieldNamesUseInitialisms(t *testing.T) {
	types, _ := generate(t, `{"$defs":{
		"SessionId":{"type":"string"},
		"Link":{"type":"object","required":["sessionId","uri"],"properties":{
			"sessionId":{"$ref":"#/$defs/SessionId"},"uri":{"type":"string"},"url":{"type":"string"},"toolCallId":{"type":"string"}}}}}`)
	requireContains(t, "types", types, "SessionID", "URI ", "URL ", "ToolCallID")
	requireAbsent(t, "types", types, "\tSessionId ", "\tToolCallId ")
}

func TestDefaultsAreValueTypes(t *testing.T) {
	// A field with a schema default is never absent in a decoded value, so it is a
	// value and not a pointer. Encoding drops it while it is the zero value.
	types, codecs := generate(t, `{"$defs":{
		"Inner":{"type":"object","properties":{"flag":{"type":"boolean","default":false}}},
		"Outer":{"type":"object","properties":{
			"flag":{"type":"boolean","default":false},
			"inner":{"default":{"flag":false},"allOf":[{"$ref":"#/$defs/Inner"}]}}}}}`)
	requireContains(t, "types", types, "Flag bool", "Inner Inner")
	requireContains(t, "codecs", codecs, "if !isZeroValue(v.Flag) {", "if !isZeroValue(v.Inner) {")
}

func TestPrimitiveDefinitionsAreInlined(t *testing.T) {
	types, _ := generate(t, `{"$defs":{
		"ProtocolVersion":{"type":"integer","format":"uint16","minimum":0},
		"Hello":{"type":"object","required":["v"],"properties":{"v":{"$ref":"#/$defs/ProtocolVersion"}}}}}`)
	requireContains(t, "types", types, "V uint16")
	requireAbsent(t, "types", types, "type ProtocolVersion")
}

func TestOptionalContainersAreOmittedWhenEmpty(t *testing.T) {
	_, codecs := generate(t, `{"$defs":{"A":{"type":"object","properties":{
		"list":{"type":"array","items":{"type":"string"}},
		"any":{}}}}}`)
	requireContains(t, "codecs", codecs, "if len(v.List) > 0 {", "if len(v.Any) > 0 {")
}

func TestRequiredArrayEncodesEmptyNotNull(t *testing.T) {
	_, codecs := generate(t, `{"$defs":{"A":{"type":"object","required":["list"],"properties":{
		"list":{"type":"array","items":{"type":"string"}}}}}}`)
	requireContains(t, "codecs", codecs, `putField(w, "list", v.List, encodeSliceOf(encodeValue[string]))`)
}

func TestOutputIsDeterministicAndSorted(t *testing.T) {
	schema := `{"$defs":{
		"Zeta":{"type":"object","properties":{"b":{"type":"string"},"a":{"type":"string"}}},
		"Alpha":{"type":"object","properties":{"z":{"type":"string"},"_meta":{"type":["object","null"],"additionalProperties":true},"m":{"type":"string"}}}}}`
	first, firstCodecs := generate(t, schema)
	for i := 0; i < 5; i++ {
		again, againCodecs := generate(t, schema)
		if again != first || againCodecs != firstCodecs {
			t.Fatal("output differs between runs")
		}
	}
	if strings.Index(first, "type Alpha ") > strings.Index(first, "type Zeta ") {
		t.Error("types are not sorted by name")
	}
	alpha := first[strings.Index(first, "type Alpha "):strings.Index(first, "type Zeta ")]
	if !(strings.Index(alpha, "M ") < strings.Index(alpha, "Z ") && strings.Index(alpha, "Z ") < strings.Index(alpha, "Meta ")) {
		t.Errorf("fields are not sorted with _meta last\n%s", alpha)
	}
}

func TestGeneratedFilesCarryMarkerAndDocComments(t *testing.T) {
	types, codecs := generate(t, `{"$defs":{
		"Widget":{"description":"A widget.","type":"object","properties":{"name":{"description":"The name.","type":"string"}}},
		"State":{"oneOf":[{"type":"string","const":"ready"}]}}}`)
	for name, text := range map[string]string{"types": types, "codecs": codecs} {
		if !strings.HasPrefix(text, "// Code generated by internal/gen; DO NOT EDIT.\n\npackage acp\n") {
			t.Errorf("%s does not start with the generated-code marker:\n%s", name, text)
		}
	}
	requireContains(t, "types", types, "// Widget is the ACP Widget object type.", "// A widget.", "// The name.", "// State is the ACP State string type.", "// IsKnown reports")
	requireContains(t, "codecs", codecs, "// UnmarshalJSON decodes Widget", "// MarshalJSON encodes Widget")
}

func TestGenerateRejectsBadInput(t *testing.T) {
	if _, err := Generate([]byte(`{}`)); err == nil {
		t.Fatal("expected a missing $defs error")
	}
	if _, err := Generate([]byte(`not json`)); err == nil {
		t.Fatal("expected a JSON error")
	}
	if _, err := Generate([]byte(`{"$defs":{"A":{"type":"object","properties":{"x":{"$ref":"#/$defs/Missing"}}}}}`)); err == nil {
		t.Fatal("expected an unresolved $ref error")
	}
	if _, err := Generate([]byte(`{"$defs":{"A":{"type":"object","properties":{"x":{"$ref":"http://elsewhere"}}}}}`)); err == nil {
		t.Fatal("expected an unsupported $ref error")
	}
}

func TestCheckModeWritesNothingAndReportsDifferences(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "schema"), 0o755); err != nil {
		t.Fatal(err)
	}
	schema := `{"$defs":{"Widget":{"type":"object","properties":{"name":{"type":"string"}}}}}`
	if err := os.WriteFile(filepath.Join(dir, "schema", "schema.json"), []byte(schema), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, true); err == nil {
		t.Fatal("check passed with no generated files present")
	}
	if _, err := os.Stat(filepath.Join(dir, "types_gen.go")); err == nil {
		t.Fatal("check wrote a file")
	}
	if err := run(dir, false); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, true); err != nil {
		t.Fatalf("check failed on fresh output: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "zz_codec_gen.go"), []byte("// edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := run(dir, true)
	if err == nil || !strings.Contains(err.Error(), "zz_codec_gen.go") {
		t.Fatalf("check did not name the stale file: %v", err)
	}
	data, readErr := os.ReadFile(filepath.Join(dir, "zz_codec_gen.go"))
	if readErr != nil || string(data) != "// edited\n" {
		t.Fatal("check rewrote the stale file")
	}
}
