package acp

import (
	"encoding/json"
	"testing"
)

func TestNullablePresenceAndNull(t *testing.T) {
	var absent Nullable[string]
	if !absent.IsZero() {
		t.Fatal("zero Nullable should be absent")
	}
	present := Some("value")
	data, err := json.Marshal(present)
	if err != nil || string(data) != `"value"` {
		t.Fatalf("Some encoding = %s, %v", data, err)
	}
	var decoded Nullable[string]
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.Set || decoded.Null || decoded.Value != "value" {
		t.Fatalf("decoded value = %#v", decoded)
	}
	data, err = json.Marshal(Null[string]())
	if err != nil || string(data) != "null" {
		t.Fatalf("Null encoding = %s, %v", data, err)
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.Set || !decoded.Null {
		t.Fatalf("decoded null = %#v", decoded)
	}
}
