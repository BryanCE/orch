package server

import (
	"context"
	"encoding/json"
	"errors"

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

// events tracks event publication sequence numbers and repeated transitions.
type events struct {
	mu            sync.Mutex
	published     map[string]int64
	lastPublished map[string]string
}

// NewEvents constructs an empty event owner.
func NewEvents() *events {
	return &events{published: make(map[string]int64), lastPublished: make(map[string]string)}
}

// eventHead is the fields of a notify event that orchd reads; every variant carries the shared ones.
type eventHead struct {
	Type       string                  `json:"type"`
	Key        string                  `json:"key"`
	Agent      orchd.Optional[string]  `json:"agent"`
	Space      orchd.Optional[string]  `json:"space"`
	OldState   string                  `json:"oldState"`
	NewState   string                  `json:"newState"`
	DispatchID types.DispatchId        `json:"dispatchId"`
	Task       string                  `json:"task"`
	AskCount   orchd.Optional[float64] `json:"askCount"`
	GaveUp     bool                    `json:"gaveUp"`
}

func headOf(event types.NotifyEvent) (eventHead, error) {
	var head eventHead
	encoded, err := json.Marshal(event)
	if err != nil {
		return head, err
	}
	return head, json.Unmarshal(encoded, &head)
}

// isRepeatTransition reports whether this event is the same transition as the last one published for its agent, with no other event of that agent between them.
func (e *events) isRepeatTransition(event types.NotifyEvent) bool {
	head, err := headOf(event)
	if err != nil {
		return false
	}
	oldState := head.OldState
	dispatchID := types.DispatchId("")
	task := ""
	askCount := ""
	gaveUp := ""
	switch head.Type {
	case "transition", "asking":
		dispatchID = head.DispatchID
		task = head.Task
		if head.Type == "asking" {
			if head.AskCount.Set {
				askCount = strconv.FormatFloat(head.AskCount.Value, 'f', -1, 64)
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
	e.mu.Lock()
	defer e.mu.Unlock()
	repeated := e.lastPublished[head.Key] == signature
	e.lastPublished[head.Key] = signature
	return repeated
}

// eventStamp is what orchd adds to an event before it publishes: the agent label, the space, and the sequence number.
type eventStamp struct {
	Agent orchd.Optional[string]
	Space string
	Seq   float64
}

func (s eventStamp) apply(event types.NotifyEvent) (types.NotifyEvent, error) {
	kind, err := event.Kind()
	if err != nil {
		return event, err
	}
	switch kind {
	case orchd.NotifyEventKindTransition:
		return s.stampTransitionEvent(event)
	case orchd.NotifyEventKindAsking:
		return s.stampAskingEvent(event)
	case orchd.NotifyEventKindMessage:
		return s.stampMessageEvent(event)
	case orchd.NotifyEventKindClosed:
		return s.stampClosedEvent(event)
	case orchd.NotifyEventKindHarness:
		return s.stampHarnessEvent(event)
	case orchd.NotifyEventKindTask:
		return s.stampTaskEvent(event)
	default:
		return event, fmt.Errorf("server: unhandled notify event kind %q", kind)
	}
}

// stampTransitionEvent sets the sequence number and fills the agent and space of a transition event.
func (s eventStamp) stampTransitionEvent(event types.NotifyEvent) (types.NotifyEvent, error) {
	v, err := event.AsTransition()
	if err != nil {
		return event, err
	}
	v.Seq = orchd.Some(s.Seq)
	s.fill(&v.Agent, &v.Space)
	return orchd.NewNotifyEventTransition(v)
}

// stampAskingEvent sets the sequence number and fills the agent and space of an asking event.
func (s eventStamp) stampAskingEvent(event types.NotifyEvent) (types.NotifyEvent, error) {
	v, err := event.AsAsking()
	if err != nil {
		return event, err
	}
	v.Seq = orchd.Some(s.Seq)
	s.fill(&v.Agent, &v.Space)
	return orchd.NewNotifyEventAsking(v)
}

// stampMessageEvent sets the sequence number and fills the agent and space of a message event.
func (s eventStamp) stampMessageEvent(event types.NotifyEvent) (types.NotifyEvent, error) {
	v, err := event.AsMessage()
	if err != nil {
		return event, err
	}
	v.Seq = orchd.Some(s.Seq)
	s.fill(&v.Agent, &v.Space)
	return orchd.NewNotifyEventMessage(v)
}

// stampClosedEvent sets the sequence number and fills the agent and space of a closed event.
func (s eventStamp) stampClosedEvent(event types.NotifyEvent) (types.NotifyEvent, error) {
	v, err := event.AsClosed()
	if err != nil {
		return event, err
	}
	v.Seq = orchd.Some(s.Seq)
	s.fill(&v.Agent, &v.Space)
	return orchd.NewNotifyEventClosed(v)
}

// stampHarnessEvent sets the sequence number and fills the agent and space of a harness event.
func (s eventStamp) stampHarnessEvent(event types.NotifyEvent) (types.NotifyEvent, error) {
	v, err := event.AsHarness()
	if err != nil {
		return event, err
	}
	v.Seq = orchd.Some(s.Seq)
	s.fill(&v.Agent, &v.Space)
	return orchd.NewNotifyEventHarness(v)
}

// stampTaskEvent sets the sequence number and fills the agent and space of a task event.
func (s eventStamp) stampTaskEvent(event types.NotifyEvent) (types.NotifyEvent, error) {
	v, err := event.AsTask()
	if err != nil {
		return event, err
	}
	v.Seq = orchd.Some(s.Seq)
	s.fill(&v.Agent, &v.Space)
	return orchd.NewNotifyEventTask(v)
}

// fill gives an unnamed agent the stamped label and space; a named agent keeps both as they are.
func (s eventStamp) fill(agent *orchd.Optional[string], space *string) {
	if strings.TrimSpace(agent.Value) != "" {
		return
	}
	*agent, *space = s.Agent, s.Space
}

func deliverEvent(state *DaemonState, emit func(types.NotifyEvent), entries []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.GlobalSettingsManager, logger types.Logger) {
	head, err := headOf(event)
	if err != nil {
		return
	}
	space := notify.SpaceLabelForKey(head.Key)
	if head.Space.Set {
		space = head.Space.Value
	}
	state.Events.mu.Lock()
	state.Events.published[head.Key]++
	seq := state.Events.published[head.Key]
	state.Events.mu.Unlock()
	label := notify.AbstractAgentLabel(space, head.Key)
	canonical, err := eventStamp{Agent: orchd.Some(label), Space: space, Seq: float64(seq)}.apply(event)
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
func RingBell(device string) (err error) {
	file, err := os.OpenFile(device, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("open bell device: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err := file.WriteString("\a"); err != nil {
		return fmt.Errorf("ring bell: %w", err)
	}
	return nil
}

// emitAndNotify publishes one event to the RPC stream and every configured sink.
func emitAndNotify(state *DaemonState, emit func(types.NotifyEvent), entries []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.GlobalSettingsManager, logger types.Logger) {
	if state.Events.isRepeatTransition(event) {
		return
	}
	deliverEvent(state, emit, entries, event, orchDir, settings, logger)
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
func publishAs(state *DaemonState, event types.NotifyEvent, deliver func(state *DaemonState, emit func(types.NotifyEvent), entries []types.NotifyEntry, event types.NotifyEvent, orchDir *types.OrchDir, settings types.GlobalSettingsManager, logger types.Logger)) {
	configured, err := state.Services.Settings.Current()
	if err != nil {
		return
	}
	deliver(state, eventEmitter(state), configured.Notify, event, &state.Directory, state.Services.Settings, state.Services.Logger)
}

// PublishFromOrchd publishes one event as orchd: to every subscriber on its socket and every configured sink.
func PublishFromOrchd(state *DaemonState, event types.NotifyEvent) {
	publishAs(state, event, emitAndNotify)
}

// publishRelayed publishes, as orchd, an event a linked host's orchd published about its own agent.
func publishRelayed(state *DaemonState, event types.NotifyEvent) {
	publishAs(state, event, deliverEvent)
}
