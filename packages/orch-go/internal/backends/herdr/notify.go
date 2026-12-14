package herdr

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CreateHerdrNotifier returns Herdr's native notification sink.
func CreateHerdrNotifier(cli HerdrCli) types.Notifier {
	return herdrNotifier{cli: cli}
}

type herdrNotifier struct {
	cli HerdrCli
}

func (h herdrNotifier) Id() string    { return "herdr" }
func (h herdrNotifier) Label() string { return "Herdr" }
func (h herdrNotifier) Remediation() *string {
	value := "fix: enable the herdr plexer in orch setup, and start herdr so its control socket answers"
	return &value
}
func (h herdrNotifier) Metadata() types.NotifierMetadata {
	description := "Herdr native notifications"
	return types.NotifierMetadata{Description: &description, RequiredConfig: []types.NotifierConfigField{}}
}
func herdrRunsAgents(settings *types.GlobalSettings) bool {
	if settings == nil {
		return false
	}
	for _, backend := range settings.Enabled.Backends {
		if backend == "herdr" {
			return true
		}
	}
	return false
}
func (h herdrNotifier) Available(settings *types.GlobalSettings) (bool, error) {
	if !herdrRunsAgents(settings) {
		return false, nil
	}
	return h.cli.Reachable()
}
func (h herdrNotifier) Dormant(settings *types.GlobalSettings) *string {
	version := h.cli.Version()
	reachable, err := h.cli.Reachable()
	if err != nil {
		return nil
	}
	if herdrRunsAgents(settings) && version != nil && !reachable {
		value := "herdr is installed and enabled, and is not running now; its notifications resume when it starts"
		return &value
	}
	return nil
}
func (h herdrNotifier) Deliver(_ context.Context, event types.NotifyEvent, _ map[string]any, settings types.GlobalSettings) (bool, error) {
	fields, err := orchjson.Reshape[map[string]any](event)
	if err != nil {
		return false, err
	}
	io := types.NotificationIo{Send: func(args []string) (string, error) { return h.cli.Answer(args, nil) }}
	text := notify.NotificationText(fields, false, int(settings.Notification.TitleChars))
	return DeliverHerdrNotification(text, settings.Notification.Position, io)
}

// IsNotificationShown reports whether Herdr accepted a notification.
func IsNotificationShown(output string) bool {
	answer := ReadNotificationAnswer(output)
	return answer != nil && answer.Shown
}

// busyRetries is how many times a busy herdr is waited out before the notification is given up. Bounded on purpose:
// orchd delivers notifications, and a caller that waits forever for a screen stops doing its own work.
const busyRetries = 4

// busyWaitMs is one toast's display window. herdr shows one at a time, so the next send has to land after the current
// one clears.
const busyWaitMs = 2500

// transientReason is the one refusal waiting fixes: another toast holds the screen right now.
const transientReason = "busy"

// busyPolicy is the tries a busy herdr gets, one toast window apart, through the one retry module.
// A send that fails is not retried: herdr could not be run at all, which waiting does not fix.
var busyPolicy = types.RetryPolicy{Attempts: busyRetries + 1, DelayMs: busyWaitMs, Backoff: 1, Retryable: func(error) bool { return false }}

// DeliverHerdrNotification delivers one toast, waiting out a busy screen instead of dropping it.
func DeliverHerdrNotification(text map[string]string, position types.NotificationPosition, io types.NotificationIo) (bool, error) {
	args := []string{"notification", "show", text["title"], "--body", text["body"], "--position", string(position)}
	options := retry.Options[*NotificationAnswer]{
		// An answer that could not be read, or a busy screen, is worth the next try. Any other refusal is a final
		// answer, not a slot to retry into.
		RetryOnResult: func(read *NotificationAnswer) bool {
			return read == nil || (!read.Shown && read.Reason != nil && *read.Reason == transientReason)
		},
	}
	if io.Wait != nil {
		options.Sleep = func(ms float64) { io.Wait(int64(ms)) }
	}
	answer, err := retry.RetryingSync("herdr notification", func() (*NotificationAnswer, error) {
		output, err := io.Send(args)
		if err != nil {
			return nil, err
		}
		return ReadNotificationAnswer(output), nil
	}, busyPolicy, options)
	if err != nil {
		return false, err
	}
	return answer != nil && answer.Shown, nil
}
