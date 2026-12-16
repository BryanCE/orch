// Package sinks provides the backend-owned notifier registry and builtin host sinks.
package sinks

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Notifiers owns the backend notifiers exposed alongside orch's built-in sinks.
type Notifiers struct {
	registered []types.Notifier
}

// NewNotifiers builds the notifier collection for one orchd.
func NewNotifiers(notifiers ...types.Notifier) *Notifiers {
	return &Notifiers{registered: append([]types.Notifier(nil), notifiers...)}
}

func commandOnPath(getenv func(string) string, command string) bool {
	for _, directory := range filepath.SplitList(getenv("PATH")) {
		if directory == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(directory, command)); err == nil {
			return true
		}
	}
	return false
}

func runCommand(ctx context.Context, runner run.Runner, command []string, stdin *string) bool {
	if len(command) == 0 {
		return false
	}
	input := ""
	if stdin != nil {
		input = *stdin
	}
	_, err := runner(ctx, run.Command{Name: command[0], Args: command[1:], Input: input})
	return err == nil
}

func toastScript() (path string, remove func() error, err error) {
	script, err := assets.Files.ReadFile("scripts/wsl-toast.ps1")
	if err != nil {
		return "", nil, err
	}
	file, err := os.CreateTemp("", "orch-toast-*.ps1")
	if err != nil {
		return "", nil, err
	}
	path = file.Name()
	remove = func() error { return os.Remove(path) }
	if _, err := file.Write(script); err != nil {
		return "", nil, errors.Join(err, file.Close(), remove())
	}
	if err := file.Close(); err != nil {
		return "", nil, errors.Join(err, remove())
	}
	return path, remove, nil
}

// windowsToast shows the toast through powershell. It is delivered only when the script ran and its
// temp file was removed after.
func windowsToast(ctx context.Context, title, body string, runner run.Runner) bool {
	script, remove, err := toastScript()
	if err != nil {
		return false
	}
	delivered := toastWithScript(ctx, script, title, body, runner)
	return remove() == nil && delivered
}

// toastWithScript runs the toast script at script, a WSL path, through powershell.
func toastWithScript(ctx context.Context, script, title, body string, runner run.Runner) bool {
	output, err := runner(ctx, run.Command{Name: "wslpath", Args: []string{"-w", script}})
	if err != nil {
		return false
	}
	windowsPath := js.Trim(string(output))
	if windowsPath == "" {
		return false
	}
	return runCommand(ctx, runner, []string{"powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", windowsPath, "-Title", title, "-Body", body}, nil)
}

// desktopTier is one way to show a desktop notification on this host.
type desktopTier struct {
	Name      string
	Available func() bool
	Deliver   func(ctx context.Context, title, body string) bool
}

var appleScriptNotify = []string{"-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)", "-e", "end run"}

func desktopTiers(getenv func(string) string, exists func(string) bool, runner run.Runner) []desktopTier {
	available := func(command string) bool { return commandOnPath(getenv, command) }
	deliver := func(command string) func(context.Context, string, string) bool {
		return func(ctx context.Context, title, body string) bool {
			return runCommand(ctx, runner, []string{command, title, body}, nil)
		}
	}
	return []desktopTier{
		{Name: "notify-send", Available: func() bool { return available("notify-send") }, Deliver: deliver("notify-send")},
		{Name: "wsl-notify-send", Available: func() bool { return available("wsl-notify-send") }, Deliver: deliver("wsl-notify-send")},
		{Name: "osascript", Available: func() bool { return available("osascript") }, Deliver: func(ctx context.Context, title, body string) bool {
			command := append([]string{"osascript"}, appleScriptNotify...)
			command = append(command, title, body)
			return runCommand(ctx, runner, command, nil)
		}},
		{Name: "powershell.exe toast", Available: func() bool {
			if !available("powershell.exe") || !available("wslpath") {
				return false
			}
			script, remove, err := toastScript()
			if err != nil {
				return false
			}
			present := exists(script)
			return remove() == nil && present
		}, Deliver: func(ctx context.Context, title, body string) bool {
			return windowsToast(ctx, title, body, runner)
		}},
	}
}

// FirstDesktopTier returns the first desktop tier this host can use, or nil when it has none.
func FirstDesktopTier(getenv func(string) string, exists func(string) bool, runner run.Runner) *desktopTier {
	for _, tier := range desktopTiers(getenv, exists, runner) {
		if tier.Available() {
			return &tier
		}
	}
	return nil
}

func deliverDesktop(ctx context.Context, event types.NotifyEvent, titleChars int64, tiers []desktopTier) bool {
	view, err := notify.ViewOf(event)
	if err != nil {
		return false
	}
	text := notify.NotificationText(view, false, int(titleChars))
	return slices.ContainsFunc(tiers, func(tier desktopTier) bool { return tier.Available() && tier.Deliver(ctx, text.Title, text.Body) })
}

// commandAvailable reports whether a configured command can be executed.
func commandAvailable(getenv func(string) string, command []string) bool {
	if len(command) == 0 || command[0] == "" {
		return false
	}
	if strings.ContainsRune(command[0], filepath.Separator) {
		_, err := os.Stat(command[0])
		return err == nil
	}
	return commandOnPath(getenv, command[0])
}

// CommandArgv returns a configured command as argv: its argument array, or its line run by the host shell.
func CommandArgv(command *types.NotifyCommand) []string {
	if command == nil {
		return []string{}
	}
	if command.Argv != nil {
		return append([]string(nil), command.Argv...)
	}
	return append(append([]string(nil), host.HostShellOf(host.HostOsCurrent())...), command.Line)
}

type sinkNotifier struct {
	id, label string
	metadata  types.NotifierMetadata
	available func(*types.GlobalSettings) (bool, error)
	deliver   func(context.Context, types.NotifyEvent, types.SinkConfig, types.GlobalSettings) (bool, error)
}

func (n sinkNotifier) Id() string                       { return n.id }
func (n sinkNotifier) Label() string                    { return n.label }
func (n sinkNotifier) Remediation() *string             { return nil }
func (n sinkNotifier) Metadata() types.NotifierMetadata { return n.metadata }
func (n sinkNotifier) Available(settings *types.GlobalSettings) (bool, error) {
	return n.available(settings)
}
func (n sinkNotifier) Dormant(*types.GlobalSettings) *string { return nil }
func (n sinkNotifier) Deliver(ctx context.Context, event types.NotifyEvent, config types.SinkConfig, settings types.GlobalSettings) (bool, error) {
	return n.deliver(ctx, event, config, settings)
}

// CreateBuiltinNotifiers returns backend notifiers and orch's builtin sink notifiers.
func (n *Notifiers) CreateBuiltinNotifiers(getenv func(string) string, exists func(string) bool, runner run.Runner, dingAvailable func() bool, playDing func(context.Context) (bool, error), fetch func(context.Context, string, string, string, time.Duration) (bool, error)) []types.Notifier {
	result := make([]types.Notifier, 0, len(n.registered)+4)
	result = append(result, n.registered...)
	tiers := desktopTiers(getenv, exists, runner)
	result = append(result,
		sinkNotifier{id: "desktop", label: "Desktop", metadata: types.NotifierMetadata{Description: orchd.Some("Desktop notifications on Linux, macOS and WSL")},
			available: func(*types.GlobalSettings) (bool, error) {
				return FirstDesktopTier(getenv, exists, runner) != nil, nil
			},
			deliver: func(ctx context.Context, event types.NotifyEvent, _ types.SinkConfig, settings types.GlobalSettings) (bool, error) {
				return deliverDesktop(ctx, event, settings.Notification.TitleChars, tiers), nil
			}},
		sinkNotifier{id: "webhook", label: "Webhook", metadata: types.NotifierMetadata{Description: orchd.Some("HTTP POST notification"), RequiredConfig: []orchd.NotifierField{{Name: "url", Label: "Webhook URL"}}},
			available: func(*types.GlobalSettings) (bool, error) { return fetch != nil, nil },
			deliver: func(ctx context.Context, event types.NotifyEvent, config types.SinkConfig, settings types.GlobalSettings) (bool, error) {
				if !config.URL.Set || config.URL.Value == "" {
					return false, nil
				}
				payload := ""
				if view, err := notify.ViewOf(event); err == nil {
					payload = notify.Payload(view, int(settings.Notification.TitleChars))
				}
				return fetch(ctx, config.URL.Value, "application/json", payload, time.Duration(settings.Timeouts.NotifyMS)*time.Millisecond)
			}},
		sinkNotifier{id: "sound", label: "Sound", metadata: types.NotifierMetadata{Description: orchd.Some("Play a notification sound on this machine")},
			available: func(*types.GlobalSettings) (bool, error) { return dingAvailable(), nil },
			deliver: func(ctx context.Context, _ types.NotifyEvent, _ types.SinkConfig, _ types.GlobalSettings) (bool, error) {
				return playDing(ctx)
			}},
		sinkNotifier{id: "command", label: "Command", metadata: types.NotifierMetadata{Description: orchd.Some("Run a command with canonical JSON on stdin"), RequiredConfig: []orchd.NotifierField{{Name: "command", Label: "Command"}}},
			available: func(*types.GlobalSettings) (bool, error) {
				shell := host.HostShellOf(host.HostOsCurrent())
				return commandOnPath(getenv, shell[0]), nil
			},
			deliver: func(ctx context.Context, event types.NotifyEvent, config types.SinkConfig, settings types.GlobalSettings) (bool, error) {
				if len(config.Command) == 0 {
					return false, nil
				}
				view, err := notify.ViewOf(event)
				if err != nil {
					return false, nil
				}
				body := notify.Payload(view, int(settings.Notification.TitleChars))
				return runCommand(ctx, runner, config.Command, &body), nil
			}},
	)
	return result
}
