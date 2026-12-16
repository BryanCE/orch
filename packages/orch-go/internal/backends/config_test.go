package backends_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestConfigParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/config.ts") {
		if c.Fn != "PLEXER_TIMEOUTS" {
			t.Fatalf("unknown function %q", c.Fn)
		}
		parity.Same(t, c, map[string]int{
			"commandMs": backends.PlexerCommandMs, "listMs": backends.PlexerListMs, "hudMs": backends.PlexerHudMs,
			"hudSocketMs": backends.PlexerHudSocketMs, "agentStartMs": backends.PlexerAgentStartMs, "listCacheMs": backends.PlexerListCacheMs,
		})
	}
}
