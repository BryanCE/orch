package commands_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestHostLine(t *testing.T) {
	host := "far"
	if got := commands.HostLine(orchd.Some(host)); got != "from far:\n" {
		t.Fatalf("got %q", got)
	}
	if got := commands.HostLine(orchd.Optional[string]{}); got != "" {
		t.Fatalf("got %q", got)
	}
}
