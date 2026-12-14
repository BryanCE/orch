package apigen

import (
	"strings"
	"testing"
)

const idDocument = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{},
"components":{"schemas":{
 "ReplyLine":{"type":"object","properties":{"result":{}}},
 "HostId":{"type":"string","minLength":1,"x-orch-id":true},
 "Label":{"type":"string"},
 "Row":{"type":"object","required":["host","label"],"properties":{"host":{"$ref":"#/components/schemas/HostId"},"label":{"$ref":"#/components/schemas/Label"}}}
}}}`

func TestMarkedIdIsATypeOfItsOwn(t *testing.T) {
	code := squash(apiFromDocument(t, idDocument))
	assertContains(t, code, "type HostId string", "Host HostId `json:\"host\"`", "type Label = string")
	if strings.Contains(code, "type HostId = string") {
		t.Errorf("the id is still an alias:\n%s", code)
	}
}

func TestNameIdsFailsWhenTheCodeHasNoAlias(t *testing.T) {
	if _, err := nameIds("type Other string\n", []string{"HostId"}); err == nil {
		t.Error("a missing alias passed")
	}
}
