package herdr_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestReadNotificationAnswerParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/wire.ts") {
		switch call.Fn {
		case "readNotificationAnswer":
			t.Run(call.Fn, func(t *testing.T) {
				parity.Same(t, call, herdr.ReadNotificationAnswer(parity.Arg[string](t, call, 0)))
			})
		case "ParsePane", "ParseTab", "ParsePaneListReply", "ParseTabListReply",
			"ParseAgentListReply", "ParseProcessInfoReply", "ParseNotificationAnswer",
			"ParseTabOpenReply", "ParseMoveReply", "ParsePaneOpenReply", "ParseLayoutReply",
			"ParseWorkspaceOpenReply", "ParseWorkspaceListReply", "ParseShownPanesReply":
			// These calls are checked by TestWireParity.
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
