package herdr_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestNotifyParity(t *testing.T) {
	deliverAnswers := []string{
		`{"shown":true}`,
		`{"shown":false,"reason":"disabled"}`,
		`{"shown":false,"reason":"busy"}`,
	}
	delivered := 0
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/notify.ts") {
		switch call.Fn {
		case "isNotificationShown":
			parity.Same(t, call, herdr.IsNotificationShown(parity.Arg[string](t, call, 0)))
		case "deliverHerdrNotification":
			output := parity.Arg[notify.Text](t, call, 0)
			position := parity.Arg[types.NotificationPosition](t, call, 1)
			// The recorded io argument lost its functions to JSON. The script's send answers
			// with these, one per deliverHerdrNotification call in order.
			answer := deliverAnswers[delivered]
			delivered++
			shown, err := herdr.DeliverHerdrNotification(output, position, types.NotificationIo{Send: func([]string) (string, error) { return answer, nil }, Wait: func(int64) {}})
			parity.SameResult(t, call, shown, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
