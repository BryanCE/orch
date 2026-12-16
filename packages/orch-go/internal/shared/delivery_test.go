package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDeliveryLineParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/shared/delivery.ts") {
		switch testCall.Fn {
		case "deliveryLine":
			delivery := parity.Arg[orchd.DispatchOutput](t, testCall, 0)
			parity.Same(t, testCall, shared.DeliveryLine(delivery, parity.Arg[string](t, testCall, 1)))
		default:
			t.Fatalf("unknown parity function %q", testCall.Fn)
		}
	}
	if !types.DeliveryAckSent.Valid() || !types.DeliveryAckQueued.Valid() {
		t.Fatal("delivery acknowledgements are invalid")
	}
}
