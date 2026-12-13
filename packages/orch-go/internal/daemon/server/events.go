package server

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var eventPublishMu sync.Mutex
var published = map[string]int64{}
var lastPublished = map[string]string{}

func eventObject(event types.NotifyEvent) (map[string]any, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return value, nil
}

func stringValue(event map[string]any, key string) string {
	value, _ := event[key].(string)
	return value
}

func optionalEventString(event map[string]any, key string) string {
	value, _ := event[key].(string)
	return value
}

// IsRepeatTransition reports whether this event is the same transition as the last one published for its agent, with no other event of that agent between them.
func IsRepeatTransition(event types.NotifyEvent) bool {
	fields, err := eventObject(event)
	if err != nil {
		return false
	}
	kind := stringValue(fields, "type")
	if kind == "message" || kind == "harness" {
		return false
	}
	oldState := ""
	dispatchID := ""
	task := ""
	askCount := ""
	gaveUp := ""
	switch kind {
	case "transition", "asking":
		oldState = stringValue(fields, "oldState")
		dispatchID = optionalEventString(fields, "dispatchId")
		task = optionalEventString(fields, "task")
		if kind == "asking" {
			if count, ok := fields["askCount"].(float64); ok {
				taskCount = strconv.FormatFloat(count, 'f', -1, 64)
			}
			if gaveUpValue, _ := fields["gaveUp"].(bool); gaveUpValue {
				gaveUp = "gave-up"
			}
		}
	case "closed":
		oldState = stringValue(fields, "oldState")
	case "task":
		oldState = stringValue(fields, "oldState")
		task = stringValue(fields, "task")
	default:
		return false
	}
	key := stringValue(fields, "key")
	signature := fmt.Sprintf("%s>%s|%s|%s|%s|%s", oldState, stringValue(fields, "newState"), dispatchID, task, taskCount, gaveUp)
	eventPublishMu.Lock()
	defer eventPublishMu.Unlock()
	repeated := lastPublished[key] == signature
	lastPublished[key] = signature
	return repeated
}

func notifyEventWithFields(event types.NotifyEvent, fields map[string]any) (types.NotifyEvent, error) {
	data, err := json.Marshal(fields)
	if err != nil {
		return types.NotifyEvent{}, err
	}
	var result types.NotifyEvent
	if err := json.Unmarshal(data, &result); err != nil {
		return types.NotifyEvent{}, err
	}
	return result, nil
}

func deliverEvent(emit func(types.NotifyEvent), sinks []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.InstallSettingsManager, logger types.Logger) {
	fields, err := eventObject(event)
	if err != nil {
		return
	}
	key := stringValue(fields, "key")
	space, hasSpace := fields["space"].(string)
	if !hasSpace || fields["space"] == nil {
		space = notify.SpaceLabelForKey(key)
	}
	eventPublishMu.Lock()
	published[key]++
	seq := published[key]
	eventPublishMu.Unlock()
	if agent, _ := fields["agent"].(string); strings.TrimSpace(agent) == "" {
		fields["agent"] = notify.AbstractAgentLabel(space, key)
		fields["space"] = space
	}
	fields["seq"] = seq
	canonical, err := notifyEventWithFields(event, fields)
	if err != nil {
		return
	}
	if emit != nil {
		emit(canonical)
	}
	if orchDir == nil {
		return
	}
	configured, err := settings.Current()
	if err != nil {
		if logger != nil {
			encoded, _ := json.Marshal(err.Error())
			logger.Warn("notify.failed", map[string]types.LogValue{"message": types.LogValue(encoded)}, nil)
		}
		return
	}
	notify.Notify(*orchDir, configured, sinks, canonical, logger)
}

// EmitAndNotify publishes one event to the RPC stream and every configured sink.
func EmitAndNotify(emit func(types.NotifyEvent), sinks []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.InstallSettingsManager, logger types.Logger) {
	if IsRepeatTransition(event) {
		return
	}
	deliverEvent(emit, sinks, event, orchDir, settings, logger)
}

// PublishFromOrchd publishes one event as orchd: to every subscriber on its socket and every configured sink.
func PublishFromOrchd(state *DaemonState, event types.NotifyEvent) {
	configured, err := state.Services.Settings.Current()
	if err != nil {
		return
	}
	emitAndNotify := func(value types.NotifyEvent) {
		state.Mu.Lock()
		server := state.Server
		state.Mu.Unlock()
		if server != nil {
			server.Emit(value)
		}
	}
	EmitAndNotify(emitAndNotify, configured.Notify, event, &state.Directory, state.Services.Settings, state.Services.Logger)
}

// PublishRelayed publishes, as orchd, an event a linked host's orchd published about its own agent.
func PublishRelayed(state *DaemonState, event types.NotifyEvent) {
	configured, err := state.Services.Settings.Current()
	if err != nil {
		return
	}
	emit := func(value types.NotifyEvent) {
		state.Mu.Lock()
		server := state.Server
		state.Mu.Unlock()
		if server != nil {
			server.Emit(value)
		}
	}
	deliverEvent(emit, configured.Notify, event, &state.Directory, state.Services.Settings, state.Services.Logger)
}
