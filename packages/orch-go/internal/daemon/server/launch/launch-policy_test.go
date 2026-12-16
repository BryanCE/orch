package launch_test

import (
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

func TestRequireReadOnlyAbleParity(t *testing.T) {
	packageRoot := t.TempDir()
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/launch-policy.ts") {
		if call.Fn != "requireReadOnlyAble" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		id := parity.Arg[types.AdapterId](t, call, 0)
		name := parity.Arg[string](t, call, 1)
		readOnly := parity.Arg[*policy.ReadOnly](t, call, 2)
		adapter, err := admission.ResolveAdapterOrDie(id, packageRoot, nil)
		if err != nil {
			t.Fatal(err)
		}
		err = launch.RequireReadOnlyAble(adapter, name, readOnly, func(message string) error { return errors.New(message) }, packageRoot, nil)
		if err != nil {
			parity.SameError(t, call, err)
		} else {
			parity.Same(t, call, "ok")
		}
	}
}
