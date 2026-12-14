package notify

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestFormatParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/notify/format.ts") {
		switch call.Fn {
		case "oneLine":
			OneLine(parity.Arg[string](t, call, 0))
		case "spaceColor":
			SpaceColor(parity.Arg[string](t, call, 0))
		case "spaceLabelForKey":
			SpaceLabelForKey(parity.Arg[string](t, call, 0))
		case "abstractAgentLabel":
			AbstractAgentLabel(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
		case "spaceTag":
			SpaceTag(parity.Arg[string](t, call, 0), parity.Arg[bool](t, call, 1))
		case "notificationText":
			args := parity.Arg[struct {
				Colorize     bool `json:"colorize"`
				SummaryChars int  `json:"summaryChars"`
			}](t, call, 1)
			parity.Same(t, call, NotificationText(parity.Arg[View](t, call, 0), args.Colorize, args.SummaryChars))
		case "payload":
			Payload(parity.Arg[View](t, call, 0), int(parity.Arg[float64](t, call, 1)))
		case "notifySinkLabel":
			NotifySinkLabel(parity.Arg[types.NotifyEntry](t, call, 0))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		if call.Fn != "notificationText" {
			var got any
			switch call.Fn {
			case "oneLine":
				got = OneLine(parity.Arg[string](t, call, 0))
			case "spaceColor":
				got = SpaceColor(parity.Arg[string](t, call, 0))
			case "spaceLabelForKey":
				got = SpaceLabelForKey(parity.Arg[string](t, call, 0))
			case "abstractAgentLabel":
				got = AbstractAgentLabel(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			case "spaceTag":
				got = SpaceTag(parity.Arg[string](t, call, 0), parity.Arg[bool](t, call, 1))
			case "payload":
				got = Payload(parity.Arg[View](t, call, 0), int(parity.Arg[float64](t, call, 1)))
			case "notifySinkLabel":
				got = NotifySinkLabel(parity.Arg[types.NotifyEntry](t, call, 0))
			}
			parity.Same(t, call, got)
		}
	}
}
