package doctor

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckGrantSigningParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/grant-signing.ts", dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkGrantSigning":
				got := CheckGrantSigning(context.Background(), types.OrchDir(dir), nil, nil, time.Now, nil, nil, "", "", "", nil)
				parity.SameResult(t, call, got, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
