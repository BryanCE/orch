package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestDeliveryLineParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/commands/delivery.ts") {
		switch testCall.Fn {
		case "deliveryLine":
			delivery := parity.Arg[Delivery](t, testCall, 0)
			parity.Same(t, testCall, DeliveryLine(delivery, parity.Arg[string](t, testCall, 1)))
		default:
			t.Fatalf("unknown parity function %q", testCall.Fn)
		}
	}
	if !types.DeliveryAckSent.Valid() || !types.DeliveryAckQueued.Valid() {
		t.Fatal("delivery acknowledgements are invalid")
	}
}
