package acp

import (
	"context"
	"errors"
	"fmt"
	"sync"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AcpLink is a control link and the session it drives.
type AcpLink struct {
	// Link is the control link orchd pushes deliveries down.
	Link types.AgentLink
	// Session is the session the link drives.
	Session *acpSession
}

// queuedPrompt is a prompt waiting for its turn.
type queuedPrompt struct {
	id   types.DeliveryId
	text string
}

// pendingAsk is a permission ask waiting for its answer.
type pendingAsk struct {
	id     types.QuestionId
	answer chan orchd.Optional[string]
}

// acpLink is the AgentLink over one ACP session. The ctx it was opened with bounds every call it
// makes on the session.
type acpLink struct {
	ctx     context.Context
	session *acpSession
	events  types.SessionLinkEvents
	builder *entryBuilder

	mu         sync.Mutex
	asks       []*pendingAsk
	prompts    []queuedPrompt
	running    bool
	closed     bool
	text       string
	messageID  types.Null[string]
	continuing bool
}

// linkHandlers is the session's view of the link: updates and permission requests.
type linkHandlers struct {
	link *acpLink
}

// OpenAcpLink opens a queued prompt link over one ACP session.
func OpenAcpLink(ctx context.Context, streams AcpStreams, open AcpOpen, info AcpClientInfo, events types.SessionLinkEvents) (AcpLink, error) {
	// The link outlives the call that opened it, so the ctx that bounds the opening does not bound its calls.
	l := &acpLink{ctx: context.WithoutCancel(ctx), events: events, builder: newAcpEntryBuilder()}
	session, err := openAcpSession(ctx, streams, open, linkHandlers{link: l}, info)
	if err != nil {
		return AcpLink{}, err
	}
	l.session = session
	l.emit(l.builder.Flush())
	go func() {
		<-session.Ended()
		l.dropAsks()
	}()
	return AcpLink{Link: l, Session: session}, nil
}

func (l *acpLink) emit(entries []orchd.SessionViewEntry) {
	if len(entries) > 0 {
		l.events.OnEntries(entries)
	}
}

func (l *acpLink) reportError(err error) error {
	l.events.OnError(err)
	return err
}

// dropAsks answers every open ask as none and reports each as dropped.
func (l *acpLink) dropAsks() {
	l.mu.Lock()
	dropped := l.asks
	l.asks = nil
	l.mu.Unlock()
	for _, ask := range dropped {
		ask.answer <- orchd.Optional[string]{}
		l.events.OnAskDropped(ask.id)
	}
}

// OnLoad is called once, before a session load replays the whole conversation.
func (h linkHandlers) OnLoad() {
	h.link.events.OnLoad()
}

// OnUpdate keeps the text of the reply being streamed and turns the update into entries.
func (h linkHandlers) OnUpdate(update acpgo.SessionUpdate) {
	l := h.link
	var chunk acpgo.AgentMessageChunk
	var block acpgo.TextContent
	isText := false
	switch value := update.(type) {
	case acpgo.AgentMessageChunk:
		chunk = value
		switch content := value.Content.(type) {
		case acpgo.TextContent:
			block = content
			isText = true
		}
	}
	l.mu.Lock()
	if isText {
		id := messageIDOf(chunk.MessageID)
		if l.continuing && sameMessageID(l.messageID, id) {
			l.text += block.Text
		} else {
			l.text = block.Text
		}
		l.messageID = id
		l.continuing = true
	} else {
		l.continuing = false
	}
	l.mu.Unlock()
	l.emit(l.builder.Push(update))
}

// OnPermission records the ask as an open question and waits for its answer.
func (h linkHandlers) OnPermission(ctx context.Context, ask types.SessionAsk) (orchd.Optional[string], error) {
	l := h.link
	id := l.events.OnAsk(ask)
	pending := &pendingAsk{id: types.QuestionId(id), answer: make(chan orchd.Optional[string], 1)}
	l.mu.Lock()
	l.asks = append(l.asks, pending)
	l.mu.Unlock()
	select {
	case answer := <-pending.answer:
		return answer, nil
	case <-ctx.Done():
		return orchd.Optional[string]{}, nil
	}
}

// begin starts the next queued prompt when none runs, and says which it started.
func (l *acpLink) begin() (queuedPrompt, bool) {
	l.mu.Lock()
	if l.running || l.closed || len(l.prompts) == 0 {
		l.mu.Unlock()
		return queuedPrompt{}, false
	}
	prompt := l.prompts[0]
	l.prompts = l.prompts[1:]
	l.running = true
	l.text = ""
	l.continuing = false
	l.mu.Unlock()
	l.events.OnApplied(prompt.id)
	l.events.OnTurnStarted(prompt.id)
	return prompt, true
}

// turn runs a started prompt, then every prompt queued behind it.
func (l *acpLink) turn(prompt queuedPrompt) {
	for {
		l.runPrompt(prompt)
		next, ok := l.begin()
		if !ok {
			return
		}
		prompt = next
	}
}

// runPrompt sends the prompt and reports how the turn ended.
func (l *acpLink) runPrompt(prompt queuedPrompt) {
	var outcome types.TurnOutcome
	stop, err := l.session.prompt(l.ctx, prompt.text)
	if err != nil {
		failure := l.reportError(err).Error()
		outcome = types.TurnOutcome{State: orchd.AgentState("error"), Error: orchd.Some(failure)}
	} else {
		outcome = outcomeOf(stop)
	}
	l.emit(l.builder.Flush())
	l.mu.Lock()
	text := l.text
	l.mu.Unlock()
	l.events.OnTurnEnded(outcome, text)
	l.mu.Lock()
	l.running = false
	l.mu.Unlock()
}

// Takes lists the actions the link takes: a model change only when the agent offers a model option.
func (l *acpLink) Takes() []types.BridgeAction {
	if !l.session.Offer().ModelOption.Set {
		return []types.BridgeAction{"dispatch", "message", "answer"}
	}
	return []types.BridgeAction{"dispatch", "message", "answer", "model"}
}

// Push applies one delivery: it queues a prompt, answers an ask or changes the model.
func (l *acpLink) Push(delivery orchd.BridgeDelivery) {
	l.mu.Lock()
	closed := l.closed
	l.mu.Unlock()
	if closed {
		l.reportError(links.ClosedLinkError("ACP", delivery))
		return
	}
	kind, err := delivery.Message.Kind()
	if err != nil {
		l.reportError(err)
		return
	}
	if err := l.deliver(delivery, kind); err != nil {
		l.reportError(err)
	}
}

// deliver applies a delivery of one kind, or says why its message does not decode.
func (l *acpLink) deliver(delivery orchd.BridgeDelivery, kind orchd.BridgeMessageKind) error {
	switch kind {
	case orchd.BridgeMessageKindAbort:
		_, err := delivery.Message.AsAbort()
		return err
	case orchd.BridgeMessageKindDispatch:
		message, err := delivery.Message.AsDispatch()
		if err != nil {
			return err
		}
		l.queuePrompt(types.DeliveryId(delivery.Id), message.Text)
	case orchd.BridgeMessageKindMessage:
		message, err := delivery.Message.AsMessage()
		if err != nil {
			return err
		}
		l.queuePrompt(types.DeliveryId(delivery.Id), message.Text)
	case orchd.BridgeMessageKindAnswer:
		message, err := delivery.Message.AsAnswer()
		if err != nil {
			return err
		}
		l.answer(delivery, message)
	case orchd.BridgeMessageKindModel:
		message, err := delivery.Message.AsModel()
		if err != nil {
			return err
		}
		control.ApplyLinkModel(l.ctx, delivery, message.Model, l.applyModel, l.events)
	default:
		return fmt.Errorf("unknown bridge action %q", kind)
	}
	return nil
}

// queuePrompt adds a prompt to the queue and starts it when the link is idle.
func (l *acpLink) queuePrompt(id types.DeliveryId, text string) {
	l.mu.Lock()
	l.prompts = append(l.prompts, queuedPrompt{id: id, text: text})
	l.mu.Unlock()
	if prompt, ok := l.begin(); ok {
		go l.turn(prompt)
	}
}

// answer resolves the ask a delivery names.
func (l *acpLink) answer(delivery orchd.BridgeDelivery, message orchd.BridgeMessageAnswer) {
	l.mu.Lock()
	index := -1
	for i, ask := range l.asks {
		if ask.id == types.QuestionId(message.QuestionId) {
			index = i
			break
		}
	}
	if index < 0 || !message.OptionId.Set {
		l.mu.Unlock()
		l.reportError(fmt.Errorf("No selectable ACP ask for %s", message.QuestionId))
		return
	}
	ask := l.asks[index]
	l.asks = append(l.asks[:index], l.asks[index+1:]...)
	remaining := len(l.asks)
	l.mu.Unlock()
	ask.answer <- message.OptionId
	l.events.OnApplied(types.DeliveryId(delivery.Id))
	if remaining == 0 {
		l.events.OnAsksSettled()
	}
}

// applyModel selects the model on the session, and the thinking level when the agent offers it.
func (l *acpLink) applyModel(ctx context.Context, bare string, thinking orchd.Optional[types.ThinkingLevel]) (control.AppliedModel, error) {
	if err := l.session.SetModel(ctx, bare); err != nil {
		return control.AppliedModel{}, err
	}
	// A level the binding does not offer is skipped; the outcome then reports no level.
	if thinking.Set {
		applied, err := l.session.SetThinking(ctx, string(thinking.Value))
		if err != nil {
			return control.AppliedModel{}, err
		}
		if applied {
			return control.AppliedModel{Model: bare, Thinking: thinking}, nil
		}
	}
	return control.AppliedModel{Model: bare}, nil
}

// Abort returns the function that aborts the agent's current turn.
func (l *acpLink) Abort() func() {
	return func() {
		go func() {
			if err := l.session.cancel(l.ctx); err != nil {
				l.reportError(err)
			}
		}()
		l.dropAsks()
	}
}

// Reset returns the function that starts a fresh conversation in place of the current one.
func (l *acpLink) Reset() func() error {
	return func() error {
		l.mu.Lock()
		if l.running {
			l.mu.Unlock()
			return errors.New("a turn is running; abort it before starting a new conversation")
		}
		l.prompts = nil
		l.mu.Unlock()
		l.dropAsks()
		sessionID, err := l.session.renew(l.ctx)
		if err != nil {
			return err
		}
		l.events.OnReset(types.SessionId(sessionID))
		return nil
	}
}

// Close ends the link: it drops the queue and the open asks and closes the session.
func (l *acpLink) Close() {
	l.mu.Lock()
	l.closed = true
	l.prompts = nil
	l.mu.Unlock()
	l.dropAsks()
	go func() {
		if err := l.session.close(l.ctx); err != nil {
			l.reportError(err)
		}
	}()
}
