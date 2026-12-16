package apigen_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/apigen"
)

func TestPascalWritesGoIdentifiers(t *testing.T) {
	cases := map[string]string{
		"spawn-headless": "SpawnHeadless",
		"orch_dir":       "OrchDir",
		"INVALID_PARAMS": "InvalidParams",
		"id":             "ID",
		"sessionId":      "SessionID",
		"httpPaths":      "HTTPPaths",
		"rpc":            "RPC",
		"startToken":     "StartToken",
		"7d":             "N7d",
	}
	for text, want := range cases {
		if got := apigen.Pascal(text); got != want {
			t.Errorf("pascal(%q) = %q, want %q", text, got, want)
		}
	}
}
