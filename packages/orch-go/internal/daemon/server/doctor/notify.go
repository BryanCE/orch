package doctor

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// notifyRequiredField reads the field a validation error says is missing. The pattern is the one orch has always
// used: it wants a literal backslash before the word, so it never matches and the fix names "the required field".
var notifyRequiredField = regexp.MustCompile(`requires (\\w+)$`)

// checkNotifications reports whether this host has a way to show a desktop notification.
func checkNotifications(backends *registry.Registry, _ types.BinaryStatus) types.CheckResult {
	const id, label = "notifications", "Desktop notifications"
	for _, backend := range backends.AllBackends() {
		available, err := backend.IsAvailable(context.Background())
		if err == nil && available && backend.IsInsideSession() {
			return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "native backend notification tier is available"}}
		}
	}
	if tier := sinks.FirstDesktopTier(os.Getenv, sinks.ExistingSoundFile, run.Exec); tier != nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: tier.Name + " tier is available"}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: "no desktop notification tier is available"}}
}

// CheckNotifiers validates configured notifier entries and probes each adapter in isolation. One that is set
// up and whose program is not running now is a warning: the same settings are right on a machine used at its
// desk and reached over ssh. notifiers replaces the built-in ones.
func CheckNotifiers(ctx context.Context, orchDir types.OrchDir, current *types.OrchSettings, logger types.Logger, notifiers ...types.Notifier) (types.CheckResult, error) {
	const id, label = "notifiers", "Notifiers"
	if current == nil || len(current.Notify) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "no notifiers configured"}}, nil
	}

	configured := current.Notify
	var replacement []types.Notifier
	if len(notifiers) > 0 {
		replacement = notifiers
	}
	notifierRegistry := sinks.CreateNotifierRegistry(orchDir, settings.GlobalSettingsOf(*current), replacement, server.NotifierOptions(logger))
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
		switch outcome := result.(type) {
		case sinks.Reachable:
		case sinks.Dormant:
			warnings = append(warnings, adapter+": "+outcome.Reason)
		case sinks.Unreachable:
			failures = append(failures, name+": "+outcome.Reason+"; "+notifierRemediation(notifierRegistry, entry))
		case sinks.ProbeFailed:
			failures = append(failures, name+": "+outcome.Message+"; "+notifierRemediation(notifierRegistry, entry))
		default:
			return types.CheckResult{}, fmt.Errorf("unhandled reachability %T", result)
		}
	}

	if len(failures) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: strings.Join(failures, "; ")}}, nil
	}
	if len(warnings) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: strings.Join(warnings, "; ")}}, nil
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: util.CountOf(float64(len(configured)), "configured notifier") + ", all available"}}, nil
}

// notifierRemediation is the fix a notifier entry that cannot deliver gets.
func notifierRemediation(notifierRegistry *sinks.NotifierRegistry, entry types.NotifyEntry) string {
	var declared *string
	if notifier := notifierRegistry.NotifierFor(entry); notifier != nil {
		declared = notifier.Remediation()
	}
	var command []string
	if entry.Command != nil {
		command = entry.Command.Argv
	}
	return sinks.NotifierRemediation(entry.ID, command, declared)
}

// CheckNotifySinks reports each configured sink that cannot deliver on this host.
func CheckNotifySinks(backends *registry.Registry, current *types.OrchSettings, bins types.BinaryStatus) types.CheckResult {
	const id, label = "notify-sinks", "Notification sinks"
	var entries []types.NotifyEntry
	if current != nil {
		entries = current.Notify
	}
	if len(entries) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "no notify sinks configured"}}
	}

	desktop := checkNotifications(backends, bins)
	unavailable := []string{}
	for index, sink := range entries {
		name := sink.ID + " sink #" + strconv.Itoa(index+1)
		switch sink.ID {
		case "webhook":
			target := "undefined"
			if sink.URL.Set {
				target = sink.URL.Value
			}
			parsed, err := url.Parse(target)
			switch {
			case err != nil || parsed.Scheme == "" || ((parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host == ""):
				unavailable = append(unavailable, name+" URL is not well-formed")
			case parsed.Scheme != "http" && parsed.Scheme != "https":
				unavailable = append(unavailable, name+" URL is not http/https")
			}
		case "command":
			binary := ""
			if argv := sinks.CommandArgv(sink.Command); len(argv) > 0 {
				binary = argv[0]
			}
			if binary == "" || !util.BinaryOnPath(os.Getenv, binary, string(host.HostOsCurrent())) {
				unavailable = append(unavailable, name+" binary "+js.Quote(binary)+" is not on PATH")
			}
		case "sound":
			if !sinks.SoundAvailable(os.Getenv) {
				unavailable = append(unavailable, name+" has no sound player: install "+strings.Join(sinks.SoundTierBinaries(), " or "))
			}
		default:
			if desktop.Status != types.CheckStatusOk {
				unavailable = append(unavailable, name+" has no available desktop notification tier")
			}
		}
	}

	if len(unavailable) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: "undeliverable: " + strings.Join(unavailable, "; ")}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: util.CountOf(float64(len(entries)), "configured sink") + ", all deliverable"}}
}
