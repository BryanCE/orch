package server

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestTokensOf(t *testing.T) {
	if got := tokensOf(orchd.AgentStatusRow{}); got != nil {
		t.Fatalf("tokensOf(empty) = %#v, want nil", got)
	}
	input, output := 3.0, 5.0
	got := tokensOf(orchd.AgentStatusRow{TokensIn: &input, TokensOut: &output})
	if got == nil || got.Input == nil || *got.Input != input || got.Output == nil || *got.Output != output || got.CacheRead != nil || got.CacheWrite != nil {
		t.Fatalf("tokensOf(partial) = %#v", got)
	}
}
