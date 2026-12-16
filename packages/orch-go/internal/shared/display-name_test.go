package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"
)

func TestDisplayName(t *testing.T) {
	name := "ctx"
	if got := shared.DisplayName(orchd.Some(name), "key-1"); got != "ctx" {
		t.Fatalf("DisplayName = %q", got)
	}
	if got := shared.DisplayName(orchd.Optional[string]{}, "key-1"); got != "key-1" {
		t.Fatalf("DisplayName = %q", got)
	}
}
