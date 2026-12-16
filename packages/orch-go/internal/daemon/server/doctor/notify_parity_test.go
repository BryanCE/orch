package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestNotifyParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/notify.ts", dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkNotifiers":
				got, err := doctor.CheckNotifiers(context.Background(), types.OrchDir(dir), nil, nil)
				parity.SameResult(t, call, got, err)
			case "checkNotifySinks":
				got := doctor.CheckNotifySinks(registry.NewRegistryOf(), nil, types.BinaryStatus{})
				parity.SameResult(t, call, got, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
