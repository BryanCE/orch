package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"
)

func TestHostAuthorize(t *testing.T) {
	if !shared.AuthorizedIn(shared.AuthorizedReport) {
		t.Fatal("authorization not found")
	}
	if got := shared.ReportedOrch("orch=/old\norch=/new"); got == nil || *got != "/new" {
		t.Fatalf("orch = %v", got)
	}
}
