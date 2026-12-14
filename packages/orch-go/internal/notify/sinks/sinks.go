// Package sinks provides the backend-owned notifier registry and builtin host sinks.
package sinks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var notifierMu sync.RWMutex
var registeredNotifiers = map[string]types.Notifier{}
var notifierOrder []string

// RegisterNotifier registers a backend-owned notifier.
func RegisterNotifier(notifier types.Notifier) {
	notifierMu.Lock()
	defer notifierMu.Unlock()
	id := notifier.Id()
	if _, exists := registeredNotifiers[id]; !exists {
		notifierOrder = append(notifierOrder, id)
	}
	registeredNotifiers[id] = notifier
}

// StringArray returns a string slice when every element is a string.
func StringArray(value any) []string {
	values, ok := value.([]any)
	if !ok {
		if strings, ok := value.([]string); ok {
			return strings
		}
		return nil
	}
	result := make([]string, len(values))
	for i, item := range values {
		text, ok := item.(string)
		if !ok {
			return nil
		}
		result[i] = text
	}
	return result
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

func toastScript() (path string, remove func(), err error) {
	script, err := assets.Files.ReadFile("scripts/wsl-toast.ps1")
	if err != nil {
		return "", nil, err
	}
	file, err := os.CreateTemp("", "orch-toast-*.ps1")
	if err != nil {
		return "", nil, err
	}
	path = file.Name()
	remove = func() { _ = os.Remove(path) }
	if _, err := file.Write(script); err != nil {
		_ = file.Close()
		remove()
		return "", nil, err
	}
	if err := file.Close(); err != nil {
		remove()
		return "", nil, err
	}
	return path, remove, nil
}

func windowsToast(ctx context.Context, title, body string, runner run.Runner) bool {
	script, remove, err := toastScript()
	if err != nil {
		return false
	}
	defer remove()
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

// DesktopTier is one way to show a desktop notification on this host.
type DesktopTier struct {
	Name      string
	Available func() bool
	Deliver   func(ctx context.Context, title, body string) bool
}

var appleScriptNotify = []string{"-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)", "-e", "end run"}

func desktopTiers(getenv func(string) string, exists func(string) bool, runner run.Runner) []DesktopTier {
	available := func(command string) bool { return commandOnPath(getenv, command) }
	deliver := func(command string) func(context.Context, string, string) bool {
		return func(ctx context.Context, title, body string) bool {
			return runCommand(ctx, runner, []string{command, title, body}, nil)
		}
	}
	return []DesktopTier{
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
			defer remove()
			return exists(script)
		}, Deliver: func(ctx context.Context, title, body string) bool {
			return windowsToast(ctx, title, body, runner)
		}},
	}
}

// FirstDesktopTier returns the first desktop tier this host can use, or nil when it has none.
func FirstDesktopTier(getenv func(string) string, exists func(string) bool, runner run.Runner) *DesktopTier {
	for _, tier := range desktopTiers(getenv, exists, runner) {
		if tier.Available() {
			return &tier
		}
	}
	return nil
}

// desktopTier is the package's own name for FirstDesktopTier.
func desktopTier(getenv func(string) string, exists func(string) bool, runner run.Runner) *DesktopTier {
	return FirstDesktopTier(getenv, exists, runner)
}

// eventFields is the event as an object, or false when the event is not one.
func eventFields(event types.NotifyEvent) (map[string]any, bool) {
	fields, err := orchjson.Reshape[map[string]any](event)
	if err != nil || fields == nil {
		return nil, false
	}
	return fields, true
}

func deliverDesktop(ctx context.Context, event types.NotifyEvent, titleChars int64, tiers []DesktopTier) bool {
	data, ok := eventFields(event)
	if !ok {
		return false
	}
	text := notify.NotificationText(data, false, int(titleChars))
	title, body := text["title"], text["body"]
	for _, tier := range tiers {
		if tier.Available() && tier.Deliver(ctx, title, body) {
			return true
		}
	}
	return false
}

// CommandAvailable reports whether a configured command can be executed.
func CommandAvailable(getenv func(string) string, config map[string]any) bool {
	command := StringArray(config["command"])
	if len(command) == 0 || command[0] == "" {
		return false
	}
	if strings.ContainsRune(command[0], filepath.Separator) {
		_, err := os.Stat(command[0])
		return err == nil
	}
	return commandOnPath(getenv, command[0])
}

// CommandArgv returns a configured command as argv.
func CommandArgv(command any) []string {
	if text, ok := command.(string); ok {
		shell := host.HostShellOf(host.HostOsCurrent())
		result := append([]string(nil), shell...)
		return append(result, text)
	}
	if values, ok := command.([]string); ok {
		return append([]string(nil), values...)
	}
	if values, ok := command.([]any); ok {
		result := make([]string, 0, len(values))
		for _, item := range values {
			result = append(result, fmt.Sprint(item))
		}
		return result
	}
	return []string{}
}

type sinkNotifier struct {
	id, label string
	metadata  types.NotifierMetadata
	available func(*types.GlobalSettings) (bool, error)
	deliver   func(context.Context, types.NotifyEvent, map[string]any, types.GlobalSettings) (bool, error)
}

func (n sinkNotifier) Id() string                       { return n.id }
func (n sinkNotifier) Label() string                    { return n.label }
func (n sinkNotifier) Remediation() *string             { return nil }
func (n sinkNotifier) Metadata() types.NotifierMetadata { return n.metadata }
func (n sinkNotifier) Available(settings *types.GlobalSettings) (bool, error) {
	return n.available(settings)
}
func (n sinkNotifier) Dormant(*types.GlobalSettings) *string { return nil }
func (n sinkNotifier) Deliver(ctx context.Context, event types.NotifyEvent, config map[string]any, settings types.GlobalSettings) (bool, error) {
	return n.deliver(ctx, event, config, settings)
}

// CreateBuiltinNotifiers returns backend notifiers and orch's builtin sink notifiers.
func CreateBuiltinNotifiers(getenv func(string) string, exists func(string) bool, runner run.Runner, dingAvailable func() bool, playDing func(context.Context) bool, fetch func(context.Context, string, string, string, time.Duration) (bool, error)) []types.Notifier {
	notifierMu.RLock()
	result := make([]types.Notifier, 0, len(registeredNotifiers)+4)
	for _, id := range notifierOrder {
		result = append(result, registeredNotifiers[id])
	}
	notifierMu.RUnlock()
	tiers := desktopTiers(getenv, exists, runner)
	result = append(result,
		sinkNotifier{id: "desktop", label: "Desktop", metadata: types.NotifierMetadata{Description: stringPtr("Desktop notifications on Linux, macOS and WSL")},
			available: func(*types.GlobalSettings) (bool, error) {
				return desktopTier(getenv, exists, runner) != nil, nil
			},
			deliver: func(ctx context.Context, event types.NotifyEvent, _ map[string]any, settings types.GlobalSettings) (bool, error) {
				return deliverDesktop(ctx, event, settings.Notification.TitleChars, tiers), nil
			}},
		sinkNotifier{id: "webhook", label: "Webhook", metadata: types.NotifierMetadata{Description: stringPtr("HTTP POST notification"), RequiredConfig: []types.NotifierConfigField{{Name: "url", Label: "Webhook URL"}}},
			available: func(*types.GlobalSettings) (bool, error) { return fetch != nil, nil },
			deliver: func(ctx context.Context, event types.NotifyEvent, config map[string]any, settings types.GlobalSettings) (bool, error) {
				url, ok := config["url"].(string)
				if !ok || url == "" {
					return false, nil
				}
				payload := ""
				if data, ok := eventFields(event); ok {
					payload = notify.Payload(data, int(settings.Notification.TitleChars))
				}
				return fetch(ctx, url, "application/json", payload, time.Duration(settings.Timeouts.NotifyMS)*time.Millisecond)
			}},
		sinkNotifier{id: "sound", label: "Sound", metadata: types.NotifierMetadata{Description: stringPtr("Play a notification sound on this machine")},
			available: func(*types.GlobalSettings) (bool, error) { return dingAvailable(), nil },
			deliver: func(ctx context.Context, _ types.NotifyEvent, _ map[string]any, _ types.GlobalSettings) (bool, error) {
				return playDing(ctx), nil
			}},
		sinkNotifier{id: "command", label: "Command", metadata: types.NotifierMetadata{Description: stringPtr("Run a command with canonical JSON on stdin"), RequiredConfig: []types.NotifierConfigField{{Name: "command", Label: "Command"}}},
			available: func(*types.GlobalSettings) (bool, error) {
				shell := host.HostShellOf(host.HostOsCurrent())
				return commandOnPath(getenv, shell[0]), nil
			},
			deliver: func(ctx context.Context, event types.NotifyEvent, config map[string]any, settings types.GlobalSettings) (bool, error) {
				command := StringArray(config["command"])
				if len(command) == 0 {
					return false, nil
				}
				data, ok := eventFields(event)
				if !ok {
					return false, nil
				}
				body := notify.Payload(data, int(settings.Notification.TitleChars))
				return runCommand(ctx, runner, command, &body), nil
			}},
	)
	return result
}

func stringPtr(value string) *string { return &value }
