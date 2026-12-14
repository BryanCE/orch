package client

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestReportSessionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/report-session.ts") {
		switch call.Fn {
		case "presenceSession":
			session, err := ResolvePresenceSession(func(string) string { return "" })
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, map[string]string{"kind": string(session.Kind())})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
