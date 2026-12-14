package herdr

import (
	"context"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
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
	var sendErr error
	io := types.NotificationIo{
		Send: func(args []string) string {
			answer, err := h.cli.Answer(args, nil)
			sendErr = err
			return answer
		},
		Wait: func(ms int64) { util.SleepSync(float64(ms)) },
	}
	text := notify.NotificationText(fields, false, int(settings.Notification.TitleChars))
	shown := DeliverHerdrNotification(text, settings.Notification.Position, io)
	if sendErr != nil {
		return false, sendErr
	}
	return shown, nil
}

// IsNotificationShown reports whether Herdr accepted a notification.
func IsNotificationShown(output string) bool {
	answer := ReadNotificationAnswer(output)
	return answer != nil && answer.Shown
}

// DeliverHerdrNotification delivers one toast, waiting out a busy screen instead of dropping it.
func DeliverHerdrNotification(text map[string]string, position types.NotificationPosition, io types.NotificationIo) bool {
	args := []string{"notification", "show", text["title"], "--body", text["body"], "--position", string(position)}
	for attempt := 0; attempt <= 4; attempt++ {
		answer := ReadNotificationAnswer(io.Send(args))
		if answer != nil && answer.Shown {
			return true
		}
		if answer != nil && (answer.Reason == nil || *answer.Reason != "busy") {
			return false
		}
		if attempt < 4 {
			io.Wait(2500)
		}
	}
	return false
}
