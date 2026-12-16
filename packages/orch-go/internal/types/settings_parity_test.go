package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSettingsConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/settings.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "MAIL_DELIVERIES":
				parity.Same(t, call, []types.MailDelivery{types.MailDeliveryPrompt, types.MailDeliveryPromptUnlessFocused, types.MailDeliveryEvents})
			case "UPDATE_CHANNELS":
				parity.Same(t, call, []orchd.UpdateChannel{types.UpdateChannelStable, types.UpdateChannelBeta})
			case "NOTIFICATION_POSITIONS":
				parity.Same(t, call, []types.NotificationPosition{
					types.NotificationPositionTopLeft,
					types.NotificationPositionTopRight,
					types.NotificationPositionBottomLeft,
					types.NotificationPositionBottomRight,
				})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
