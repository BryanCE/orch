package tabs_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/tabs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestCredentialOf(t *testing.T) {
	if _, err := tabs.CredentialOf(nil); err == nil || err.Error() != "a tab verb names its caller; this request carried no credential" {
		t.Fatalf("tabs.CredentialOf(nil) error = %v", err)
	}
	caller := orchd.Caller{}
	got, err := tabs.CredentialOf(&caller)
	if err != nil || got != caller {
		t.Fatalf("tabs.CredentialOf(caller) = %#v, %v", got, err)
	}
}
