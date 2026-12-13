package apigen

import (
	"strings"
	"testing"
)

// unionsOf is unionsSource over a document built from its components.schemas JSON.
func unionsOf(t *testing.T, schemas string) (string, error) {
	t.Helper()
	source, err := unionsSource([]byte(`{"components":{"schemas":` + schemas + `}}`))
	return string(source), err
}

func assertContains(t *testing.T, source string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(source, want) {
			t.Errorf("source lacks %q:\n%s", want, source)
		}
	}
}

func TestUnionsWriteKindAndNamedAccessors(t *testing.T) {
	source, err := unionsOf(t, `{
		"Read": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "tail"}}},
			{"$ref": "#/components/schemas/Missing"}
		]},
		"Missing": {"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "enum": ["gone", "never-was"]}}}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, source,
		"type ReadKind string",
		`ReadKindTail ReadKind = "tail"`,
		`ReadKindNeverWas ReadKind = "never-was"`,
		"func (t Read) Kind() (ReadKind, error)",
		"func (t Read) AsTail() (Read0, error) { return t.AsRead0() }",
		"func (t Read) AsGone() (Missing, error) { return t.AsMissing() }",
		"func (t Read) AsNeverWas() (Missing, error) { return t.AsMissing() }",
	)
}

func TestUnionsSkipAccessorsOapiAlreadyWrites(t *testing.T) {
	source, err := unionsOf(t, `{
		"Result": {"oneOf": [
			{"$ref": "#/components/schemas/Spawned"},
			{"type": "object", "required": ["outcome"], "properties": {"outcome": {"type": "string", "const": "answer"}}}
		]},
		"Spawned": {"type": "object", "required": ["outcome"], "properties": {"outcome": {"type": "string", "const": "spawned"}}}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, source, "ResultKindSpawned", "func (t Result) AsAnswer() (Result1, error)")
	if strings.Contains(source, "func (t Result) AsSpawned()") {
		t.Errorf("source writes AsSpawned, which oapi-codegen already writes:\n%s", source)
	}
}

func TestUnionsUntaggedUnionIsSkipped(t *testing.T) {
	source, err := unionsOf(t, `{
		"Scalar": {"anyOf": [{"type": "string"}, {"type": "number"}]}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(source, "Kind") {
		t.Errorf("untagged union got a Kind:\n%s", source)
	}
}

func TestUnionsTwoTagsAreAnError(t *testing.T) {
	_, err := unionsOf(t, `{
		"Both": {"oneOf": [
			{"type": "object", "required": ["kind", "mode"], "properties": {"kind": {"type": "string", "const": "a"}, "mode": {"type": "string", "const": "x"}}},
			{"type": "object", "required": ["kind", "mode"], "properties": {"kind": {"type": "string", "const": "b"}, "mode": {"type": "string", "const": "y"}}}
		]}
	}`)
	if err == nil || !strings.Contains(err.Error(), "has more than one tag: kind, mode") {
		t.Fatalf("err = %v, want a more-than-one-tag error naming kind, mode", err)
	}
}

func TestUnionsAreSortedByName(t *testing.T) {
	source, err := unionsOf(t, `{
		"B": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "b1"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "b2"}}}
		]},
		"A": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "a1"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "a2"}}}
		]}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	a, b := strings.Index(source, "type AKind"), strings.Index(source, "type BKind")
	if a < 0 || b < 0 || a > b {
		t.Errorf("want type AKind before type BKind:\n%s", source)
	}
}
