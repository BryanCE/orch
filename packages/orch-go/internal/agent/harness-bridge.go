// The in-agent wiring every harness with an extension host gets: pane HUD state, the presence
// binding, and the tool layer. The orchestrator seat is the composition root's.
//
// This file names no harness. What a harness calls itself and which event means
// "this run settled" arrive as its identity, so adding one is a composition root
// that passes different values, never a second copy of this wiring, which is the
// pair code CLAUDE.md Rule 9 forbids.
package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// hashLength is the number of hex characters kept from the extension file digest.
const hashLength = 12

// HashExtensionFile is the digest of the extension file. It must stay byte-identical to
// computeCodeHash in src/daemon/lifecycle.ts; doctor compares the two.
func HashExtensionFile(file string) (string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])[:hashLength], nil
}

// harnessBridge is what a composition root gets back from RegisterHarnessBridge.
type harnessBridge struct {
	presence *AgentPresence
	worker   bool
}

// OwnKey is the key this session reports under, or nil until it has one.
func (b harnessBridge) OwnKey() *string {
	b.presence.mu.Lock()
	defer b.presence.mu.Unlock()
	if b.presence.State.Key == "" {
		return nil
	}
	key := b.presence.State.Key
	return &key
}

// Worker reports whether this session was launched as a worker.
func (b harnessBridge) Worker() bool { return b.worker }

// compactionHarness shows a harness's turn-end event to the compaction watcher.
type compactionHarness struct{ harness types.HarnessApi }

// OnTurnEnd runs the handler as each turn ends.
func (h compactionHarness) OnTurnEnd(handler func(HarnessContext)) {
	h.harness.On("turn_end", func(_ json.RawMessage, ctx types.HarnessContext) json.RawMessage {
		handler(compactionContext{ctx: ctx})
		return nil
	})
}

// compactionContext shows one harness context to the compaction watcher.
type compactionContext struct{ ctx types.HarnessContext }

// Model is the model the session runs now, or nil when it has none.
func (c compactionContext) Model() *Model {
	model := c.ctx.Model()
	if model == nil {
		return nil
	}
	return &Model{Provider: model.Provider, ID: model.ID}
}

// Compact is true: a harness context can always be asked to compact.
func (c compactionContext) Compact() bool { return true }

// Tokens is the size of the session's context now, or nil when unknown.
func (c compactionContext) Tokens() *float64 {
	usage := c.ctx.GetContextUsage()
	if usage == nil {
		return nil
	}
	return usage.Tokens
}

// RequestCompact asks the harness to compact, and calls onSettle when it finishes or fails.
func (c compactionContext) RequestCompact(onSettle func()) {
	c.ctx.Compact(types.HarnessCompactOptions{OnComplete: onSettle, OnError: func(error) { onSettle() }})
}

// compactionSettings reads the compaction point of a harness and model from the effective settings.
type compactionSettings struct{ settings types.SettingsManager }

// CompactAtTokens is the point for the agent's harness and the concrete model, or nil to keep the harness default.
func (s compactionSettings) CompactAtTokens(agentID, model string) *float64 {
	points, ok := s.settings.Effective().Workers.CompactAtTokens[agentID]
	if !ok {
		return nil
	}
	point, ok := points[model]
	if !ok {
		return nil
	}
	value := float64(point)
	return &value
}

// RegisterHarnessBridge binds one harness session to orch: its pane, its presence, its tools.
func RegisterHarnessBridge(ctx context.Context, getenv func(string) string, harness types.HarnessApi, identity types.HarnessIdentity, extensionHash string, orchDir types.OrchDir, settings types.SettingsManager) (types.HarnessBridge, error) {
	// This bridge knows no plexer. What its environment composes was decided by
	// orch at spawn and stamped into the launch env; what its environment KNOWS is
	// answered by orchd, the one process that talks to a plexer at all.
	environment := session.AgentEnvironment(getenv)
	daemon := CreateDaemonLink(orchDir, settings)

	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	project := util.ProjectRoot(getenv, cwd)
	var presence *AgentPresence
	setModel := func(model types.HarnessResolvedModel) error {
		_, err := harness.SetModel(model)
		return err
	}
	// The registry is the last context's own, so a model resolves against the session that runs it.
	findModel := func(provider, id string) *ResolvedModel {
		presence.mu.Lock()
		last := presence.LastCtx
		presence.mu.Unlock()
		if last == nil {
			return nil
		}
		found := last.ModelRegistry().Find(provider, id)
		if found == nil {
			return nil
		}
		return &ResolvedModel{Provider: found.Provider, ID: found.ID}
	}
	presence = CreateAgentPresence(PresenceOptions{
		Identity:         identity,
		ExtensionHash:    extensionHash,
		Daemon:           daemon,
		Pid:              os.Getpid(),
		Getenv:           getenv,
		Cwd:              cwd,
		Project:          &project,
		HasUI:            func(c types.HarnessContext) bool { return c.HasUI() },
		IsIdle:           func(c types.HarnessContext) bool { return c.IsIdle() },
		GetModel:         func(c types.HarnessContext) *types.HarnessResolvedModel { return c.Model() },
		GetSessionFile:   func(c types.HarnessContext) *string { return c.SessionManager().GetSessionFile() },
		GetSessionID:     func(c types.HarnessContext) *string { return c.SessionManager().GetSessionID() },
		GetBranch:        func(c types.HarnessContext) []json.RawMessage { return c.SessionManager().GetBranch() },
		GetContextUsage:  func(c types.HarnessContext) *types.HarnessContextUsage { return c.GetContextUsage() },
		GetThinkingLevel: harness.GetThinkingLevel,
		SendUserMessage:  harness.SendUserMessage,
		SetModel:         setModel,
		SetThinkingLevel: func(level types.ThinkingLevel) { harness.SetThinkingLevel(level, nil) },
		FindModel:        findModel,
	})

	refreshLabels := func() error {
		if !environment.Labels {
			return nil
		}
		params, err := json.Marshal(map[string]string{"id": identity.AgentID})
		if err != nil {
			return err
		}
		answer, err := daemon.Ask(ctx, "environment-labels", params)
		if err != nil {
			return err
		}
		if len(answer) == 0 || string(answer) == "null" {
			return nil
		}
		var labels struct {
			Label    *string `json:"label"`
			TabLabel *string `json:"tabLabel"`
		}
		if err := json.Unmarshal(answer, &labels); err != nil {
			return err
		}
		// A live pane label refines the name; an unlabeled pane never erases the
		// launch-stamped one.
		presence.mu.Lock()
		if labels.Label != nil && *labels.Label != "" {
			presence.State.Label = labels.Label
		}
		presence.State.TabLabel = labels.TabLabel
		presence.mu.Unlock()
		return presence.WriteStatus(ctx)
	}

	worker := policy.IsWorkerLaunch(map[string]string{policy.WorkerEnv: getenv(policy.WorkerEnv)})
	// A read-only agent keeps its harness's tools that read and orch's own.
	vocabulary := identity.Tools
	vocabulary.Reads = append(append([]string{}, identity.Tools.Reads...), policy.OrchTools...)
	var readOnly *types.ReadOnlyGate
	if gate := policy.ReadOnlyGate(map[string]string{
		policy.ReadOnlyEnvName: getenv(policy.ReadOnlyEnvName),
		policy.OutDirEnv:       getenv(policy.OutDirEnv),
	}, cwd, vocabulary); gate != nil {
		readOnly = &types.ReadOnlyGate{ReadOnly: types.ReadOnly{Out: gate.Out}, Cwd: gate.Cwd, Tools: gate.Tools}
	}
	notify := func(event types.BridgeNotification) {
		params, err := json.Marshal(event)
		if err != nil {
			return
		}
		go func() { _, _ = daemon.Ask(ctx, "notify", params) }()
	}
	onBlockedChange, err := RegisterAgentTools(harness, presence, types.AgentToolsOptions{
		Presence:      presence,
		Daemon:        daemon,
		Identity:      identity,
		Notify:        notify,
		RefreshLabels: refreshLabels,
		ReadOnly:      readOnly,
		Worker:        worker,
	}, settings)
	if err != nil {
		return nil, err
	}
	// The point is a worker setting: a session orch did not launch keeps the harness default.
	credential, err := launch.LaunchCredentialValue(getenv)
	if err != nil {
		return nil, err
	}
	if credential != nil {
		RegisterCompaction(compactionHarness{harness: harness}, identity.AgentID, compactionSettings{settings: settings})
	}

	// The environment names its own blocked signal; the bridge only listens for
	// whatever it was told. An environment that raises none names none.
	if environment.BlockedEvent != nil {
		harness.Events().On(*environment.BlockedEvent, func(data json.RawMessage) {
			var value any
			if json.Unmarshal(data, &value) != nil || !session.IsBlockedSignal(value) {
				return
			}
			var signal session.BlockedSignal
			if json.Unmarshal(data, &signal) != nil {
				return
			}
			onBlockedChange(signal.Active, signal.Label)
		})
	}
	return harnessBridge{presence: presence, worker: worker}, nil
}
