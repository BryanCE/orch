package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestTokensOf(t *testing.T) {
	if got := server.TokensOf(orchd.AgentStatusRow{}); got != nil {
		t.Fatalf("tokensOf(empty) = %#v, want nil", got)
	}
	input, output := 3.0, 5.0
	got := server.TokensOf(orchd.AgentStatusRow{TokensIn: orchd.Some(input), TokensOut: orchd.Some(output)})
	if got == nil || !got.Input.Set || got.Input.Value != input || !got.Output.Set || got.Output.Value != output || got.CacheRead.Set || got.CacheWrite.Set {
		t.Fatalf("tokensOf(partial) = %#v", got)
	}
}
