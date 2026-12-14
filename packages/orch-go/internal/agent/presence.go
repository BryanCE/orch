package agent

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// last_text_max is the maximum number of code units retained for the latest assistant text.
const last_text_max = 400

// IsAssistantMessageLike reports whether value has the shape of an assistant message.
func IsAssistantMessageLike(value json.RawMessage) bool {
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
	if usage, ok := object["usage"]; ok && string(usage) != "null" {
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
			var number float64
			if json.Unmarshal(raw, &number) != nil {
				var cost map[string]json.RawMessage
				if json.Unmarshal(raw, &cost) != nil || cost == nil {
					return false
				}
				if total, exists := cost["total"]; exists && string(total) != "null" {
					if json.Unmarshal(total, &number) != nil {
						return false
					}
				}
			}
		}
	}
	for _, key := range []string{"stopReason", "errorMessage"} {
		if raw, ok := object[key]; ok && string(raw) != "null" {
			var value string
			if json.Unmarshal(raw, &value) != nil {
				return false
			}
		}
	}
	return true
}

// ExtractText returns text from a string or the text blocks of an array.
func ExtractText(content json.RawMessage) string {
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
	Agent            string               `json:"agent"`
	Key              string               `json:"key"`
	Label            *string              `json:"label"`
	TabLabel         *string              `json:"tabLabel"`
	Cwd              string               `json:"cwd"`
	Project          *string              `json:"project,omitempty"`
	State            orchd.AgentState     `json:"state"`
	LastError        *string              `json:"lastError,omitempty"`
	Model            *orchd.ModelRef      `json:"model,omitempty"`
	Thinking         *string              `json:"thinking,omitempty"`
	LastTool         *string              `json:"lastTool,omitempty"`
	Task             *string              `json:"task,omitempty"`
	DispatchID       *string              `json:"dispatchId,omitempty"`
	LastText         *string              `json:"lastText,omitempty"`
	CurrentFile      *string              `json:"currentFile,omitempty"`
	FilesTouched     []string             `json:"filesTouched"`
	Tokens           orchd.ReportedTokens `json:"tokens"`
	Cost             float64              `json:"cost"`
	Context          *presenceContext     `json:"context,omitempty"`
	Turns            float64              `json:"turns"`
	SessionPath      *string              `json:"sessionPath,omitempty"`
	SessionID        *string              `json:"sessionId,omitempty"`
	StartedAt        *float64             `json:"startedAt,omitempty"`
	FinishedAt       *float64             `json:"finishedAt,omitempty"`
	UpdatedAt        float64              `json:"updatedAt"`
	MessagesReceived int                  `json:"messagesReceived"`
	Asking           *presenceQuestion    `json:"asking,omitempty"`
}

// presenceContext records the current context usage.
type presenceContext struct {
	Tokens  float64  `json:"tokens"`
	Percent *float64 `json:"percent,omitempty"`
}

// presenceQuestion is a question awaiting an answer.
type presenceQuestion struct {
	Question string `json:"question"`
	ID       string `json:"id"`
	TS       string `json:"ts"`
}

// presenceOptions supplies the harness, daemon, and machine operations used by presence.
type presenceOptions struct {
	Identity         types.HarnessIdentity
	ExtensionHash    string
	Daemon           types.DaemonLink
	Now              func() time.Time
	Pid              int
	Getenv           func(string) string
	Cwd              string
	Project          *string
	HasUI            func(types.HarnessContext) bool
	IsIdle           func(types.HarnessContext) bool
	GetModel         func(types.HarnessContext) *types.HarnessResolvedModel
	GetSessionFile   func(types.HarnessContext) *string
	GetSessionID     func(types.HarnessContext) *string
	GetBranch        func(types.HarnessContext) []json.RawMessage
	GetContextUsage  func(types.HarnessContext) *types.HarnessContextUsage
	GetThinkingLevel func() *types.ThinkingLevel
	SendUserMessage  func(string, *types.HarnessSendOptions)
	SetModel         func(types.HarnessResolvedModel) error
	SetThinkingLevel func(types.ThinkingLevel)
	FindModel        findRegistryModel
}

type presenceAnswer struct {
	questionID string
	deliveryID string
	text       string
	done       chan struct{}
	err        error
}

// agentPresence is the live presence binding returned by createAgentPresence.
type agentPresence struct {
	mu             sync.Mutex
	options        presenceOptions
	State          agentPresenceState
	BlockedCount   int
	BlockedMessage *string
	LastFull       *string
	RunFull        *string
	DeliveredID    *string
	DeliveredText  *string
	LastCtx        types.HarnessContext
	Identifying    bool
	PendingAnswer  *presenceAnswer
	ModelControl   ModelControl
}

// createAgentPresence creates the extension host's binding to the live presence record.
func createAgentPresence(options presenceOptions) *agentPresence {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Getenv == nil {
		options.Getenv = func(string) string { return "" }
	}
	state := agentPresenceState{Agent: options.Identity.AgentID, Cwd: options.Cwd, Project: options.Project, State: orchd.AgentStateIdle, FilesTouched: []string{}, UpdatedAt: float64(options.Now().UnixMilli()), Tokens: orchd.ReportedTokens{}}
	presence := &agentPresence{options: options, State: state}
	presence.ModelControl = createModelControl(modelControlDeps{Find: options.FindModel, SetModel: func(model resolvedModel) error {
		if options.SetModel == nil {
			return nil
		}
		return options.SetModel(types.HarnessResolvedModel(model))
	}, GetThinkingLevel: options.GetThinkingLevel, SetThinkingLevel: options.SetThinkingLevel, ReportOutcome: func(outcome types.ControlOutcome) error {
		_, err := options.Daemon.PostControlOutcome(context.Background(), types.ControlOutcomeReport{ControlOutcome: outcome, Key: presence.State.Key})
		return err
	}, RefreshPresence: func() {
		presence.mu.Lock()
		defer presence.mu.Unlock()
		_ = presence.writeStatusLocked(context.Background())
	}})
	return presence
}

// SetLastCtx stores the context used by later deliveries.
func (p *agentPresence) SetLastCtx(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.LastCtx = ctx
}

// InitPresence starts identification when this session is ready to be announced.
func (p *agentPresence) InitPresence(ctx context.Context, harness types.HarnessContext) error {
	p.mu.Lock()
	p.LastCtx = harness
	if p.State.Key != "" || p.Identifying {
		p.mu.Unlock()
		return nil
	}
	credential, credentialErr := launch.LaunchCredentialValue(p.options.Getenv)
	if credentialErr != nil {
		p.mu.Unlock()
		return credentialErr
	}
	if credential == nil && p.options.HasUI != nil && !p.options.HasUI(harness) {
		p.mu.Unlock()
		return nil
	}
	p.Identifying = true
	p.mu.Unlock()
	sessionID := (*string)(nil)
	if p.options.GetSessionID != nil {
		sessionID = p.options.GetSessionID(harness)
	}
	key, err := p.options.Daemon.Identify(ctx, p.options.Identity.AgentID, sessionID)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Identifying = false
	if err != nil || key == nil || p.State.Key != "" {
		return err
	}
	p.State.Key = *key
	p.options.Daemon.Attach(*key, func(delivery types.BridgeDelivery) { _ = p.RouteDelivery(context.Background(), delivery) }, func() { _ = p.ForgetKey(context.Background()) })
	if err := p.writeStatusLocked(ctx); err != nil {
		return err
	}
	go func() { _ = p.LoadName(context.Background()) }()
	return nil
}

// OwnPresenceKey initializes presence and returns this session's current key.
func (p *agentPresence) OwnPresenceKey(ctx context.Context, harness types.HarnessContext) (string, error) {
	if err := p.InitPresence(ctx, harness); err != nil {
		return "", err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.State.Key, nil
}

// LoadName loads orch's recorded display name when a pane label has not arrived first.
func (p *agentPresence) LoadName(ctx context.Context) error {
	credential := identity.CallerCredential(p.options.Getenv)
	credential.Pid = p.options.Pid
	data, err := json.Marshal(struct {
		Caller identity.CallerCredentialData `json:"caller"`
	}{credential})
	if err != nil {
		return err
	}
	response, err := p.options.Daemon.Ask(ctx, types.RpcMethod("self"), data)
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
	if result.View != nil && p.State.Label == nil {
		p.State.Label = &result.View.Name
	}
	return nil
}

// DispatchIDFor returns the delivered dispatch id for matching prompt text.
func (p *agentPresence) DispatchIDFor(prompt string) *string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.DeliveredID != nil && p.DeliveredText != nil && js.Trim(*p.DeliveredText) == js.Trim(prompt) {
		return p.DeliveredID
	}
	return nil
}

// WriteStatus reports the current presence state to orchd.
func (p *agentPresence) WriteStatus(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.writeStatusLocked(ctx)
}
func (p *agentPresence) writeStatusLocked(ctx context.Context) error {
	if p.State.Key == "" {
		return nil
	}
	p.State.UpdatedAt = float64(p.options.Now().UnixMilli())
	state := p.State.State
	if p.BlockedCount > 0 {
		state = orchd.AgentStateBlocked
	}
	// Mirrors writeStatus in presence.ts field by field: a field TypeScript sends as `x ?? null` is
	// always stated, so nil resets it; a field it sends as is may be left out, so nil keeps it.
	var blockedMessage *string
	if p.BlockedCount > 0 {
		blockedMessage = p.BlockedMessage
	}
	usage := orchd.PatchReset[orchd.ContextUse]()
	if p.State.Context != nil {
		usage = orchd.PatchSet(orchd.ContextUse{Tokens: p.State.Context.Tokens, Percent: orchd.PatchSetOrKeep(p.State.Context.Percent)})
	}
	patch := orchd.StatusPatch{
		State:          &state,
		LastError:      orchd.PatchSetOrReset(p.State.LastError),
		Model:          orchd.PatchSetOrReset(p.State.Model),
		Thinking:       orchd.PatchSetOrKeep(p.State.Thinking),
		Task:           orchd.PatchSetOrKeep(p.State.Task),
		DispatchId:     orchd.PatchSetOrKeep(p.State.DispatchID),
		LastText:       orchd.PatchSetOrKeep(p.State.LastText),
		CurrentFile:    orchd.PatchSetOrKeep(p.State.CurrentFile),
		FilesTouched:   orchd.PatchSet(p.State.FilesTouched),
		Tokens:         orchd.PatchSet(p.State.Tokens),
		Cost:           orchd.PatchSet(p.State.Cost),
		Context:        usage,
		Turns:          orchd.PatchSet(p.State.Turns),
		SessionPath:    orchd.PatchSetOrKeep(p.State.SessionPath),
		SessionId:      orchd.PatchSetOrKeep(p.State.SessionID),
		Project:        orchd.PatchSetOrReset(p.State.Project),
		ExtensionHash:  orchd.PatchSet(p.options.ExtensionHash),
		StartedAt:      orchd.PatchSetOrReset(p.State.StartedAt),
		FinishedAt:     orchd.PatchSetOrReset(p.State.FinishedAt),
		BlockedMessage: orchd.PatchSetOrReset(blockedMessage),
	}
	_, err := p.options.Daemon.ReportStatus(ctx, p.State.Key, patch)
	return err
}

// WriteResult reports one settled turn to orchd.
func (p *agentPresence) WriteResult(ctx context.Context, text string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.State.Key == "" {
		return nil
	}
	finished := p.State.FinishedAt
	if finished == nil {
		value := float64(p.options.Now().UnixMilli())
		finished = &value
	}
	result := orchd.ResultReport{Text: text, DispatchId: orchd.PatchSetOrKeep(p.State.DispatchID), Task: orchd.PatchSetOrKeep(p.State.Task), Model: orchd.PatchSetOrKeep(p.State.Model), Thinking: orchd.PatchSetOrKeep(p.State.Thinking), Tokens: orchd.PatchSet(p.State.Tokens), Cost: orchd.PatchSet(p.State.Cost), Turns: orchd.PatchSet(p.State.Turns), SessionPath: orchd.PatchSetOrKeep(p.State.SessionPath), FinishedAt: *finished}
	_, err := p.options.Daemon.ReportResult(ctx, p.State.Key, result)
	return err
}

// UpdateSessionRef reads the session file and id from the harness context.
func (p *agentPresence) UpdateSessionRef(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.options.GetSessionFile != nil {
		if path := p.options.GetSessionFile(ctx); path != nil {
			if file := util.SessionFilePath(*path); file != "" {
				p.State.SessionPath = &file
			}
		}
	}
	if p.options.GetSessionID != nil {
		if id := p.options.GetSessionID(ctx); id != nil && *id != "" {
			p.State.SessionID = id
		}
	}
}

// UpdateModel refreshes the model and thinking level from the harness.
func (p *agentPresence) UpdateModel(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.options.GetModel != nil {
		if model := p.options.GetModel(ctx); model != nil {
			p.State.Model = &orchd.ModelRef{Provider: model.Provider, Id: model.ID}
		}
	}
	if p.options.GetThinkingLevel != nil {
		if level := p.options.GetThinkingLevel(); level != nil {
			text := string(*level)
			p.State.Thinking = &text
		}
	}
}

// UpdateContextUsage reconciles the durable session branch and context usage.
func (p *agentPresence) UpdateContextUsage(ctx types.HarnessContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.options.GetContextUsage != nil {
		if usage := p.options.GetContextUsage(ctx); usage != nil && usage.Tokens != nil {
			p.State.Context = &presenceContext{Tokens: *usage.Tokens, Percent: usage.Percent}
		}
	}
	if p.options.GetBranch == nil {
		return
	}
	var input, output, cacheRead, cacheWrite, cost float64
	hasUsage := false
	latest := ""
	for _, raw := range p.options.GetBranch(ctx) {
		var entry struct {
			Type    string          `json:"type"`
			Message json.RawMessage `json:"message"`
		}
		if json.Unmarshal(raw, &entry) != nil || entry.Type != "message" {
			continue
		}
		var message struct {
			Role    string              `json:"role"`
			Content json.RawMessage     `json:"content"`
			Usage   *types.SessionUsage `json:"usage"`
		}
		if json.Unmarshal(entry.Message, &message) != nil || message.Role != "assistant" {
			continue
		}
		body := ExtractText(message.Content)
		if js.Trim(body) != "" {
			latest = body
		}
		if message.Usage == nil {
			continue
		}
		hasUsage = true
		input += usageCount(message.Usage.Input)
		output += usageCount(message.Usage.Output)
		cacheRead += usageCount(message.Usage.CacheRead)
		cacheWrite += usageCount(message.Usage.CacheWrite)
	}
	if hasUsage {
		p.State.Tokens.Input = max(p.State.Tokens.Input, input)
		p.State.Tokens.Output = max(p.State.Tokens.Output, output)
		p.State.Tokens.CacheRead = max(p.State.Tokens.CacheRead, cacheRead)
		p.State.Tokens.CacheWrite = max(p.State.Tokens.CacheWrite, cacheWrite)
		p.State.Cost = max(p.State.Cost, cost)
	}
	if js.Trim(latest) != "" {
		p.LastFull = &latest
		p.RunFull = &latest
		clipped := text.Truncate(latest, last_text_max)
		p.State.LastText = &clipped
	}
	if p.State.State == orchd.AgentStateWorking && p.options.IsIdle != nil && p.options.IsIdle(ctx) {
		if js.Trim(latest) != "" {
			p.State.State = orchd.AgentStateDone
		} else {
			p.State.State = orchd.AgentStateIdle
		}
		finished := float64(p.options.Now().UnixMilli())
		p.State.FinishedAt = &finished
	}
}

// usageCount is a reported token count, zero when the session did not report it.
func usageCount(count *float64) float64 {
	if count == nil {
		return 0
	}
	return *count
}

// StopPresence detaches this session from orchd.
func (p *agentPresence) StopPresence() { p.options.Daemon.Detach() }

// ForgetKey drops a key orchd no longer recognizes so the session can identify again.
func (p *agentPresence) ForgetKey(ctx context.Context) error {
	p.options.Daemon.Detach()
	p.mu.Lock()
	p.State.Key = ""
	last := p.LastCtx
	p.mu.Unlock()
	if last != nil {
		return p.InitPresence(ctx, last)
	}
	return nil
}

// RouteDelivery applies one message delivered by orchd and acknowledges it.
func (p *agentPresence) RouteDelivery(ctx context.Context, delivery types.BridgeDelivery) error {
	var message struct {
		Action     string `json:"action"`
		Text       string `json:"text"`
		Model      string `json:"model"`
		QuestionID string `json:"questionId"`
	}
	encoded, err := json.Marshal(delivery.Message)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(encoded, &message); err != nil {
		return err
	}
	if message.Action == "abort" {
		return nil
	}
	if p.options.Daemon.IsAcked(delivery.Id) {
		_, err := p.options.Daemon.PostAck(ctx, delivery.Id)
		return err
	}
	switch message.Action {
	case "dispatch", "message":
		text := message.Text
		p.mu.Lock()
		p.DeliveredID = &delivery.Id
		p.DeliveredText = &text
		p.State.MessagesReceived++
		harnessCtx := p.LastCtx
		p.mu.Unlock()
		idle := true
		if harnessCtx != nil && p.options.IsIdle != nil {
			idle = p.options.IsIdle(harnessCtx)
		}
		if p.options.SendUserMessage != nil {
			var opts *types.HarnessSendOptions
			if !idle {
				mode := types.HarnessDeliveryModeSteer
				opts = &types.HarnessSendOptions{DeliverAs: &mode}
			}
			p.options.SendUserMessage(text, opts)
		}
	case "model":
		if err := p.ModelControl.ApplyControlCommand(message.Model, delivery.Id); err != nil {
			return err
		}
	case "answer":
		p.mu.Lock()
		waiter := p.PendingAnswer
		if waiter == nil || waiter.questionID != message.QuestionID {
			p.mu.Unlock()
			return nil
		}
		waiter.deliveryID = delivery.Id
		waiter.text = message.Text
		close(waiter.done)
		p.PendingAnswer = nil
		p.mu.Unlock()
	default:
		return nil
	}
	p.options.Daemon.MarkAcked(delivery.Id)
	_, err = p.options.Daemon.PostAck(ctx, delivery.Id)
	if err != nil {
		return err
	}
	return p.WriteStatus(ctx)
}

// SettleAnswer resolves the waiter when the answer matches its question.
func (p *agentPresence) SettleAnswer(deliveryID string, questionID, answer string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	waiter := p.PendingAnswer
	if waiter == nil || waiter.questionID != questionID {
		return false
	}
	waiter.deliveryID, waiter.text = deliveryID, answer
	close(waiter.done)
	p.PendingAnswer = nil
	return true
}

// WaitAnswer waits for the answer to questionID or for ctx to be cancelled.
func (p *agentPresence) WaitAnswer(ctx context.Context, questionID string) (string, string, error) {
	waiter := &presenceAnswer{questionID: questionID, done: make(chan struct{})}
	p.mu.Lock()
	if p.PendingAnswer != nil {
		p.PendingAnswer.err = context.Canceled
		close(p.PendingAnswer.done)
	}
	p.PendingAnswer = waiter
	p.mu.Unlock()
	select {
	case <-ctx.Done():
		p.mu.Lock()
		if p.PendingAnswer == waiter {
			p.PendingAnswer = nil
		}
		p.mu.Unlock()
		return "", "", ctx.Err()
	case <-waiter.done:
		return waiter.deliveryID, waiter.text, waiter.err
	}
}
