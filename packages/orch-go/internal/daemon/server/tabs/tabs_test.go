package tabs

import (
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
