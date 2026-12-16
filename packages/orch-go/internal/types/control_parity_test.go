package types_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestControlConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/control.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "DELIVERY_ACKS":
				parity.Same(t, call, orchd.DeliveryAckValues)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
