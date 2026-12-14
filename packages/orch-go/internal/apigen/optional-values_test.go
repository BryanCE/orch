package apigen

import (
	"strings"
	"testing"
)

const optionalDocument = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{},
"components":{"schemas":{
 "ReplyLine":{"type":"object","properties":{"result":{}}},
 "Color":{"type":"string","enum":["red","green"]},
 "Row":{"type":"object","required":["id","space"],"properties":{
  "id":{"type":"string"},
  "space":{"type":["string","null"]},
  "label":{"type":"string"},
  "color":{"$ref":"#/components/schemas/Color"},
  "enabled":{"type":"boolean"},
  "count":{"type":"integer"},
  "tags":{"type":"array","items":{"type":"string"}},
  "extra":{"type":"object","additionalProperties":{"type":"string"}},
  "note":{"type":["string","null"]}
 }}}}}`

func TestOptionalStringsAndContainersAreValuesAndOtherOptionalsKeepTheirType(t *testing.T) {
	code := squash(apiFromDocument(t, optionalDocument))
	for _, want := range []string{
		"Label string `json:\"label,omitempty\"`",
		"Color Color `json:\"color,omitempty\"`",
		"Id string `json:\"id\"`",
		"Space *string `json:\"space\"`",
		"Enabled *bool `json:\"enabled,omitempty\"`",
		"Count *int64 `json:\"count,omitempty\"`",
		"Tags []string `json:\"tags,omitempty\"`",
		"Extra map[string]string `json:\"extra,omitempty\"`",
		"Note Patch[string] `json:\"note,omitzero\"`",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("the code lacks %q:\n%s", want, code)
		}
	}
}
