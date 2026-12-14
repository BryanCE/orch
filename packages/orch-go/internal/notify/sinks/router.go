package sinks

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NotifierRegistry holds the settings every availability probe is judged against, along with the registered sinks.
type NotifierRegistry struct {
	settings  types.GlobalSettings
	notifiers map[string]types.Notifier
	warn      func(string)
}

// NotifierRegistryOptions configures warnings and the dependencies used to build builtin notifiers.
type NotifierRegistryOptions struct {
	Warn          func(string)
	Logger        types.Logger
	Getenv        func(string) string
	Exists        func(string) bool
	Runner        run.Runner
	DingAvailable func() bool
	PlayDing      func(context.Context) bool
	Fetch         func(context.Context, string, string, string, time.Duration) (bool, error)
}

// CreateNotifierRegistry builds a notifier registry using settings for every availability probe.
func CreateNotifierRegistry(_ types.OrchDir, configured types.GlobalSettings, notifiers []types.Notifier, options NotifierRegistryOptions) *NotifierRegistry {
	if notifiers == nil {
		notifiers = CreateBuiltinNotifiers(options.Getenv, options.Exists, options.Runner, options.DingAvailable, options.PlayDing, options.Fetch)
	}
	registry := &NotifierRegistry{settings: configured, notifiers: make(map[string]types.Notifier), warn: options.Warn}
	if registry.warn == nil && options.Logger != nil {
		registry.warn = func(message string) {
			encoded, _ := json.Marshal(message)
			options.Logger.Warn("notify.failed", map[string]types.LogValue{"message": types.LogValue(encoded)}, nil)
		}
	}
	for _, notifier := range notifiers {
		if contains(settings.NOTIFY_IDS, notifier.Id()) {
			registry.notifiers[notifier.Id()] = notifier
		}
	}
	return registry
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func statesFor(entry types.NotifyEntry) []orchd.AgentState {
	if entry.On != nil {
		return entry.On
	}
	states := make([]orchd.AgentState, len(settings.NOTIFY_DEFAULT_ON))
	for i, state := range settings.NOTIFY_DEFAULT_ON {
		states[i] = orchd.AgentState(state)
	}
	return states
}

func configFor(entry types.NotifyEntry) map[string]any {
	if entry.ID == "webhook" {
		if entry.URL == nil {
			return map[string]any{}
		}
		return map[string]any{"url": *entry.URL}
	}
	if entry.ID == "command" && entry.Command != nil {
		var command any = entry.Command.Line
		if entry.Command.Argv != nil {
			command = entry.Command.Argv
		}
		return map[string]any{"command": CommandArgv(command)}
	}
	return map[string]any{}
}

func findConfigErrors(entry types.NotifyEntry, notifier types.Notifier, config map[string]any) []string {
	var errors []string
	for _, field := range notifier.Metadata().RequiredConfig {
		value := config[field.Name]
		if field.Name == "command" {
			if len(StringArray(value)) == 0 {
				errors = append(errors, entry.ID+" requires "+field.Name)
			}
			continue
		}
		text, ok := value.(string)
		if !ok || js.Trim(text) == "" {
			errors = append(errors, entry.ID+" requires "+field.Name)
		}
	}
	return errors
}

func (r *NotifierRegistry) warnFailure(message string) {
	if r.warn != nil {
		r.warn(message)
	}
}

// Deliver sends one event through the configured notifier, returning false when it cannot deliver.
func (r *NotifierRegistry) Deliver(ctx context.Context, entry types.NotifyEntry, event types.NotifyEvent, getenv func(string) string) (bool, error) {
	state := eventStateFromJSON(event)
	if state == nil || !containsState(statesFor(entry), *state) {
		return true, nil
	}
	notifier, exists := r.notifiers[entry.ID]
	if !exists {
		r.warnFailure(entry.ID + " notifier is not registered")
		return false, nil
	}
	config := configFor(entry)
	if validation := findConfigErrors(entry, notifier, config); len(validation) != 0 {
		r.warnFailure(strings.Join(validation, "; "))
		return false, nil
	}
	if entry.ID == "command" && !CommandAvailable(getenv, config) {
		return false, nil
	}
	available, err := notifier.Available(&r.settings)
	if err != nil {
		return false, err
	}
	if !available {
		return false, nil
	}
	return notifier.Deliver(ctx, event, config, r.settings)
}

func eventStateFromJSON(event types.NotifyEvent) *orchd.AgentState {
	data, err := json.Marshal(event)
	if err != nil {
		return nil
	}
	var decoded struct {
		Type     string           `json:"type"`
		NewState orchd.AgentState `json:"newState"`
	}
	if json.Unmarshal(data, &decoded) != nil {
		return nil
	}
	return notify.EventState(notify.Event{Type: decoded.Type, NewState: &decoded.NewState})
}

func containsState(values []orchd.AgentState, target orchd.AgentState) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// Validate checks whether a notifier exists and its required configuration is present.
func (r *NotifierRegistry) Validate(entry types.NotifyEntry) []string {
	notifier, exists := r.notifiers[entry.ID]
	if !exists {
		return []string{"unknown notifier: " + entry.ID}
	}
	return findConfigErrors(entry, notifier, configFor(entry))
}

// NotifierFor returns a notifier registered for entry, or nil when none is registered.
func (r *NotifierRegistry) NotifierFor(entry types.NotifyEntry) types.Notifier {
	return r.notifiers[entry.ID]
}

// Reachable reports whether a configured notifier can deliver now, and why it cannot when it cannot.
func (r *NotifierRegistry) Reachable(ctx context.Context, entry types.NotifyEntry, getenv func(string) string) (map[string]any, error) {
	if errors := r.Validate(entry); len(errors) != 0 {
		return map[string]any{"available": false, "reason": strings.Join(errors, "; ")}, nil
	}
	notifier := r.notifiers[entry.ID]
	if notifier == nil {
		return map[string]any{"available": false, "reason": "unknown notifier"}, nil
	}
	config := configFor(entry)
	if entry.ID == "command" && !CommandAvailable(getenv, config) {
		return map[string]any{"available": false, "reason": "configured command is not on PATH"}, nil
	}
	available, err := notifier.Available(&r.settings)
	if err != nil {
		message := notify.OneLine(err)
		return map[string]any{"available": false, "error": message}, nil
	}
	if available {
		return map[string]any{"available": true}, nil
	}
	dormant := notifier.Dormant(&r.settings)
	if dormant == nil {
		return map[string]any{"available": false, "reason": "host integration unavailable"}, nil
	}
	return map[string]any{"available": false, "dormant": *dormant}, nil
}

// DeliverAll sends entries concurrently and returns results in entry order.
func (r *NotifierRegistry) DeliverAll(ctx context.Context, entries []types.NotifyEntry, event types.NotifyEvent, getenv func(string) string) ([]bool, error) {
	results := make([]bool, len(entries))
	errors := make([]error, len(entries))
	var group sync.WaitGroup
	for i := range entries {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			results[index], errors[index] = r.Deliver(ctx, entries[index], event, getenv)
		}(i)
	}
	group.Wait()
	for _, err := range errors {
		if err != nil {
			return nil, err
		}
	}
	return results, nil
}

// Notify starts delivery of each entry whose state matches the event.
func (r *NotifierRegistry) Notify(ctx context.Context, entries []types.NotifyEntry, event types.NotifyEvent, getenv func(string) string) {
	state := eventStateFromJSON(event)
	for _, entry := range entries {
		if state == nil || !containsState(statesFor(entry), *state) {
			continue
		}
		go func(entry types.NotifyEntry) {
			_, _ = r.Deliver(ctx, entry, event, getenv)
		}(entry)
	}
}

// Deliver sends one event through the builtin notifier registry.
func Deliver(ctx context.Context, orchDir types.OrchDir, configured types.GlobalSettings, entry types.NotifyEntry, event types.NotifyEvent, logger types.Logger, getenv func(string) string, exists func(string) bool, runner run.Runner, dingAvailable func() bool, playDing func(context.Context) bool, fetch func(context.Context, string, string, string, time.Duration) (bool, error)) (bool, error) {
	registry := CreateNotifierRegistry(orchDir, configured, nil, NotifierRegistryOptions{Logger: logger, Getenv: getenv, Exists: exists, Runner: runner, DingAvailable: dingAvailable, PlayDing: playDing, Fetch: fetch})
	return registry.Deliver(ctx, entry, event, getenv)
}

// Notify starts delivery for each matching configured notification entry.
func Notify(ctx context.Context, orchDir types.OrchDir, configured types.GlobalSettings, entries []types.NotifyEntry, event types.NotifyEvent, logger types.Logger, getenv func(string) string, exists func(string) bool, runner run.Runner, dingAvailable func() bool, playDing func(context.Context) bool, fetch func(context.Context, string, string, string, time.Duration) (bool, error)) {
	registry := CreateNotifierRegistry(orchDir, configured, nil, NotifierRegistryOptions{Logger: logger, Getenv: getenv, Exists: exists, Runner: runner, DingAvailable: dingAvailable, PlayDing: playDing, Fetch: fetch})
	registry.Notify(ctx, entries, event, getenv)
}
