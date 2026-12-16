package client_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestRpcParity(t *testing.T) {
	base := clienttest.Dir(t)
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/rpc.ts") {
		t.Run(call.Fn+parity.Arg[string](t, call, 0), func(t *testing.T) {
			name := parity.Arg[string](t, call, 0)
			mode := parity.Arg[string](t, call, 1)
			dir := filepath.Join(base, name)
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			fake := clienttest.Serve(t, dir, clienttest.Mode(mode), "unix")
			value, err := client.RpcCall(t.Context(), dir, wire.AckCall(wire.AckParams{Id: name}), 5000)
			fakeSent := fake.Sent()
			if closeErr := fake.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if err != nil {
				parity.Same(t, call, map[string]any{"error": err.Error(), "sent": fakeSent})
				return
			}
			parity.Same(t, call, map[string]any{"value": value, "sent": fakeSent})
		})
	}
}
