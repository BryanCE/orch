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
