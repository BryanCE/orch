package shared

import "testing"

func TestDisplayName(t *testing.T) {
	name := "ctx"
	if got := DisplayName(&name, "key-1"); got != "ctx" {
		t.Fatalf("DisplayName = %q", got)
	}
	if got := DisplayName(nil, "key-1"); got != "key-1" {
		t.Fatalf("DisplayName = %q", got)
	}
}
