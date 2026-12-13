package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type askParams struct {
	Question string `json:"question"`
}

type askTool struct {
	presence types.AgentPresence
	daemon   types.DaemonLink
	notify   types.BridgeNotifier
}

func (tool askTool) Name() string   { return "orch_ask" }
func (tool askTool) Label() *string { label := "Ask " + policy.Term("orch"); return &label }
func (tool askTool) Description() string {
	return "Ask the " + policy.Term("orch") + " a blocking question and wait for its answer."
}
func (tool askTool) PromptSnippet() *string {
	snippet := "Ask the " + policy.Term("orch") + " a blocking decision question and wait for its answer"
	return &snippet
}
func (tool askTool) PromptGuidelines() []string {
	return []string{"Use orch_ask when blocked on a decision the " + policy.Term("orch") + " must make (ambiguous spec, missing file, risky choice) - it blocks until the " + policy.Term("orch") + " answers; do not use it for things you can verify yourself."}
}
func (askTool) Parameters() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"question":{"type":"string","description":"Decision question for the orch"}},"required":["question"]}`)
}
func (tool askTool) Execute(_ string, raw json.RawMessage, _ json.RawMessage, _ json.RawMessage, ctx types.HarnessContext) json.RawMessage {
	var params askParams
	if json.Unmarshal(raw, &params) != nil {
		return peerToolResult("no answer from " + policy.Term("orch") + " (timeout) - proceed with your best judgment and note the open question in your final reply.")
	}
	key, err := tool.presence.OwnPresenceKey(context.Background(), ctx)
	if err != nil || key == "" {
		return noOrchestratorAnswerResult()
	}
	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return noOrchestratorAnswerResult()
	}
	questionID := hex.EncodeToString(idBytes[:])
	question := text.Truncate(params.Question, 200)
	askedAt := float64(time.Now().UnixMilli())
	if err := tool.daemon.PostQuestion(context.Background(), types.AgentNotice{
		AgentId: key, AskedAt: askedAt, Notice: orchd.AgentNoticeNoticeQuestion,
		Question: question, QuestionId: questionID,
	}); err != nil {
		return noOrchestratorAnswerResult()
	}
	if tool.notify != nil {
		ts := time.Now().UTC().Format(time.RFC3339Nano)
		task := "Q: " + params.Question
		tool.notify(types.BridgeNotification{Key: key, OldState: orchd.AgentStateWorking, NewState: orchd.AgentStateAsking, Task: &task, Ts: ts})
	}
	_, answer, err := tool.presence.WaitAnswer(context.Background(), questionID)
	if err != nil {
		return noOrchestratorAnswerResult()
	}
	return peerToolResult(answer)
}

func noOrchestratorAnswerResult() json.RawMessage {
	return peerToolResult("no answer from " + policy.Term("orch") + " (timeout) - proceed with your best judgment and note the open question in your final reply.")
}

// RegisterAgentTools registers the tools for this agent's own run.
func RegisterAgentTools(harness types.HarnessApi, presence types.AgentPresence, options types.AgentToolsOptions, settings types.SettingsManager) error {
	if presence == nil {
		return fmt.Errorf("agent presence is required")
	}
	if !options.Worker {
		RegisterPeerTools(harness, presence, options.Daemon)
	} else {
		current, err := settings.Current()
		if err != nil {
			return err
		}
		if current.Fleet.WorkerPeerTools {
			RegisterPeerTools(harness, presence, options.Daemon)
		}
	}
	harness.RegisterTool(askTool{presence: presence, daemon: options.Daemon, notify: options.Notify})
	return nil
}
