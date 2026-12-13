package herdr

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestNotifyParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/notify.ts") {
		switch call.Fn {
		case "isNotificationShown":
			parity.Same(t, call, IsNotificationShown(parity.Arg[string](t, call, 0)))
		case "deliverHerdrNotification":
			output := parity.Arg[map[string]string](t, call, 0)
			position := parity.Arg[types.NotificationPosition](t, call, 1)
			answer := parity.Arg[string](t, call, 2)
			parity.Same(t, call, DeliverHerdrNotification(output, position, types.NotificationIo{Send: func([]string) string { return answer }, Wait: func(int64) {}}))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
