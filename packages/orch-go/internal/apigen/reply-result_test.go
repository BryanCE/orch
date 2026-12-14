package apigen

import "testing"

func TestMarkReplyResultRawMarksOnlyTheReplyResult(t *testing.T) {
	spec := loadPatchFieldsFixture(t, `{"components": {"schemas": {
		"ReplyLine": {"type": "object", "properties": {"result": {}, "id": {"type": "integer"}}},
		"Other": {"type": "object", "properties": {"result": {}}}
	}}}`)
	if err := markReplyResultRaw(spec); err != nil {
		t.Fatal(err)
	}
	if got := patchExtensions(t, spec, "ReplyLine", "result")["x-go-type"]; got != "json.RawMessage" {
		t.Errorf("the reply result is not marked: %v", got)
	}
	if got := patchExtensions(t, spec, "Other", "result"); got != nil {
		t.Errorf("another result was marked: %v", got)
	}
	if got := patchExtensions(t, spec, "ReplyLine", "id"); got != nil {
		t.Errorf("the reply id was marked: %v", got)
	}
}

func TestMarkReplyResultRawErrorsWithoutAReplyLine(t *testing.T) {
	spec := loadPatchFieldsFixture(t, `{"components": {"schemas": {}}}`)
	if err := markReplyResultRaw(spec); err == nil {
		t.Error("a document without ReplyLine.result was accepted")
	}
}
