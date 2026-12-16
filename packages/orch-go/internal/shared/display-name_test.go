package shared

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"
)

func TestDisplayName(t *testing.T) {
	name := "ctx"
	if got := DisplayName(orchd.Some(name), "key-1"); got != "ctx" {
		t.Fatalf("DisplayName = %q", got)
	}
	if got := DisplayName(orchd.Optional[string]{}, "key-1"); got != "key-1" {
		t.Fatalf("DisplayName = %q", got)
	}
}
