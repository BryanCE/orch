package protogen

import "testing"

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
		if got := pascal(text); got != want {
			t.Errorf("pascal(%q) = %q, want %q", text, got, want)
		}
	}
}
