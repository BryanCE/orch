package tabs

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestCredentialOf(t *testing.T) {
	if _, err := credentialOf(nil); err == nil || err.Error() != "a tab verb names its caller; this request carried no credential" {
		t.Fatalf("credentialOf(nil) error = %v", err)
	}
	caller := orchd.Caller{}
	got, err := credentialOf(&caller)
	if err != nil || got != caller {
		t.Fatalf("credentialOf(caller) = %#v, %v", got, err)
	}
}

func TestTabResultOf(t *testing.T) {
	got, err := tabResultOf(map[string]any{"kind": "list", "tabs": []orchd.BackendGroup{}})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var shape map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &shape); err != nil {
		t.Fatal(err)
	}
	var kind string
	if err := json.Unmarshal(shape["kind"], &kind); err != nil || kind != "list" {
		t.Fatalf("tab result kind = %q, %v", kind, err)
	}
}
