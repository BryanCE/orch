package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type peerToolsPresence interface {
	OwnPresenceKey(ctx context.Context, harness types.HarnessContext) (string, error)
}

type peerTool struct {
	name             string
	label            orchd.Optional[string]
	description      string
	promptSnippet    orchd.Optional[string]
	promptGuidelines []string
	parameters       json.RawMessage
	execute          func(ctx context.Context, params json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage
}

func (tool peerTool) Name() string                          { return tool.name }
func (tool peerTool) Label() orchd.Optional[string]         { return tool.label }
func (tool peerTool) Description() string                   { return tool.description }
func (tool peerTool) PromptSnippet() orchd.Optional[string] { return tool.promptSnippet }
func (tool peerTool) PromptGuidelines() []string            { return tool.promptGuidelines }
func (tool peerTool) Parameters() json.RawMessage           { return tool.parameters }
func (tool peerTool) Execute(ctx context.Context, _ types.ToolCallId, params, _, _ json.RawMessage, harnessCtx types.HarnessContext) json.RawMessage {
	return tool.execute(ctx, params, harnessCtx)
}

type peerToolOptions struct {
	AllSpaces   bool   `json:"all_spaces"`
	Target      string `json:"target"`
	Text        string `json:"text"`
	CrossSpaces bool   `json:"cross_spaces"`
}

func peerToolEnabled(flag bool) bool {
	return flag
}

// registerPeerTools registers the commands and tools through which this agent reaches its peers.
func registerPeerTools(harness types.HarnessApi, presence peerToolsPresence, daemon types.DaemonAsker, getenv func(string) string) error {
	registerPeersCommand(harness, presence, daemon, getenv)
	registerTellCommand(harness, presence, daemon, getenv)
	orch := policy.Term("orch")
	addPeerTool(harness, "orch_agents", orch+" Agents", fmt.Sprintf("List live peer agents managed by the %s.", orch), fmt.Sprintf("Discover live %s peer agents and their compact status", orch), []string{"Use orch_agents to discover live peer agents before sending or reading peer messages."}, json.RawMessage(`{"type":"object","properties":{"all_spaces":{"type":"boolean","description":"Include agents in every space"}}}`), func(ctx context.Context, options peerToolOptions, invocation types.HarnessContext) (string, error) {
		ownKey, err := presence.OwnPresenceKey(ctx, invocation)
		if err != nil {
			return "", err
		}
		peers, err := peerSummaries(ctx, daemon, ownKey, peerToolEnabled(options.AllSpaces), getenv)
		if err != nil {
			return "", err
		}
		data, err := json.Marshal(peers)
		return string(data), err
	})

	launchValue, err := launch.LaunchCredentialValue(getenv)
	if err != nil {
		return err
	}
	if launchValue.Set {
		addPeerTool(harness, "orch_send", "Send to "+orch+" Agent", "Send a coordination message to a live peer agent.", "Send a finding or request to a live "+orch+" peer agent", []string{"Use orch_send to hand findings, requests, or coordination notes to another agent. Target \"spawner\" or the spawner's name reaches the session that spawned you."}, json.RawMessage(`{"type":"object","properties":{"target":{"type":"string","description":"Peer name, key, unique key suffix, or \\\"spawner\\\" (the session that spawned this agent)"},"text":{"type":"string","description":"Message to send"},"cross_spaces":{"type":"boolean","description":"Allow sending across spaces"}},"required":["target","text"]}`), func(ctx context.Context, options peerToolOptions, invocation types.HarnessContext) (string, error) {
			crossSpace := peerToolEnabled(options.CrossSpaces)
			ownKey, err := presence.OwnPresenceKey(ctx, invocation)
			if err != nil {
				return "", err
			}
			return sendPeerMessage(ctx, daemon, options.Target, options.Text, ownKey, crossSpace, getenv)
		})
	}
	addPeerTool(harness, "orch_read", "Read "+orch+" Agent", "Read a live peer agent's latest result or status text.", "Read a live "+orch+" peer agent's latest result or status", []string{"Use orch_read to inspect a peer agent's latest result or status text."}, json.RawMessage(`{"type":"object","properties":{"target":{"type":"string","description":"Peer name, key, unique key suffix, or \\\"spawner\\\""},"cross_spaces":{"type":"boolean","description":"Allow reading across spaces"}},"required":["target"]}`), func(ctx context.Context, options peerToolOptions, invocation types.HarnessContext) (string, error) {
		return readPeerAgent(ctx, presence, daemon, options, invocation, getenv)
	})
	return nil
}

// registerPeersCommand registers the /peers command, which lists the live peer agents.
func registerPeersCommand(harness types.HarnessApi, presence peerToolsPresence, daemon types.DaemonAsker, getenv func(string) string) {
	harness.RegisterCommand("peers", types.HarnessCommandOptions{
		Description: orchd.Some("List live orch peer agents"),
		Handler: func(ctx context.Context, _ *string, invocation types.HarnessContext) error {
			// This work must finish even after the slash-command request ends.
			requestCtx := context.WithoutCancel(ctx)
			go func() {
				ownKey, err := presence.OwnPresenceKey(requestCtx, invocation)
				if err != nil {
					invocation.Notify("no live peers", types.HarnessNoticeLevelInfo)
					return
				}
				peers, err := peerSummaries(requestCtx, daemon, ownKey, false, getenv)
				if err != nil || len(peers) == 0 {
					invocation.Notify("no live peers", types.HarnessNoticeLevelInfo)
					return
				}
				invocation.Notify(formatPeerLines(peers), types.HarnessNoticeLevelInfo)
			}()
			return nil
		},
	})
}

// registerTellCommand registers the /tell command, which sends a message to one peer agent.
func registerTellCommand(harness types.HarnessApi, presence peerToolsPresence, daemon types.DaemonAsker, getenv func(string) string) {
	harness.RegisterCommand("tell", types.HarnessCommandOptions{
		Description: orchd.Some("Send a message to a peer agent: /tell <target> <message>"),
		Handler: func(ctx context.Context, args *string, invocation types.HarnessContext) error {
			input := ""
			if args != nil {
				input = *args
			}
			parts := js.Fields(input)
			if len(parts) < 2 {
				invocation.Notify("error: usage /tell <target> <message>", types.HarnessNoticeLevelError)
				return nil
			}
			// This work must finish even after the slash-command request ends.
			requestCtx := context.WithoutCancel(ctx)
			go func() {
				ownKey, err := presence.OwnPresenceKey(requestCtx, invocation)
				if err != nil {
					invocation.Notify("error: unable to send peer message", types.HarnessNoticeLevelError)
					return
				}
				result, err := sendPeerMessage(requestCtx, daemon, parts[0], strings.Join(parts[1:], " "), ownKey, false, getenv)
				if err != nil {
					invocation.Notify("error: unable to send peer message", types.HarnessNoticeLevelError)
					return
				}
				level := types.HarnessNoticeLevelError
				if strings.HasPrefix(result, "sent to ") {
					level = types.HarnessNoticeLevelInfo
				}
				invocation.Notify(result, level)
			}()
			return nil
		},
	})
}

// addPeerTool registers one peer tool whose run function produces its result text.
func addPeerTool(harness types.HarnessApi, name, label, description, snippet string, guidelines []string, schema json.RawMessage, run func(context.Context, peerToolOptions, types.HarnessContext) (string, error)) {
	harness.RegisterTool(peerTool{name: name, label: orchd.Some(label), description: description, promptSnippet: orchd.Some(snippet), promptGuidelines: guidelines, parameters: schema, execute: func(ctx context.Context, params json.RawMessage, invocation types.HarnessContext) json.RawMessage {
		var options peerToolOptions
		if err := json.Unmarshal(params, &options); err != nil {
			return peerToolResult("error: unable to " + name + " peer agents")
		}
		value, err := run(ctx, options, invocation)
		if err != nil {
			value = peerToolError(name)
		}
		return peerToolResult(value)
	}})
}

// readPeerAgent returns the latest result or status text of the targeted live peer as JSON.
func readPeerAgent(ctx context.Context, presence peerToolsPresence, daemon types.DaemonAsker, options peerToolOptions, invocation types.HarnessContext, getenv func(string) string) (string, error) {
	ownKey, err := presence.OwnPresenceKey(ctx, invocation)
	if err != nil {
		return "", err
	}
	peer, failure, err := resolveLivePeer(ctx, daemon, options.Target, ownKey, peerToolEnabled(options.CrossSpaces), getenv)
	if err != nil {
		return "", err
	}
	if failure != "" {
		return failure, nil
	}
	value := ""
	if peer.Result.Set {
		value = peer.Result.Value
	} else if peer.Status != nil && peer.Status.LastText.Set {
		value = peer.Status.LastText.Value
	}
	state := "unknown"
	if peer.Status != nil {
		state = peer.Status.State
	}
	data, err := json.Marshal(struct {
		Key   string             `json:"key"`
		Model types.Null[string] `json:"model"`
		Space types.Null[string] `json:"space"`
		State string             `json:"state"`
		Text  string             `json:"text"`
	}{peer.Key, types.Null[string]{}, types.Null[string]{}, state, value})
	return string(data), err
}

func peerToolError(name string) string {
	switch name {
	case "orch_agents":
		return "error: unable to list peer agents"
	case "orch_send":
		return "error: unable to send peer message"
	default:
		return "error: unable to read peer agent"
	}
}

func peerToolResult(value string) json.RawMessage {
	data, _ := json.Marshal(toolResult(value))
	return data
}
