package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type peerToolsPresence interface {
	OwnPresenceKey(ctx context.Context, harness types.HarnessContext) (string, error)
}

type peerTool struct {
	name             string
	label            *string
	description      string
	promptSnippet    *string
	promptGuidelines []string
	parameters       json.RawMessage
	execute          func(params json.RawMessage, ctx types.HarnessContext) json.RawMessage
}

func (tool peerTool) Name() string                { return tool.name }
func (tool peerTool) Label() *string              { return tool.label }
func (tool peerTool) Description() string         { return tool.description }
func (tool peerTool) PromptSnippet() *string      { return tool.promptSnippet }
func (tool peerTool) PromptGuidelines() []string  { return tool.promptGuidelines }
func (tool peerTool) Parameters() json.RawMessage { return tool.parameters }
func (tool peerTool) Execute(_ string, params, _, _ json.RawMessage, ctx types.HarnessContext) json.RawMessage {
	return tool.execute(params, ctx)
}

type peerToolOptions struct {
	allSpaces    *bool  `json:"all_spaces"`
	allSpacesAlt *bool  `json:"allSpaces"`
	target       string `json:"target"`
	text         string `json:"text"`
	crossSpaces  *bool  `json:"cross_spaces"`
}

func peerToolEnabled(first, second *bool) bool {
	return first != nil && *first || second != nil && *second
}

// RegisterPeerTools registers the commands and tools through which this agent reaches its peers.
func RegisterPeerTools(harness types.HarnessApi, presence peerToolsPresence, daemon types.DaemonLink) error {
	ctx := context.Background()
	harness.RegisterCommand("peers", types.HarnessCommandOptions{
		Description: peerToolStringPointer("List live orch peer agents"),
		Handler: func(_ *string, invocation types.HarnessContext) error {
			go func() {
				ownKey, err := presence.OwnPresenceKey(ctx, invocation)
				if err != nil {
					invocation.Ui().Notify("no live peers", types.HarnessNoticeLevelInfo)
					return
				}
				peers, err := PeerSummaries(ctx, daemon, ownKey, false)
				if err != nil || len(peers) == 0 {
					invocation.Ui().Notify("no live peers", types.HarnessNoticeLevelInfo)
					return
				}
				invocation.Ui().Notify(FormatPeerLines(peers), types.HarnessNoticeLevelInfo)
			}()
			return nil
		},
	})
	harness.RegisterCommand("tell", types.HarnessCommandOptions{
		Description: peerToolStringPointer("Send a message to a peer agent: /tell <target> <message>"),
		Handler: func(args *string, invocation types.HarnessContext) error {
			input := ""
			if args != nil {
				input = *args
			}
			parts := strings.Fields(input)
			if len(parts) < 2 {
				invocation.Ui().Notify("error: usage /tell <target> <message>", types.HarnessNoticeLevelError)
				return nil
			}
			go func() {
				ownKey, err := presence.OwnPresenceKey(ctx, invocation)
				if err != nil {
					invocation.Ui().Notify("error: unable to send peer message", types.HarnessNoticeLevelError)
					return
				}
				result, err := SendPeerMessage(ctx, daemon, parts[0], strings.Join(parts[1:], " "), ownKey, false)
				if err != nil {
					invocation.Ui().Notify("error: unable to send peer message", types.HarnessNoticeLevelError)
					return
				}
				level := types.HarnessNoticeLevelError
				if strings.HasPrefix(result, "sent to ") {
					level = types.HarnessNoticeLevelInfo
				}
				invocation.Ui().Notify(result, level)
			}()
			return nil
		},
	})

	register := func(name, label, description, snippet string, guidelines []string, schema json.RawMessage, run func(peerToolOptions, types.HarnessContext) (string, error)) {
		harness.RegisterTool(peerTool{name: name, label: peerToolStringPointer(label), description: description, promptSnippet: peerToolStringPointer(snippet), promptGuidelines: guidelines, parameters: schema, execute: func(params json.RawMessage, invocation types.HarnessContext) json.RawMessage {
			var options peerToolOptions
			if err := json.Unmarshal(params, &options); err != nil {
				return peerToolResult("error: unable to " + name + " peer agents")
			}
			value, err := run(options, invocation)
			if err != nil {
				value = peerToolError(name)
			}
			return peerToolResult(value)
		}})
	}
	orch := policy.Term("orch")
	register("orch_agents", orch+" Agents", fmt.Sprintf("List live peer agents managed by the %s.", orch), fmt.Sprintf("Discover live %s peer agents and their compact status", orch), []string{"Use orch_agents to discover live peer agents before sending or reading peer messages."}, json.RawMessage(`{"type":"object","properties":{"all_spaces":{"type":"boolean","description":"Include agents in every space"},"allSpaces":{"type":"boolean","description":"Include agents in every space"}}}`), func(options peerToolOptions, invocation types.HarnessContext) (string, error) {
		ownKey, err := presence.OwnPresenceKey(ctx, invocation)
		if err != nil {
			return "", err
		}
		peers, err := PeerSummaries(ctx, daemon, ownKey, peerToolEnabled(options.allSpaces, options.allSpacesAlt))
		if err != nil {
			return "", err
		}
		data, err := json.Marshal(peers)
		return string(data), err
	})

	launchValue, err := launch.LaunchCredentialValue(os.Getenv)
	if err != nil {
		return err
	}
	if launchValue != nil {
		register("orch_send", "Send to "+orch+" Agent", "Send a coordination message to a live peer agent.", "Send a finding or request to a live "+orch+" peer agent", []string{"Use orch_send to hand findings, requests, or coordination notes to another agent. Target \"spawner\" or the spawner's name reaches the session that spawned you."}, json.RawMessage(`{"type":"object","properties":{"target":{"type":"string","description":"Peer name, key, unique key suffix, or \\\"spawner\\\" (the session that spawned this agent)"},"text":{"type":"string","description":"Message to send"},"cross_spaces":{"type":"boolean","description":"Allow sending across spaces"},"allSpaces":{"type":"boolean","description":"Allow sending across spaces"}},"required":["target","text"]}`), func(options peerToolOptions, invocation types.HarnessContext) (string, error) {
			crossSpace := peerToolEnabled(options.crossSpaces, options.allSpacesAlt)
			ownKey, err := presence.OwnPresenceKey(ctx, invocation)
			if err != nil {
				return "", err
			}
			return SendPeerMessage(ctx, daemon, options.target, options.text, ownKey, crossSpace)
		})
	}
	register("orch_read", "Read "+orch+" Agent", "Read a live peer agent's latest result or status text.", "Read a live "+orch+" peer agent's latest result or status", []string{"Use orch_read to inspect a peer agent's latest result or status text."}, json.RawMessage(`{"type":"object","properties":{"target":{"type":"string","description":"Peer name, key, unique key suffix, or \\\"spawner\\\""},"cross_spaces":{"type":"boolean","description":"Allow reading across spaces"},"allSpaces":{"type":"boolean","description":"Allow reading across spaces"}},"required":["target"]}`), func(options peerToolOptions, invocation types.HarnessContext) (string, error) {
		ownKey, err := presence.OwnPresenceKey(ctx, invocation)
		if err != nil {
			return "", err
		}
		resolved, err := ResolvePeer(ctx, daemon, options.target, ownKey, peerToolEnabled(options.crossSpaces, options.allSpacesAlt))
		if err != nil {
			return "", err
		}
		if failure, ok := resolved.(types.PeerResolutionError); ok {
			return failure.Error, nil
		}
		peer := resolved.(types.PeerResolutionPeer).Peer
		var status map[string]any
		if peer.Status != nil {
			encoded, err := json.Marshal(*peer.Status)
			if err != nil {
				return "", err
			}
			if err := json.Unmarshal(encoded, &status); err != nil {
				return "", err
			}
		}
		value := ""
		if peer.Result != nil {
			value = *peer.Result
		} else if text, ok := status["lastText"].(string); ok {
			value = text
		}
		result := map[string]any{"key": peer.Key, "space": nil, "state": orString(optionalPeerString(status["state"]), "unknown"), "model": peerModel(peer.Status), "text": value}
		data, err := json.Marshal(result)
		return string(data), err
	})
	return nil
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
	data, _ := json.Marshal(ToolResult(value))
	return data
}

func peerToolStringPointer(value string) *string { return &value }
