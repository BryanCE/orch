package agent_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHarnessBridgeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/agent/harness-bridge.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			file := filepath.Join("..", "..", "..", "..", "packages", "orch", parity.Arg[string](t, call, 0))
			got, err := agent.HashExtensionFile(file)
			parity.SameResult(t, call, got, err)
		})
	}
}
