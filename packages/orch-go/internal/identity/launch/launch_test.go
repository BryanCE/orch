package launch

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLaunchParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/identity/launch.ts") {
		env := parity.Arg[*string](t, testCall, 0)
		getenv := func(string) string {
			if env == nil {
				return ""
			}
			return *env
		}
		switch testCall.Fn {
		case "readLaunchCredential":
			parity.Same(t, testCall, ReadLaunchCredential(getenv))
		case "launchCredential":
			value, err := LaunchCredentialValue(getenv)
			if err != nil {
				parity.SameError(t, testCall, err)
			} else {
				parity.Same(t, testCall, value)
			}
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
