package apigen

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

const patchFieldsFixture = `{
  "components": {"schemas": {
    "Row": {
      "type": "object",
      "required": ["id", "space"],
      "properties": {
        "id": {"type": "string"},
        "space": {"type": ["string", "null"]},
        "title": {"type": ["string", "null"]},
        "name": {"type": "string"},
        "model": {"anyOf": [{"$ref": "#/components/schemas/ModelRef"}, {"type": "null"}]},
        "tags": {"anyOf": [{"type": "array", "items": {"type": "string"}}, {"type": "null"}]}
      }
    },
    "ModelRef": {"type": "object"}
  }}
}`

// patchExtensions is the extensions the pass set on the property of the component schema, or nil when it set none.
func patchExtensions(t *testing.T, spec *openapi3.T, schema, property string) map[string]any {
	t.Helper()
	sref := spec.Components.Schemas[schema].Value.Properties[property]
	if sref == nil || sref.Value == nil {
		t.Fatalf("the document has no property %s.%s", schema, property)
	}
	return sref.Value.Extensions
}

func loadPatchFieldsFixture(t *testing.T, document string) *openapi3.T {
	t.Helper()
	var spec openapi3.T
	if err := json.Unmarshal([]byte(document), &spec); err != nil {
		t.Fatal(err)
	}
	return &spec
}

func TestMarkPatchFieldsMarksAnOptionalNullableProperty(t *testing.T) {
	spec := loadPatchFieldsFixture(t, patchFieldsFixture)
	if err := markPatchFields(spec); err != nil {
		t.Fatal(err)
	}
	extensions := patchExtensions(t, spec, "Row", "title")
	if extensions["x-go-type"] != "Patch[string]" || extensions["x-go-type-skip-optional-pointer"] != true || extensions["x-omitzero"] != true {
		t.Errorf("an optional nullable string is not marked: %v", extensions)
	}
}

func TestMarkPatchFieldsLeavesRequiredAndNonNullableProperties(t *testing.T) {
	spec := loadPatchFieldsFixture(t, patchFieldsFixture)
	if err := markPatchFields(spec); err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"space", "id", "name"} {
		if extensions := patchExtensions(t, spec, "Row", property); extensions["x-go-type"] != nil {
			t.Errorf("%s is marked, but it is required or not nullable: %v", property, extensions)
		}
	}
}

func TestMarkPatchFieldsNamesAComponentReference(t *testing.T) {
	spec := loadPatchFieldsFixture(t, patchFieldsFixture)
	if err := markPatchFields(spec); err != nil {
		t.Fatal(err)
	}
	if got := patchExtensions(t, spec, "Row", "model")["x-go-type"]; got != "Patch[ModelRef]" {
		t.Errorf("a nullable reference is %v, want Patch[ModelRef]", got)
	}
	if got := patchExtensions(t, spec, "Row", "tags")["x-go-type"]; got != "Patch[[]string]" {
		t.Errorf("a nullable array of strings is %v, want Patch[[]string]", got)
	}
}

func TestMarkPatchFieldsErrorsOnAnInlineObject(t *testing.T) {
	spec := loadPatchFieldsFixture(t, `{"components": {"schemas": {"StatusPatch": {"type": "object", "properties": {
		"context": {"anyOf": [{"type": "object", "properties": {"tokens": {"type": "number"}}, "required": ["tokens"]}, {"type": "null"}]}
	}}}}}`)
	err := markPatchFields(spec)
	if err == nil {
		t.Fatal("an optional nullable inline object is marked, not refused")
	}
	for _, want := range []string{"StatusPatch.context", ".meta({ id })"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error lacks %q: %v", want, err)
		}
	}
}
