package identity_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCredentialParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/identity/credential.ts") {
		switch testCall.Fn {
		case "callerCredential":
			env := parity.Arg[map[string]string](t, testCall, 0)
			getenv := func(name string) string { return env[name] }
			parity.Same(t, testCall, identity.CallerCredential(getenv))
		case "sessionProcessPid":
			session := parity.Arg[orchd.CallerSession](t, testCall, 0)
			parity.Same(t, testCall, identity.SessionProcessPid(&session))
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
