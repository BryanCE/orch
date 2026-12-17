package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// last_text_max is the maximum number of code units retained for the latest assistant text.
const last_text_max = 400

// isAssistantMessageLike reports whether value has the shape of an assistant message.
func isAssistantMessageLike(value json.RawMessage) bool {
	var object map[string]json.RawMessage
	if json.Unmarshal(value, &object) != nil || object == nil {
		return false
	}
	var role string
	if json.Unmarshal(object["role"], &role) != nil || role != "assistant" {
		return false
	}
	if _, ok := object["content"]; !ok {
		return false
	}
	if usage, ok := object["usage"]; ok && string(usage) != "null" && !checkUsageFields(usage) {
		return false
	}
	return checkOptionalStrings(object, "stopReason", "errorMessage")
}

// checkUsageFields reports whether the usage object holds numeric counts and a well-formed cost.
func checkUsageFields(usage json.RawMessage) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(usage, &fields) != nil || fields == nil {
		return false
	}
	for _, key := range []string{"input", "output", "cacheRead", "cacheWrite"} {
		if raw, exists := fields[key]; exists && string(raw) != "null" {
			var number float64
			if json.Unmarshal(raw, &number) != nil {
				return false
			}
		}
	}
	if raw, exists := fields["cost"]; exists && string(raw) != "null" {
		return checkUsageCost(raw)
	}
	return true
}

// checkUsageCost reports whether cost is a number, or an object whose total is a number.
func checkUsageCost(raw json.RawMessage) bool {
	var number float64
	if json.Unmarshal(raw, &number) == nil {
		return true
	}
	var cost map[string]json.RawMessage
	if json.Unmarshal(raw, &cost) != nil || cost == nil {
		return false
	}
	if total, exists := cost["total"]; exists && string(total) != "null" {
		return json.Unmarshal(total, &number) == nil
	}
	return true
}

// checkOptionalStrings reports whether each present, non-null key holds a string.
func checkOptionalStrings(object map[string]json.RawMessage, keys ...string) bool {
	for _, key := range keys {
		if raw, ok := object[key]; ok && string(raw) != "null" {
			var value string
			if json.Unmarshal(raw, &value) != nil {
				return false
			}
		}
	}
	return true
}

// extractText returns text from a string or the text blocks of an array.
func extractText(content json.RawMessage) string {
	var value string
	if json.Unmarshal(content, &value) == nil {
		return value
	}
	var blocks []json.RawMessage
	if json.Unmarshal(content, &blocks) != nil {
		return ""
	}
	texts := make([]string, 0, len(blocks))
	for _, raw := range blocks {
		var block map[string]json.RawMessage
		if json.Unmarshal(raw, &block) != nil {
			continue
		}
		var typ, text string
		if json.Unmarshal(block["type"], &typ) == nil && typ == "text" && json.Unmarshal(block["text"], &text) == nil {
			texts = append(texts, text)
		}
	}
	return strings.Join(texts, "\n")
}

// agentPresenceState is the live presence state one agent keeps about itself.
type agentPresenceState struct {
	Agent            types.AdapterId         `json:"agent"`
	Key              string                  `json:"key"`
	Label            orchd.Optional[string]  `json:"label"`
	TabLabel         orchd.Optional[string]  `json:"tabLabel"`
	Cwd              string                  `json:"cwd"`
	Project          orchd.Optional[string]  `json:"project,omitzero"`
	State            orchd.AgentState        `json:"state"`
	LastError        orchd.Optional[string]  `json:"lastError,omitzero"`
	Model            *orchd.ModelRef         `json:"model,omitempty"`
	Thinking         orchd.Optional[string]  `json:"thinking,omitzero"`
	LastTool         orchd.Optional[string]  `json:"lastTool,omitzero"`
	Task             orchd.Optional[string]  `json:"task,omitzero"`
	DispatchID       orchd.Optional[string]  `json:"dispatchId,omitzero"`
	LastText         orchd.Optional[string]  `json:"lastText,omitzero"`
	CurrentFile      orchd.Optional[string]  `json:"currentFile,omitzero"`
	FilesTouched     []string                `json:"filesTouched"`
	Tokens           orchd.ReportedTokens    `json:"tokens"`
	Cost             float64                 `json:"cost"`
	Context          *presenceContext        `json:"context,omitempty"`
	Turns            float64                 `json:"turns"`
	SessionPath      orchd.Optional[string]  `json:"sessionPath,omitzero"`
	SessionID        orchd.Optional[string]  `json:"sessionId,omitzero"`
	StartedAt        orchd.Optional[float64] `json:"startedAt,omitzero"`
	FinishedAt       orchd.Optional[float64] `json:"finishedAt,omitzero"`
	UpdatedAt        float64                 `json:"updatedAt"`
	MessagesReceived int                     `json:"messagesReceived"`
	Asking           *presenceQuestion       `json:"asking,omitempty"`
}

// presenceContext records the current context usage.
type presenceContext struct {
	Tokens  float64                 `json:"tokens"`
	Percent orchd.Optional[float64] `json:"percent,omitzero"`
}

// presenceQuestion is a question awaiting an answer.
type presenceQuestion struct {
	Question string           `json:"question"`
	ID       types.QuestionId `json:"id"`
	TS       string           `json:"ts"`
}

// presenceOptions supplies the harness, daemon, and machine operations used by presence.
type presenceOptions struct {
	Identity         types.HarnessIdentity
	extensionHash    string
	daemon           types.DaemonLink
	now              func() time.Time
	getenv           func(string) string
	cwd              string
	project          orchd.Optional[string]
	hasUI            func(types.HarnessContext) bool
	isIdle           func(types.HarnessContext) bool
	getModel         func(types.HarnessContext) *types.HarnessResolvedModel
	getSessionFile   func(types.HarnessContext) orchd.Optional[string]
	getSessionID     func(types.HarnessContext) orchd.Optional[string]
	getBranch        func(types.HarnessContext) []json.RawMessage
	getContextUsage  func(types.HarnessContext) *types.HarnessContextUsage
	getThinkingLevel func() *types.ThinkingLevel
	sendUserMessage  func(string, *types.HarnessSendOptions)
	setModel         func(types.HarnessResolvedModel) error
	setThinkingLevel func(types.ThinkingLevel)
	findModel        findRegistryModel
	logger           types.Logger
}

type presenceAnswer struct {
	questionID types.QuestionId
	deliveryID types.DeliveryId
	text       string
	done       chan struct{}
	err        error
}

// agentPresence is the live presence binding returned by createAgentPresence.
type agentPresence struct {
	mu             sync.Mutex
	options        presenceOptions
	State          agentPresenceState
	blockedCount   int
	blockedMessage orchd.Optional[string]
	lastFull       orchd.Optional[string]
	runFull        orchd.Optional[string]
	deliveredID    orchd.Optional[string]
	deliveredText  orchd.Optional[string]
	lastCtx        types.HarnessContext
	identifying    bool
	pendingAnswer  *presenceAnswer
	modelControl   modelControl
}

// createAgentPresence creates the extension host's binding to the live presence record.
func createAgentPresence(ctx context.Context, options presenceOptions) *agentPresence {
	if options.now == nil {
		options.now = time.Now
	}
	if options.getenv == nil {
		options.getenv = func(string) string { return "" }
	}
	state := agentPresenceState{Agent: options.Identity.AgentID, Cwd: options.cwd, Project: options.project, State: orchd.AgentStateIdle, FilesTouched: []string{}, UpdatedAt: float64(options.now().UnixMilli()), Tokens: orchd.ReportedTokens{}}
	presence := &agentPresence{options: options, State: state}
	// Model-control callbacks may run after presence creation returns.
	callbackCtx := context.WithoutCancel(ctx)
	presence.modelControl = createModelControl(callbackCtx, options.findModel, func(model resolvedModel) error {
		if options.setModel == nil {
			return nil
		}
		return options.setModel(types.HarnessResolvedModel(model))
	}, options.getThinkingLevel, options.setThinkingLevel, func(outcome orchd.ControlOutcomeBody) error {
		_, err := options.daemon.PostControlOutcome(callbackCtx, types.ControlOutcomeReport{ControlOutcomeBody: outcome, Key: presence.State.Key})
		return err
	}, func() {
		presence.mu.Lock()
		defer presence.mu.Unlock()
		presence.report("presence.status-write-failed", presence.writeStatusLocked(callbackCtx))
	})
	return presence
}

// report logs a failed best-effort presence step through the presence's logger: the harness event that ran it
// has no caller to return the error to, and the next lifecycle event tries again.
func (p *agentPresence) report(event string, err error) {
	if err != nil {
		p.options.logger.Warn(event, log.Err(err))
	}
}

// setLastCtx stores the context used by later deliveries.
func (p *agentPresence) setLastCtx(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastCtx = ctx
}

// initPresence starts identification when this session is ready to be announced.
func (p *agentPresence) initPresence(ctx context.Context, harness types.HarnessContext) error {
	p.mu.Lock()
	p.lastCtx = harness
	if p.State.Key != "" || p.identifying {
		p.mu.Unlock()
		return nil
	}
	credential, credentialErr := launch.LaunchCredentialValue(p.options.getenv)
	if credentialErr != nil {
		p.mu.Unlock()
		return credentialErr
	}
	if !credential.Set && p.options.hasUI != nil && !p.options.hasUI(harness) {
		p.mu.Unlock()
		return nil
	}
	p.identifying = true
	p.mu.Unlock()
	var sessionID orchd.Optional[string]
	if p.options.getSessionID != nil {
		sessionID = p.options.getSessionID(harness)
	}
	key, err := p.options.daemon.Identify(ctx, string(p.options.Identity.AgentID), sessionID)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.identifying = false
	if err != nil || !key.Set || p.State.Key != "" {
		return err
	}
	p.State.Key = key.Value
	// Attached delivery callbacks must survive the request that established presence.
	callbackCtx := context.WithoutCancel(ctx)
	p.options.daemon.Attach(callbackCtx, key.Value, func(delivery types.BridgeDelivery) {
		p.report("presence.delivery-failed", p.routeDelivery(callbackCtx, delivery))
	}, func() { p.report("presence.forget-key-failed", p.forgetKey(callbackCtx)) })
	if err := p.writeStatusLocked(ctx); err != nil {
		return err
	}
	// Name loading must finish even when the session-start request ends.
	go func() { p.report("presence.load-name-failed", p.loadName(callbackCtx)) }()
	return nil
}

// OwnPresenceKey initializes presence and returns this session's current key.
func (p *agentPresence) OwnPresenceKey(ctx context.Context, harness types.HarnessContext) (string, error) {
	if err := p.initPresence(ctx, harness); err != nil {
		return "", err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.State.Key, nil
}

// loadName loads orch's recorded display name when a pane label has not arrived first.
func (p *agentPresence) loadName(ctx context.Context) error {
	credential := identity.CallerCredential(p.options.getenv)
	data, err := json.Marshal(struct {
		Caller orchd.Caller `json:"caller"`
	}{credential})
	if err != nil {
		return err
	}
	response, err := p.options.daemon.Ask(ctx, types.RpcMethod("self"), data)
	if err != nil {
		return err
	}
	var result struct {
		View *struct {
			Name string `json:"name"`
		} `json:"view"`
	}
	if len(response) > 0 && string(response) != "null" {
		if err := json.Unmarshal(response, &result); err != nil {
			return err
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if result.View != nil && !p.State.Label.Set {
		p.State.Label = orchd.Some(result.View.Name)
	}
	return nil
}

// dispatchIDFor returns the delivered dispatch id for matching prompt text.
func (p *agentPresence) dispatchIDFor(prompt string) orchd.Optional[string] {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.deliveredID.Set && p.deliveredText.Set && js.Trim(p.deliveredText.Value) == js.Trim(prompt) {
		return p.deliveredID
	}
	return orchd.Optional[string]{}
}

// writeStatus reports the current presence state to orchd.
func (p *agentPresence) writeStatus(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.writeStatusLocked(ctx)
}
func (p *agentPresence) writeStatusLocked(ctx context.Context) error {
	if p.State.Key == "" {
		return nil
	}
	p.State.UpdatedAt = float64(p.options.now().UnixMilli())
	state := p.State.State
	if p.blockedCount > 0 {
		state = orchd.AgentStateBlocked
	}
	// Mirrors writeStatus in presence.ts field by field: a field TypeScript sends as `x ?? null` is
	// always stated, so nil resets it; a field it sends as is may be left out, so nil keeps it.
	var blockedMessage orchd.Optional[string]
	if p.blockedCount > 0 {
		blockedMessage = p.blockedMessage
	}
	usage := orchd.PatchReset[orchd.ContextUse]()
	if p.State.Context != nil {
		usage = orchd.PatchSet(orchd.ContextUse{Tokens: p.State.Context.Tokens, Percent: p.State.Context.Percent.PatchOrKeep()})
	}
	patch := orchd.StatusPatch{
		State:          state,
		LastError:      p.State.LastError.PatchOrReset(),
		Model:          orchd.PatchSetOrReset(p.State.Model),
		Thinking:       p.State.Thinking.PatchOrKeep(),
		Task:           p.State.Task.PatchOrKeep(),
		DispatchId:     p.State.DispatchID.PatchOrKeep(),
		LastText:       p.State.LastText.PatchOrKeep(),
		CurrentFile:    p.State.CurrentFile.PatchOrKeep(),
		FilesTouched:   orchd.PatchSet(p.State.FilesTouched),
		Tokens:         orchd.PatchSet(p.State.Tokens),
		Cost:           orchd.PatchSet(p.State.Cost),
		Context:        usage,
		Turns:          orchd.PatchSet(p.State.Turns),
		SessionPath:    p.State.SessionPath.PatchOrKeep(),
		SessionId:      p.State.SessionID.PatchOrKeep(),
		Project:        p.State.Project.PatchOrReset(),
		ExtensionHash:  orchd.PatchSet(p.options.extensionHash),
		StartedAt:      p.State.StartedAt.PatchOrReset(),
		FinishedAt:     p.State.FinishedAt.PatchOrReset(),
		BlockedMessage: blockedMessage.PatchOrReset(),
	}
	_, err := p.options.daemon.ReportStatus(ctx, p.State.Key, patch)
	return err
}

// writeResult reports one settled turn to orchd.
func (p *agentPresence) writeResult(ctx context.Context, text string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.State.Key == "" {
		return nil
	}
	finished := p.State.FinishedAt
	if !finished.Set {
		finished = orchd.Some(float64(p.options.now().UnixMilli()))
	}
	result := orchd.ResultReport{Text: text, DispatchId: p.State.DispatchID.PatchOrKeep(), Task: p.State.Task.PatchOrKeep(), Model: orchd.PatchSetOrKeep(p.State.Model), Thinking: p.State.Thinking.PatchOrKeep(), Tokens: orchd.PatchSet(p.State.Tokens), Cost: orchd.PatchSet(p.State.Cost), Turns: orchd.PatchSet(p.State.Turns), SessionPath: p.State.SessionPath.PatchOrKeep(), FinishedAt: finished.Value}
	_, err := p.options.daemon.ReportResult(ctx, p.State.Key, result)
	return err
}

// updateSessionRef reads the session file and id from the harness context.
func (p *agentPresence) updateSessionRef(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.options.getSessionFile != nil {
		if path := p.options.getSessionFile(ctx); path.Set {
			if file := util.SessionFilePath(path.Value); file != "" {
				p.State.SessionPath = orchd.Some(file)
			}
		}
	}
	if p.options.getSessionID != nil {
		if id := p.options.getSessionID(ctx); id.Set && id.Value != "" {
			p.State.SessionID = id
		}
	}
}

// updateModel refreshes the model and thinking level from the harness.
func (p *agentPresence) updateModel(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.options.getModel != nil {
		if model := p.options.getModel(ctx); model != nil {
			p.State.Model = &orchd.ModelRef{Provider: model.Provider, Id: string(model.ID)}
		}
	}
	if p.options.getThinkingLevel != nil {
		if level := p.options.getThinkingLevel(); level != nil {
			text := string(*level)
			p.State.Thinking = orchd.Some(text)
		}
	}
}

// updateContextUsage reconciles the durable session branch and context usage.
func (p *agentPresence) updateContextUsage(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.options.getContextUsage != nil {
		if usage := p.options.getContextUsage(ctx); usage != nil && usage.Tokens.Set {
			p.State.Context = &presenceContext{Tokens: usage.Tokens.Value, Percent: usage.Percent}
		}
	}
	if p.options.getBranch == nil {
		return
	}
	var tally branchTally
	for _, raw := range p.options.getBranch(ctx) {
		tally.tallyEntry(raw)
	}
	if tally.hasUsage {
		p.applyUsageTotals(tally)
	}
	if js.Trim(tally.latest) != "" {
		p.recordLatestText(tally.latest)
	}
	if p.State.State == orchd.AgentStateWorking && p.options.isIdle != nil && p.options.isIdle(ctx) {
		p.finishIdleWork(tally.latest)
		p.State.FinishedAt = orchd.Some(float64(p.options.now().UnixMilli()))
	}
}

// branchTally accumulates the assistant messages on a session branch.
type branchTally struct {
	input, output, cacheRead, cacheWrite float64
	hasUsage                             bool
	latest                               string
}

// tallyEntry adds one session branch entry to the tally.
func (t *branchTally) tallyEntry(raw json.RawMessage) {
	var entry struct {
		Type    string          `json:"type"`
		Message json.RawMessage `json:"message"`
	}
	if json.Unmarshal(raw, &entry) != nil || entry.Type != "message" {
		return
	}
	var message struct {
		Role    string              `json:"role"`
		Content json.RawMessage     `json:"content"`
		Usage   *types.SessionUsage `json:"usage"`
	}
	if json.Unmarshal(entry.Message, &message) != nil || message.Role != "assistant" {
		return
	}
	body := extractText(message.Content)
	if js.Trim(body) != "" {
		t.latest = body
	}
	if message.Usage == nil {
		return
	}
	t.hasUsage = true
	t.input += usageCount(message.Usage.Input)
	t.output += usageCount(message.Usage.Output)
	t.cacheRead += usageCount(message.Usage.CacheRead)
	t.cacheWrite += usageCount(message.Usage.CacheWrite)
}

// applyUsageTotals raises the presence token counts to the branch totals.
func (p *agentPresence) applyUsageTotals(t branchTally) {
	var cost float64
	p.State.Tokens.Input = max(p.State.Tokens.Input, t.input)
	p.State.Tokens.Output = max(p.State.Tokens.Output, t.output)
	p.State.Tokens.CacheRead = max(p.State.Tokens.CacheRead, t.cacheRead)
	p.State.Tokens.CacheWrite = max(p.State.Tokens.CacheWrite, t.cacheWrite)
	p.State.Cost = max(p.State.Cost, cost)
}

// recordLatestText stores the latest assistant text in full and clipped form.
func (p *agentPresence) recordLatestText(latest string) {
	p.lastFull = orchd.Some(latest)
	p.runFull = orchd.Some(latest)
	clipped := text.Truncate(latest, last_text_max)
	p.State.LastText = orchd.Some(clipped)
}

// finishIdleWork moves a working agent to done or idle once its session goes idle.
func (p *agentPresence) finishIdleWork(latest string) {
	if js.Trim(latest) != "" {
		p.State.State = orchd.AgentStateDone
	} else {
		p.State.State = orchd.AgentStateIdle
	}
}

// usageCount is a reported token count, zero when the session did not report it.
func usageCount(count orchd.Optional[float64]) float64 {
	if !count.Set {
		return 0
	}
	return count.Value
}

// stopPresence detaches this session from orchd.
func (p *agentPresence) stopPresence() { p.options.daemon.Detach() }

// forgetKey drops a key orchd no longer recognizes so the session can identify again.
func (p *agentPresence) forgetKey(ctx context.Context) error {
	p.options.daemon.Detach()
	p.mu.Lock()
	p.State.Key = ""
	last := p.lastCtx
	p.mu.Unlock()
	if last != nil {
		return p.initPresence(ctx, last)
	}
	return nil
}

// routeDelivery applies one message delivered by orchd and acknowledges it.
func (p *agentPresence) routeDelivery(ctx context.Context, delivery types.BridgeDelivery) error {
	message, err := decodeDeliveryPayload(delivery.Message)
	if err != nil {
		return err
	}
	if message.Action == deliveryAbort {
		return nil
	}
	if p.options.daemon.IsAcked(delivery.Id) {
		_, err := p.options.daemon.PostAck(ctx, types.DeliveryId(delivery.Id))
		return err
	}
	switch message.Action {
	case deliveryDispatch, deliveryMessage:
		p.deliverUserMessage(types.DeliveryId(delivery.Id), message.Text)
	case deliveryModel:
		if err := p.modelControl.ApplyControlCommand(message.Model, delivery.Id); err != nil {
			return err
		}
	case deliveryAnswer:
		if !p.settleAnswer(types.DeliveryId(delivery.Id), message.QuestionID, message.Text) {
			return nil
		}
	default:
		return nil
	}
	p.options.daemon.MarkAcked(delivery.Id)
	_, err = p.options.daemon.PostAck(ctx, types.DeliveryId(delivery.Id))
	if err != nil {
		return err
	}
	return p.writeStatus(ctx)
}

// deliveryAction is an action carried by one bridge message.
type deliveryAction string

const (
	deliveryAbort    deliveryAction = "abort"
	deliveryDispatch deliveryAction = "dispatch"
	deliveryMessage  deliveryAction = "message"
	deliveryModel    deliveryAction = "model"
	deliveryAnswer   deliveryAction = "answer"
)

// UnmarshalJSON rejects actions the agent does not know how to handle.
func (a *deliveryAction) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch action := deliveryAction(value); action {
	case deliveryAbort, deliveryDispatch, deliveryMessage, deliveryModel, deliveryAnswer:
		*a = action
		return nil
	default:
		return fmt.Errorf("unknown delivery action %q", value)
	}
}

// deliveryPayload is the action carried by one bridge message.
type deliveryPayload struct {
	Action     deliveryAction   `json:"action"`
	Text       string           `json:"text"`
	Model      string           `json:"model"`
	QuestionID types.QuestionId `json:"questionId"`
}

// decodeDeliveryPayload reads the action fields out of a bridge message.
func decodeDeliveryPayload(raw orchd.BridgeMessage) (deliveryPayload, error) {
	var message deliveryPayload
	encoded, err := json.Marshal(raw)
	if err != nil {
		return message, err
	}
	if err := json.Unmarshal(encoded, &message); err != nil {
		return message, err
	}
	return message, nil
}

// deliverUserMessage records a delivered user message and sends it to the harness.
func (p *agentPresence) deliverUserMessage(deliveryID types.DeliveryId, text string) {
	p.mu.Lock()
	p.deliveredID = orchd.Some(string(deliveryID))
	p.deliveredText = orchd.Some(text)
	p.State.MessagesReceived++
	harnessCtx := p.lastCtx
	p.mu.Unlock()
	idle := true
	if harnessCtx != nil && p.options.isIdle != nil {
		idle = p.options.isIdle(harnessCtx)
	}
	if p.options.sendUserMessage != nil {
		var opts *types.HarnessSendOptions
		if !idle {
			mode := types.HarnessDeliveryModeSteer
			opts = &types.HarnessSendOptions{DeliverAs: orchd.Some(mode)}
		}
		p.options.sendUserMessage(text, opts)
	}
}

// settleAnswer resolves the waiter when the answer matches its question.
func (p *agentPresence) settleAnswer(deliveryID types.DeliveryId, questionID types.QuestionId, answer string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	waiter := p.pendingAnswer
	if waiter == nil || waiter.questionID != questionID {
		return false
	}
	waiter.deliveryID, waiter.text = deliveryID, answer
	close(waiter.done)
	p.pendingAnswer = nil
	return true
}

// waitAnswer waits for the answer to questionID or for ctx to be cancelled.
func (p *agentPresence) waitAnswer(ctx context.Context, questionID types.QuestionId) (string, string, error) {
	waiter := &presenceAnswer{questionID: questionID, done: make(chan struct{})}
	p.mu.Lock()
	if p.pendingAnswer != nil {
		p.pendingAnswer.err = context.Canceled
		close(p.pendingAnswer.done)
	}
	p.pendingAnswer = waiter
	p.mu.Unlock()
	select {
	case <-ctx.Done():
		p.mu.Lock()
		if p.pendingAnswer == waiter {
			p.pendingAnswer = nil
		}
		p.mu.Unlock()
		return "", "", ctx.Err()
	case <-waiter.done:
		return string(waiter.deliveryID), waiter.text, waiter.err
	}
}
