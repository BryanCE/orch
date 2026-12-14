package types

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSettingsConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/settings.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "MAIL_DELIVERIES":
				parity.Same(t, call, []MailDelivery{MailDeliveryPrompt, MailDeliveryPromptUnlessFocused, MailDeliveryEvents})
			case "UPDATE_CHANNELS":
				parity.Same(t, call, []UpdateChannel{UpdateChannelStable, UpdateChannelBeta})
			case "NOTIFICATION_POSITIONS":
				parity.Same(t, call, []NotificationPosition{
					notificationPositionTopLeft,
					notificationPositionTopRight,
					notificationPositionBottomLeft,
					notificationPositionBottomRight,
				})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
