package server

import (
	"context"
	"encoding/json"

	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var eventPublishMu sync.Mutex
var published = map[string]int64{}
var lastPublished = map[string]string{}

// eventHead is the fields of a notify event that orchd reads; every variant carries the shared ones.
type eventHead struct {
	Type       string   `json:"type"`
	Key        string   `json:"key"`
	Agent      *string  `json:"agent"`
	Space      *string  `json:"space"`
	OldState   string   `json:"oldState"`
	NewState   string   `json:"newState"`
	DispatchID string   `json:"dispatchId"`
	Task       string   `json:"task"`
	AskCount   *float64 `json:"askCount"`
	GaveUp     bool     `json:"gaveUp"`
}

func headOf(event types.NotifyEvent) (eventHead, error) {
	var head eventHead
	encoded, err := json.Marshal(event)
	if err != nil {
		return head, err
	}
	return head, json.Unmarshal(encoded, &head)
}

// IsRepeatTransition reports whether this event is the same transition as the last one published for its agent, with no other event of that agent between them.
func IsRepeatTransition(event types.NotifyEvent) bool {
	head, err := headOf(event)
	if err != nil {
		return false
	}
	oldState := head.OldState
	dispatchID := ""
	task := ""
	askCount := ""
	gaveUp := ""
	switch head.Type {
	case "transition", "asking":
		dispatchID = head.DispatchID
		task = head.Task
		if head.Type == "asking" {
			if head.AskCount != nil {
				askCount = strconv.FormatFloat(*head.AskCount, 'f', -1, 64)
			}
			if head.GaveUp {
				gaveUp = "gave-up"
			}
		}
	case "closed":
	case "task":
		task = head.Task
	default:
		return false
	}
	signature := fmt.Sprintf("%s>%s|%s|%s|%s|%s", oldState, head.NewState, dispatchID, task, askCount, gaveUp)
	eventPublishMu.Lock()
	defer eventPublishMu.Unlock()
	repeated := lastPublished[head.Key] == signature
	lastPublished[head.Key] = signature
	return repeated
}

// eventStamp is what orchd adds to an event before it publishes: the agent label, the space, and the sequence number.
type eventStamp struct {
	Agent *string
	Space *string
	Seq   float64
}

func (s eventStamp) apply(event types.NotifyEvent) (types.NotifyEvent, error) {
	kind, err := event.Kind()
	if err != nil {
		return event, err
	}
	seq := &s.Seq
	switch kind {
	case orchd.NotifyEventKindTransition:
		v, err := event.AsTransition()
		if err != nil {
			return event, err
		}
		v.Seq = seq
		s.fill(&v.Agent, &v.Space)
		return orchd.NewNotifyEventTransition(v)
	case orchd.NotifyEventKindAsking:
		v, err := event.AsAsking()
		if err != nil {
			return event, err
		}
		v.Seq = seq
		s.fill(&v.Agent, &v.Space)
		return orchd.NewNotifyEventAsking(v)
	case orchd.NotifyEventKindMessage:
		v, err := event.AsMessage()
		if err != nil {
			return event, err
		}
		v.Seq = seq
		s.fill(&v.Agent, &v.Space)
		return orchd.NewNotifyEventMessage(v)
	case orchd.NotifyEventKindClosed:
		v, err := event.AsClosed()
		if err != nil {
			return event, err
		}
		v.Seq = seq
		s.fill(&v.Agent, &v.Space)
		return orchd.NewNotifyEventClosed(v)
	case orchd.NotifyEventKindHarness:
		v, err := event.AsHarness()
		if err != nil {
			return event, err
		}
		v.Seq = seq
		s.fill(&v.Agent, &v.Space)
		return orchd.NewNotifyEventHarness(v)
	case orchd.NotifyEventKindTask:
		v, err := event.AsTask()
		if err != nil {
			return event, err
		}
		v.Seq = seq
		s.fill(&v.Agent, &v.Space)
		return orchd.NewNotifyEventTask(v)
	default:
		return event, fmt.Errorf("server: unhandled notify event kind %q", kind)
	}
}

// fill gives an unnamed agent the stamped label and space; a named agent keeps both as they are.
func (s eventStamp) fill(agent, space **string) {
	if *agent != nil && strings.TrimSpace(**agent) != "" {
		return
	}
	*agent, *space = s.Agent, s.Space
}

func deliverEvent(emit func(types.NotifyEvent), entries []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.GlobalSettingsManager, logger types.Logger) {
	head, err := headOf(event)
	if err != nil {
		return
	}
	space := notify.SpaceLabelForKey(head.Key)
	if head.Space != nil {
		space = *head.Space
	}
	eventPublishMu.Lock()
	published[head.Key]++
	seq := published[head.Key]
	eventPublishMu.Unlock()
	label := notify.AbstractAgentLabel(space, head.Key)
	canonical, err := eventStamp{Agent: &label, Space: &space, Seq: float64(seq)}.apply(event)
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
			logger.Warn("notify.failed", orchlog.Text("message", err.Error()))
		}
		return
	}
	sinks.Notify(context.Background(), *orchDir, configured, entries, canonical, NotifierOptions(logger))
}

// RingBell writes the terminal bell to a terminal device, as the sound notifier's last resort.
func RingBell(device string) {
	file, err := os.OpenFile(device, os.O_WRONLY, 0)
	if err != nil {
		return
	}
	_, _ = file.WriteString("\a")
	_ = file.Close()
}

// EmitAndNotify publishes one event to the RPC stream and every configured sink.
func EmitAndNotify(emit func(types.NotifyEvent), entries []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.GlobalSettingsManager, logger types.Logger) {
	if IsRepeatTransition(event) {
		return
	}
	deliverEvent(emit, entries, event, orchDir, settings, logger)
}

func eventEmitter(state *DaemonState) func(types.NotifyEvent) {
	return func(value types.NotifyEvent) {
		state.Mu.Lock()
		server := state.Server
		state.Mu.Unlock()
		if server != nil {
			server.Emit(value)
		}
	}
}

// publishAs publishes an event through the configured sinks and the selected delivery function.
func publishAs(state *DaemonState, event types.NotifyEvent, deliver func(emit func(types.NotifyEvent), entries []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.GlobalSettingsManager, logger types.Logger)) {
	configured, err := state.Services.Settings.Current()
	if err != nil {
		return
	}
	deliver(eventEmitter(state), configured.Notify, event, &state.Directory, state.Services.Settings, state.Services.Logger)
}

// PublishFromOrchd publishes one event as orchd: to every subscriber on its socket and every configured sink.
func PublishFromOrchd(state *DaemonState, event types.NotifyEvent) {
	publishAs(state, event, EmitAndNotify)
}

// PublishRelayed publishes, as orchd, an event a linked host's orchd published about its own agent.
func PublishRelayed(state *DaemonState, event types.NotifyEvent) {
	publishAs(state, event, deliverEvent)
}
