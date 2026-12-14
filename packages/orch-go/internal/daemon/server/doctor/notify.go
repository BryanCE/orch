package doctor

import (
	"context"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// notifyRequiredField reads the field a validation error says is missing. The pattern is the one orch has always
// used: it wants a literal backslash before the word, so it never matches and the fix names "the required field".
var notifyRequiredField = regexp.MustCompile(`requires (\\w+)$`)

// notifyExists reports whether a path exists on this host.
func notifyExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// notifyPost posts a body to a URL, for the webhook notifier the doctor probes.
func notifyPost(ctx context.Context, target string, contentType string, body string, timeout time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(body))
	if err != nil {
		return false, err
	}
	request.Header.Set("Content-Type", contentType)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	return response.StatusCode >= 200 && response.StatusCode < 300, nil
}

// CheckNotifications reports whether this host has a way to show a desktop notification.
func CheckNotifications(_ types.BinaryStatus) types.CheckResult {
	const id, label = "notifications", "Desktop notifications"
	for _, backend := range registry.AllBackends() {
		available, err := backend.IsAvailable(context.Background())
		if err == nil && available && backend.IsInsideSession() {
			return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "native backend notification tier is available"}
		}
	}
	if tier := notify.FirstDesktopTier(os.Getenv, notifyExists, run.Exec); tier != nil {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: tier.Name + " tier is available"}
	}
	return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn, Detail: "no desktop notification tier is available"}
}

// notifyConfigOf is the entry's own configuration as a notifier remediation reads it.
func notifyConfigOf(entry types.NotifyEntry) map[string]any {
	config := map[string]any{}
	if entry.Command != nil && entry.Command.Argv != nil {
		command := make([]any, 0, len(entry.Command.Argv))
		for _, part := range entry.Command.Argv {
			command = append(command, part)
		}
		config["command"] = command
	}
	return config
}

// CheckNotifiers validates configured notifier entries and probes each adapter in isolation. One that is set
// up and whose program is not running now is a warning: the same settings are right on a machine used at its
// desk and reached over ssh. notifiers replaces the built-in ones.
func CheckNotifiers(ctx context.Context, orchDir types.OrchDir, current *types.OrchSettings, logger types.Logger, notifiers ...types.Notifier) (types.CheckResult, error) {
	const id, label = "notifiers", "Notifiers"
	if current == nil || len(current.Notify) == 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "no notifiers configured"}, nil
	}

	configured := current.Notify
	var replacement []types.Notifier
	if len(notifiers) > 0 {
		replacement = notifiers
	}
	notifierRegistry := notify.CreateNotifierRegistry(orchDir, settings.InstallSettingsOf(*current), replacement, notify.NotifierRegistryOptions{
		Logger: logger,
		Getenv: os.Getenv,
		Exists: notifyExists,
		Runner: run.Exec,
		DingAvailable: func() bool {
			return notify.SoundAvailable(os.Getenv)
		},
		PlayDing: func(context.Context) bool { return false },
		Fetch:    notifyPost,
	})
	failures := []string{}
	warnings := []string{}
	for index, entry := range configured {
		number := index + 1
		adapter := entry.ID
		effectiveOn := make([]string, 0, len(settings.NOTIFY_DEFAULT_ON))
		if entry.On != nil {
			for _, state := range entry.On {
				effectiveOn = append(effectiveOn, string(state))
			}
		} else {
			effectiveOn = append(effectiveOn, settings.NOTIFY_DEFAULT_ON...)
		}
		includesDone := false
		for _, state := range effectiveOn {
			if state == "done" {
				includesDone = true
			}
		}
		if !includesDone {
			warnings = append(warnings, adapter+": effective \"on\" list omits \"done\"; fix: orch settings notify add "+adapter+" --only=blocked,error,done")
		}
		name := adapter
		if name == "" {
			name = "notifier #" + strconv.Itoa(number)
		}
		if errs := notifierRegistry.Validate(entry); len(errs) > 0 {
			fields := make([]string, 0, len(errs))
			for _, message := range errs {
				field := "the required field"
				if match := notifyRequiredField.FindStringSubmatch(message); match != nil {
					field = match[1]
				}
				fields = append(fields, field+" = \"...\"")
			}
			failures = append(failures, name+": "+strings.Join(errs, ", ")+"; fix: add "+strings.Join(fields, ", ")+" to [[notify]]")
			continue
		}
		result, err := notifierRegistry.Reachable(ctx, entry, os.Getenv)
		if err != nil {
			return types.CheckResult{}, err
		}
		if dormant, found := result["dormant"]; found {
			warnings = append(warnings, adapter+": "+notifyText(dormant))
			continue
		}
		if available, _ := result["available"].(bool); !available {
			var declared *string
			if notifier := notifierRegistry.NotifierFor(entry); notifier != nil {
				declared = notifier.Remediation()
			}
			remediation := notify.NotifierRemediation(adapter, notifyConfigOf(entry), declared)
			reason := "unavailable"
			if value, found := result["reason"]; found {
				reason = notifyText(value)
			} else if value, found := result["error"]; found {
				reason = notifyText(value)
			}
			failures = append(failures, name+": "+reason+"; "+remediation)
		}
	}

	if len(failures) > 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusFail, Detail: strings.Join(failures, "; ")}, nil
	}
	if len(warnings) > 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn, Detail: strings.Join(warnings, "; ")}, nil
	}
	return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: util.CountOf(float64(len(configured)), "configured notifier") + ", all available"}, nil
}

// notifyText reads a reachability field as the text it holds.
func notifyText(value any) string {
	text, _ := value.(string)
	return text
}

// CheckNotifySinks reports each configured sink that cannot deliver on this host.
func CheckNotifySinks(current *types.OrchSettings, bins types.BinaryStatus) types.CheckResult {
	const id, label = "notify-sinks", "Notification sinks"
	var sinks []types.NotifyEntry
	if current != nil {
		sinks = current.Notify
	}
	if len(sinks) == 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "no notify sinks configured"}
	}

	desktop := CheckNotifications(bins)
	unavailable := []string{}
	for index, sink := range sinks {
		name := sink.ID + " sink #" + strconv.Itoa(index+1)
		switch sink.ID {
		case "webhook":
			target := "undefined"
			if sink.URL != nil {
				target = *sink.URL
			}
			parsed, err := url.Parse(target)
			switch {
			case err != nil || parsed.Scheme == "" || ((parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host == ""):
				unavailable = append(unavailable, name+" URL is not well-formed")
			case parsed.Scheme != "http" && parsed.Scheme != "https":
				unavailable = append(unavailable, name+" URL is not http/https")
			}
		case "command":
			var command any
			if sink.Command != nil {
				command = sink.Command.Line
				if sink.Command.Argv != nil {
					command = sink.Command.Argv
				}
			}
			binary := ""
			if argv := notify.CommandArgv(command); len(argv) > 0 {
				binary = argv[0]
			}
			if binary == "" || !util.BinaryOnPath(os.Getenv, binary, string(host.HostOsCurrent())) {
				unavailable = append(unavailable, name+" binary "+orchjson.Quote(binary)+" is not on PATH")
			}
		case "sound":
			if !notify.SoundAvailable(os.Getenv) {
				unavailable = append(unavailable, name+" has no sound player: install "+strings.Join(notify.SoundTierBinaries(), " or "))
			}
		default:
			if desktop.Status != types.CheckStatusOk {
				unavailable = append(unavailable, name+" has no available desktop notification tier")
			}
		}
	}

	if len(unavailable) > 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn, Detail: "undeliverable: " + strings.Join(unavailable, "; ")}
	}
	return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: util.CountOf(float64(len(sinks)), "configured sink") + ", all deliverable"}
}
