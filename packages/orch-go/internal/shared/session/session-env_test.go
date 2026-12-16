package session_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSessionEnvParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/session-env.ts") {
		switch call.Fn {
		case "harnessSessionEnvs":
			parity.Same(t, call, session.HarnessSessionEnvs())
		case "shimEnvVars":
			parity.Same(t, call, session.ShimEnvVars)
		case "callerSession":
			env := parity.Arg[map[string]string](t, call, 0)
			parity.Same(t, call, session.CallerSession(func(name string) string { return env[name] }))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
	if got := session.CallerSession(func(string) string { return "" }); got != nil {
		t.Fatalf("empty session = %#v", got)
	}
	if len(orchd.SessionEnvs) == 0 {
		t.Fatal("generated session envs are empty")
	}
}
