package adapters

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOpencodeDriverParity(t *testing.T) {
	for _, recorded := range parity.LiveCalls(t, "scripts/parity/adapters/opencode-driver.ts") {
		switch recorded.Fn {
		case "SharesSessions":
			parity.Same(t, recorded, OpencodeDriver(newOpencodeServerOwner()).SharesSessions())
		case "Reopens":
			got, err := OpencodeDriver(newOpencodeServerOwner()).Reopens(context.Background(), nil, types.OrchSettings{})
			if err != nil {
				parity.SameError(t, recorded, err)
			} else {
				parity.Same(t, recorded, got)
			}
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}
