package agent_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDaemonClientParity(t *testing.T) {
	base := clienttest.Dir(t)
	for _, call := range parity.Calls(t, "scripts/parity/agent/daemon-client.ts") {
		t.Run(call.Fn+parity.Arg[string](t, call, 0), func(t *testing.T) {
			name := parity.Arg[string](t, call, 0)
			dir := filepath.Join(base, name)
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			fake := clienttest.Serve(t, dir, clienttest.ModeAccept, "unix")
			manager := clienttest.DefaultSettings(t, dir)
			daemon := agent.CreateDaemonLink(types.OrchDir(dir), manager, logtest.Discard{})
			value, err := daemon.PostAck(t.Context(), "message-one")
			sent := fake.Sent()
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, map[string]any{
				"value":    value,
				"sent":     sent,
				"caseName": name,
			})
		})
	}
}
