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

// checkNotifiers validates configured notifier entries and probes each adapter in isolation. One that is set
// up and whose program is not running now is a warning: the same settings are right on a machine used at its
// desk and reached over ssh. notifiers replaces the built-in ones.
func checkNotifiers(ctx context.Context, orchDir types.OrchDir, current *types.OrchSettings, logger types.Logger, notifiers ...types.Notifier) (types.CheckResult, error) {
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
	findings := notifierFindings{failures: []string{}, warnings: []string{}}
	for index, entry := range configured {
		if err := findings.check(ctx, notifierRegistry, entry, index+1); err != nil {
			return types.CheckResult{}, err
		}
	}
	failures, warnings := findings.failures, findings.warnings

	if len(failures) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: strings.Join(failures, "; ")}}, nil
	}
	if len(warnings) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: strings.Join(warnings, "; ")}}, nil
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: util.CountOf(float64(len(configured)), "configured notifier") + ", all available"}}, nil
}

// notifierFindings gathers what each notifier entry fails or warns on.
type notifierFindings struct {
	failures []string
	warnings []string
}

// check validates one notifier entry, the number-th, and probes whether it can deliver.
func (f *notifierFindings) check(ctx context.Context, notifierRegistry *sinks.NotifierRegistry, entry types.NotifyEntry, number int) error {
	adapter := entry.ID
	if !notifiesOnDone(entry) {
		f.warnings = append(f.warnings, fmt.Sprintf("%s: effective \"on\" list omits \"done\"; fix: orch settings notify add %s --only=blocked,error,done", adapter, adapter))
	}
	name := adapter
	if name == "" {
		name = types.NotifySinkId("notifier #" + strconv.Itoa(number))
	}
	if errs := notifierRegistry.Validate(entry); len(errs) > 0 {
		f.failures = append(f.failures, string(name)+": "+strings.Join(errs, ", ")+"; fix: add "+strings.Join(missingFields(errs), ", ")+" to [[notify]]")
		return nil
	}
	result, err := notifierRegistry.Reachable(ctx, entry, os.Getenv)
	if err != nil {
		return err
	}
	switch outcome := result.(type) {
	case sinks.Reachable:
	case sinks.Dormant:
		f.warnings = append(f.warnings, string(adapter)+": "+outcome.Reason)
	case sinks.Unreachable:
		f.failures = append(f.failures, string(name)+": "+outcome.Reason+"; "+notifierRemediation(notifierRegistry, entry))
	case sinks.ProbeFailed:
		f.failures = append(f.failures, string(name)+": "+outcome.Message+"; "+notifierRemediation(notifierRegistry, entry))
	default:
		return fmt.Errorf("unhandled reachability %T", result)
	}
	return nil
}

// notifiesOnDone reports whether a notifier entry's effective "on" list, its own or the default,
// includes done.
func notifiesOnDone(entry types.NotifyEntry) bool {
	if entry.On == nil {
		for _, state := range settings.NOTIFY_DEFAULT_ON {
			if state == "done" {
				return true
			}
		}
		return false
	}
	for _, state := range entry.On {
		if string(state) == "done" {
			return true
		}
	}
	return false
}

// missingFields is the setting line each validation error asks for.
func missingFields(errs []string) []string {
	fields := make([]string, 0, len(errs))
	for _, message := range errs {
		field := "the required field"
		if match := notifyRequiredField.FindStringSubmatch(message); match != nil {
			field = match[1]
		}
		fields = append(fields, field+" = \"...\"")
	}
	return fields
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
	return sinks.NotifierRemediation(string(entry.ID), command, declared)
}

// checkNotifySinks reports each configured sink that cannot deliver on this host.
func checkNotifySinks(backends *registry.Registry, current *types.OrchSettings, bins types.BinaryStatus) types.CheckResult {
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
		if problem := sinkProblem(sink, desktop); problem != "" {
			unavailable = append(unavailable, string(sink.ID)+" sink #"+strconv.Itoa(index+1)+problem)
		}
	}

	if len(unavailable) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: "undeliverable: " + strings.Join(unavailable, "; ")}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: util.CountOf(float64(len(entries)), "configured sink") + ", all deliverable"}}
}

// sinkProblem is why a sink cannot deliver on this host, as the tail after its name, or empty when it can.
func sinkProblem(sink types.NotifyEntry, desktop types.CheckResult) string {
	switch sink.ID {
	case "webhook":
		return webhookProblem(sink)
	case "command":
		binary := ""
		if argv := sinks.CommandArgv(sink.Command); len(argv) > 0 {
			binary = argv[0]
		}
		if binary == "" || !util.BinaryOnPath(os.Getenv, binary, string(host.HostOsCurrent())) {
			return " binary " + js.Quote(binary) + " is not on PATH"
		}
	case "sound":
		if !sinks.SoundAvailable(os.Getenv) {
			return " has no sound player: install " + strings.Join(sinks.SoundTierBinaries(), " or ")
		}
	default:
		if desktop.Status != types.CheckStatusOk {
			return " has no available desktop notification tier"
		}
	}
	return ""
}

// webhookProblem is why a webhook sink's URL cannot be posted to, or empty when it can.
func webhookProblem(sink types.NotifyEntry) string {
	target := "undefined"
	if sink.URL.Set {
		target = sink.URL.Value
	}
	parsed, err := url.Parse(target)
	switch {
	case err != nil || parsed.Scheme == "" || ((parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host == ""):
		return " URL is not well-formed"
	case parsed.Scheme != "http" && parsed.Scheme != "https":
		return " URL is not http/https"
	}
	return ""
}
