package notify_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestFormatParity(t *testing.T) {
	answers := formatAnswers()
	for _, call := range parity.Calls(t, "scripts/parity/notify/format.ts") {
		answer, known := answers[call.Fn]
		if !known {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, answer(t, call))
	}
}

// formatAnswers maps each TypeScript function the parity script calls to the Go answer for one call.
func formatAnswers() map[string]func(*testing.T, parity.Call) any {
	return map[string]func(*testing.T, parity.Call) any{
		"oneLine":    func(t *testing.T, call parity.Call) any { return notify.OneLine(parity.Arg[string](t, call, 0)) },
		"spaceColor": func(t *testing.T, call parity.Call) any { return notify.SpaceColor(parity.Arg[string](t, call, 0)) },
		"spaceLabelForKey": func(t *testing.T, call parity.Call) any {
			return notify.SpaceLabelForKey(parity.Arg[string](t, call, 0))
		},
		"abstractAgentLabel": func(t *testing.T, call parity.Call) any {
			return notify.AbstractAgentLabel(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
		},
		"spaceTag": func(t *testing.T, call parity.Call) any {
			return notify.SpaceTag(parity.Arg[string](t, call, 0), parity.Arg[bool](t, call, 1))
		},
		"notificationText": func(t *testing.T, call parity.Call) any {
			args := parity.Arg[struct {
				Colorize     bool `json:"colorize"`
				SummaryChars int  `json:"summaryChars"`
			}](t, call, 1)
			return notify.NotificationText(parity.Arg[notify.View](t, call, 0), args.Colorize, args.SummaryChars)
		},
		"payload": func(t *testing.T, call parity.Call) any {
			return notify.Payload(parity.Arg[notify.View](t, call, 0), int(parity.Arg[float64](t, call, 1)))
		},
		"notifySinkLabel": func(t *testing.T, call parity.Call) any {
			return notify.NotifySinkLabel(parity.Arg[types.NotifyEntry](t, call, 0))
		},
	}
}
