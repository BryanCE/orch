package apigen

import (
	"strings"
	"testing"
)

const sealedDocument = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{},
"components":{"schemas":{
 "ReplyLine":{"type":"object","properties":{"result":{}}},
 "Stop":{"oneOf":[{"$ref":"#/components/schemas/StopRounds"},{"$ref":"#/components/schemas/StopScore"}]},
 "StopRounds":{"type":"object","required":["stop","n"],"properties":{"stop":{"type":"string","const":"rounds"},"n":{"type":"integer"}}},
 "StopScore":{"type":"object","required":["stop"],"properties":{"stop":{"type":"string","const":"score"}}},
 "Holder":{"type":"object","required":["s","m"],"properties":{"s":{"$ref":"#/components/schemas/Stop"},"o":{"$ref":"#/components/schemas/Stop"},"m":{"anyOf":[{"$ref":"#/components/schemas/Stop"},{"type":"null"}]},"p":{"anyOf":[{"$ref":"#/components/schemas/Stop"},{"type":"null"}]},"l":{"type":"array","items":{"$ref":"#/components/schemas/Stop"}}}}
}}}`

func TestSealedUnionFieldsHoldTheFieldType(t *testing.T) {
	code := squash(apiFromDocument(t, sealedDocument))
	for _, want := range []string{
		"S StopField `json:\"s\"`",
		"O *StopField `json:\"o,omitempty\"`",
		"M *StopField `json:\"m\"`",
		"P Patch[StopField] `json:\"p,omitzero\"`",
		"L []StopField `json:\"l,omitempty\"`",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("the code lacks %q:\n%s", want, code)
		}
	}
	if strings.Contains(code, "type Stop ") || strings.Contains(code, "union json.RawMessage") {
		t.Errorf("the union is still a struct:\n%s", code)
	}
}

func TestSealedUnionIsAnInterfaceWithOneVariantPerLiteral(t *testing.T) {
	source, err := unionsOf(t, `{
		"Stop": {"oneOf": [{"$ref": "#/components/schemas/StopRounds"}, {"$ref": "#/components/schemas/StopScore"}]},
		"StopRounds": {"type": "object", "required": ["stop"], "properties": {"stop": {"type": "string", "const": "rounds"}}},
		"StopScore": {"type": "object", "required": ["stop"], "properties": {"stop": {"type": "string", "const": "score"}}}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, source,
		"type Stop interface {\n\tKind() StopKind\n\tisStop()\n}",
		"func (StopRounds) Kind() StopKind { return StopKindRounds }",
		"func (StopScore) isStop() {}",
		"func DecodeStop(raw json.RawMessage) (Stop, error) {",
		"func MarshalStop(value Stop) ([]byte, error) {",
		`return taggedJSON(value, "stop", string(value.Kind()))`,
		"type StopField struct {\n\tStop\n}",
		"func (f StopField) MarshalJSON() ([]byte, error)",
		"func (f *StopField) UnmarshalJSON(raw []byte) error {",
	)
	if strings.Contains(source, "func NewStop") {
		t.Errorf("a sealed union has no constructors:\n%s", source)
	}
}

func TestUnionWithAnInlineVariantStaysAStruct(t *testing.T) {
	schemas, err := readSchemas([]byte(`{"components":{"schemas":{
		"Read": {"oneOf": [
			{"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "tail"}}},
			{"$ref": "#/components/schemas/Missing"}
		]},
		"Missing": {"type": "object", "required": ["kind"], "properties": {"kind": {"type": "string", "const": "gone"}}}
	}}}`))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := sealedUnions(schemas)
	if err != nil {
		t.Fatal(err)
	}
	if len(sealed) != 0 {
		t.Errorf("sealed unions: %v", sealed)
	}
}

func TestVariantOfTwoUnionsSealsOnlyTheFirst(t *testing.T) {
	schemas, err := readSchemas([]byte(`{"components":{"schemas":{
		"A": {"oneOf": [{"$ref": "#/components/schemas/Shared"}, {"$ref": "#/components/schemas/OnlyA"}]},
		"B": {"oneOf": [{"$ref": "#/components/schemas/Shared"}, {"$ref": "#/components/schemas/OnlyB"}]},
		"Shared": {"type": "object", "required": ["t"], "properties": {"t": {"type": "string", "const": "s"}}},
		"OnlyA": {"type": "object", "required": ["t"], "properties": {"t": {"type": "string", "const": "a"}}},
		"OnlyB": {"type": "object", "required": ["t"], "properties": {"t": {"type": "string", "const": "b"}}}
	}}}`))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := sealedUnions(schemas)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sealed["A"]; !ok || len(sealed) != 1 {
		t.Errorf("sealed unions: %v", sealed)
	}
}

func TestKindTagFieldIsNamedTagSoTheMethodKindIsFree(t *testing.T) {
	document := strings.NewReplacer(`"stop"`, `"kind"`).Replace(sealedDocument)
	code := squash(apiFromDocument(t, document))
	assertContains(t, code, "Tag StopRoundsKind `json:\"kind\"`")
	if strings.Contains(code, " Kind StopRoundsKind") {
		t.Errorf("a variant has a field Kind:\n%s", code)
	}
}
