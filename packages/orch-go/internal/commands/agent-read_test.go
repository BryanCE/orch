package commands

import "testing"

func TestHostLine(t *testing.T) {
	host := "far"
	if got := HostLine(&host); got != "from far:\n" {
		t.Fatalf("got %q", got)
	}
	if got := HostLine(nil); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestJSONKind(t *testing.T) {
	kind, lookup := jsonKind(map[string]any{"kind": "tail", "lookup": map[string]any{"kind": "missing"}})
	if kind != "tail" || string(lookup) != `{"kind":"missing"}` {
		t.Fatalf("got %q %s", kind, lookup)
	}
}
