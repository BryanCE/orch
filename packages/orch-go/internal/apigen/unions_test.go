package apigen

import (
	"strings"
	"testing"
)

// unionsOf is unionsSource over a document built from its components.schemas JSON.
func unionsOf(t *testing.T, schemas string) (string, error) {
	t.Helper()
	source, err := unionsSource([]byte(`{"components":{"schemas":`+schemas+`}}`), passSet{sealedUnions: true, optionalStrings: true, optionalContainers: true, optionalValues: schemaNames{"Row": true}, nullValues: schemaNames{"Row": true}, namedIds: true})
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

func TestUnionsWriteTagAliasAndConstructorPerSingleLiteralVariant(t *testing.T) {
	source, err := unionsOf(t, `{
		"Read": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "tail"}}},
			{"$ref": "#/components/schemas/Missing"}
		]},
		"Missing": {"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "gone"}}}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, source,
		"// ReadTail is the `tail` variant of Read.\ntype ReadTail = Read0\n",
		"// NewReadTail is a Read holding its `tail` variant, with the tag set.\nfunc NewReadTail(v ReadTail) (Read, error) {\n\tvar t Read\n\traw, err := taggedJSON(v, \"kind\", \"tail\")\n\tif err != nil {\n\t\treturn t, err\n\t}\n\treturn t, t.UnmarshalJSON(raw)\n}\n",
		"type ReadGone = Missing\n",
		"func NewReadGone(v ReadGone) (Read, error) {",
		`taggedJSON(v, "kind", "gone")`,
	)
	if n := strings.Count(source, "func taggedJSON[T any]("); n != 1 {
		t.Errorf("source declares taggedJSON %d times, want once:\n%s", n, source)
	}
}

func TestUnionsSkipAliasWhenVariantTypeHasTheName(t *testing.T) {
	source, err := unionsOf(t, `{
		"Spawn": {"oneOf": [
			{"$ref": "#/components/schemas/SpawnDone"},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "idle"}}}
		]},
		"SpawnDone": {"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "done"}}}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(source, "type SpawnDone = ") {
		t.Errorf("source aliases SpawnDone to itself:\n%s", source)
	}
	assertContains(t, source, "func NewSpawnDone(v SpawnDone) (Spawn, error) {", "type SpawnIdle = Spawn1")
}

func TestUnionsAliasNameThatIsASchemaGetsVariantSuffix(t *testing.T) {
	source, err := unionsOf(t, `{
		"Read": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "tail"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "beta"}}}
		]},
		"ReadTail": {"type": "object"}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, source, "type ReadTailVariant = Read0", "func NewReadTailVariant(v ReadTailVariant) (Read, error)")
}

func TestUnionsAliasAndVariantSuffixNameTakenIsAnError(t *testing.T) {
	_, err := unionsOf(t, `{
		"Read": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "tail"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "beta"}}}
		]},
		"ReadTail": {"type": "object"},
		"ReadTailVariant": {"type": "object"}
	}`)
	if err == nil || !strings.Contains(err.Error(), `union Read: the literal "tail" needs the name ReadTailVariant`) {
		t.Fatalf("err = %v, want a collision error naming union Read, literal tail and ReadTailVariant", err)
	}
}

func TestUnionsConstructorNameThatIsASchemaIsAnError(t *testing.T) {
	_, err := unionsOf(t, `{
		"Read": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "tail"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "beta"}}}
		]},
		"NewReadBeta": {"type": "object"}
	}`)
	if err == nil || !strings.Contains(err.Error(), `union Read: the literal "beta" needs the name NewReadBeta`) {
		t.Fatalf("err = %v, want a collision error naming union Read, literal beta and NewReadBeta", err)
	}
}

func TestUnionsMultiLiteralVariantGetsNoAliasOrConstructor(t *testing.T) {
	source, err := unionsOf(t, `{
		"Pick": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "a"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "enum": ["b", "c"]}}}
		]}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, source,
		"type PickA = Pick0\n",
		"func NewPickA(v PickA) (Pick, error) {",
		"// Pick has no alias or constructor for variants with more than one tag literal: Pick1 holds b, c.\n",
	)
	for _, unwanted := range []string{"type PickB = ", "type PickC = ", "func NewPickB(", "func NewPickC("} {
		if strings.Contains(source, unwanted) {
			t.Errorf("source writes %q for a multi-literal variant:\n%s", unwanted, source)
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
		`ReadKindTail     ReadKind = "tail"`,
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
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "bee"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "bat"}}}
		]},
		"A": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "ant"}}},
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "ape"}}}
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

func TestUnionsReuseATagTypeTheDocumentDeclares(t *testing.T) {
	schemas := `{
		"Stop": {"oneOf": [
			{"type": "object", "required": ["stop"], "properties": {"stop": {"type": "string", "const": "rounds"}}},
			{"type": "object", "required": ["stop"], "properties": {"stop": {"type": "string", "const": "score"}}}
		]},
		"StopKind": {"type": "string", "enum": [%s]}
	}`
	source, err := unionsOf(t, strings.Replace(schemas, "%s", `"score", "rounds"`, 1))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, source, "func (t Stop) Kind() (StopKind, error)", "func (t Stop) AsRounds() (Stop0, error)")
	for _, unwanted := range []string{"type StopKind string", "StopKindRounds StopKind ="} {
		if strings.Contains(source, unwanted) {
			t.Errorf("source declares %q, which the document's StopKind component already gives:\n%s", unwanted, source)
		}
	}
	if _, err := unionsOf(t, strings.Replace(schemas, "%s", `"rounds", "never"`, 1)); err == nil || !strings.Contains(err.Error(), "StopKind") {
		t.Errorf("a StopKind component with other literals must be an error naming it, got %v", err)
	}
}
