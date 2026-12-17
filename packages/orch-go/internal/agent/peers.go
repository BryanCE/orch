// Package agent provides the in-agent peer operations.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const unreachableSpawnerAdvice = " Write your result and end the turn; it is collected from your result file."
const unleasedHeading = "unleased (no orch driving these; `orch adopt` takes them):"

func peerProjectRoot(getenv func(string) string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return util.ProjectRoot(getenv, cwd)
}

func peerViewFor(ctx context.Context, daemon types.DaemonAsker, ownKey string, keys []string, allSpaces bool, getenv func(string) string) (*orchd.PeerView, error) {
	projectRoot := peerProjectRoot(getenv)
	params, err := json.Marshal(orchd.PeerViewRequest{OwnKey: ownKey, Keys: keys, AllSpaces: orchd.Some(allSpaces), ProjectRoot: projectRoot})
	if err != nil {
		return nil, err
	}
	data, err := daemon.Ask(ctx, types.RpcMethod("peer-view"), params)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || string(data) == "null" {
		return nil, nil
	}
	var view orchd.PeerView
	if err := json.Unmarshal(data, &view); err != nil {
		return nil, err
	}
	return &view, nil
}

func livePeers(ctx context.Context, daemon types.DaemonAsker, ownKey string, allSpaces bool, getenv func(string) string) ([]types.Peer, *orchd.PeerView, error) {
	view, err := peerViewFor(ctx, daemon, ownKey, []string{}, allSpaces, getenv)
	if err != nil || view == nil {
		return nil, view, err
	}
	peers := make([]types.Peer, 0)
	if view.Peers != nil {
		for _, peer := range view.Peers {
			if peer.Key == ownKey {
				continue
			}
			peers = append(peers, peer)
		}
	}
	sort.Slice(peers, func(i, j int) bool { return peers[i].Key < peers[j].Key })
	return peers, view, nil
}

type peerSpawner struct {
	key  string
	name types.Null[string]
}

func ownSpawner(ctx context.Context, daemon types.DaemonAsker, getenv func(string) string) (*peerSpawner, error) {
	caller, err := json.Marshal(identity.CallerCredential(getenv))
	if err != nil {
		return nil, err
	}
	params, err := json.Marshal(map[string]json.RawMessage{"caller": caller})
	if err != nil {
		return nil, err
	}
	data, err := daemon.Ask(ctx, types.RpcMethod("self"), params)
	if err != nil {
		return nil, err
	}
	var response struct {
		View *struct {
			SpawnedBy     orchd.Optional[string] `json:"spawnedBy"`
			SpawnedByName orchd.Optional[string] `json:"spawnedByName"`
		} `json:"view"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}
	if response.View == nil || !response.View.SpawnedBy.Set || response.View.SpawnedBy.Value == "" {
		return nil, nil
	}
	name := types.Null[string]{}
	if response.View.SpawnedByName.Set {
		name = types.Null[string]{Set: true, Value: response.View.SpawnedByName.Value}
	}
	return &peerSpawner{key: response.View.SpawnedBy.Value, name: name}, nil
}

func liveSpawnerPeer(ctx context.Context, daemon types.DaemonAsker, ownKey, key string, getenv func(string) string) (*types.Peer, error) {
	view, err := peerViewFor(ctx, daemon, ownKey, []string{key}, true, getenv)
	if err != nil || view == nil || view.Peers == nil {
		return nil, err
	}
	for _, peer := range view.Peers {
		if peer.Key == key {
			return &peer, nil
		}
	}
	return nil, nil
}

func resolveSpawnerPeer(ctx context.Context, daemon types.DaemonAsker, ownKey string, getenv func(string) string) (types.PeerResolution, error) {
	spawner, err := ownSpawner(ctx, daemon, getenv)
	if err != nil {
		return nil, err
	}
	if spawner == nil {
		return types.PeerResolutionError{Error: "error: no spawner address recorded for this agent." + unreachableSpawnerAdvice}, nil
	}
	peer, err := liveSpawnerPeer(ctx, daemon, ownKey, spawner.key, getenv)
	if err != nil {
		return nil, err
	}
	if peer == nil {
		name := spawner.key
		if spawner.name.Set {
			name = spawner.name.Value
		}
		return types.PeerResolutionError{Error: "error: spawner " + name + " has no live status record to reply to." + unreachableSpawnerAdvice}, nil
	}
	return types.PeerResolutionPeer{Peer: *peer}, nil
}

func peerCandidateLabels(peers []types.Peer) []string {
	counts := map[string]int{}
	for _, peer := range peers {
		name := peer.Name
		if name == "" {
			name = peer.Key
		}
		counts[name]++
	}
	labels := make([]string, len(peers))
	for i, peer := range peers {
		name := peer.Name
		if name == "" {
			name = peer.Key
		}
		if counts[name] == 1 {
			labels[i] = name
		} else {
			labels[i] = name + " (" + peer.Key + ")"
		}
	}
	return labels
}

// resolvePeer resolves an exact key, unique key suffix, name, or the caller's spawner.
func resolvePeer(ctx context.Context, daemon types.DaemonAsker, target, ownKey string, allRequested bool, getenv func(string) string) (types.PeerResolution, error) {
	if target == "spawner" {
		return resolveSpawnerPeer(ctx, daemon, ownKey, getenv)
	}
	peers, _, err := livePeers(ctx, daemon, ownKey, allRequested, getenv)
	if err != nil {
		return nil, err
	}
	if peers == nil {
		return types.PeerResolutionError{Error: "error: peer view unavailable"}, nil
	}
	matches := matchPeersByTarget(peers, target)
	if len(matches) == 1 {
		return types.PeerResolutionPeer{Peer: matches[0]}, nil
	}
	if len(matches) > 1 {
		return types.PeerResolutionError{Error: "error: ambiguous target. Candidates: " + strings.Join(peerCandidateLabels(matches), ", ")}, nil
	}
	spawner, err := ownSpawner(ctx, daemon, getenv)
	if err != nil {
		return nil, err
	}
	if spawner != nil && spawner.name.Set && spawner.name.Value == target {
		return resolveSpawnerPeer(ctx, daemon, ownKey, getenv)
	}
	return types.PeerResolutionError{Error: "error: target not found. Candidates: " + strings.Join(peerCandidateLabels(peers), ", ")}, nil
}

// matchPeersByTarget returns the exact key match, or else every peer whose key ends in target or whose name is target.
func matchPeersByTarget(peers []types.Peer, target string) []types.Peer {
	for _, peer := range peers {
		if peer.Key == target {
			return []types.Peer{peer}
		}
	}
	matches := make([]types.Peer, 0)
	for _, peer := range peers {
		if strings.HasSuffix(peer.Key, target) || peer.Name == target {
			matches = append(matches, peer)
		}
	}
	return matches
}

func summarizePeer(peer types.Peer, view *orchd.PeerView, spawnerKey orchd.Optional[string]) types.PeerSummary {
	space := view.Spaces[peer.Key]
	drive, ok := view.Drive[peer.Key]
	if !ok {
		drive = unleasedBy("unleased")
	}
	isSpawner := orchd.Maybe(true, spawnerKey == orchd.Some(peer.Key))
	state, task, last := "unknown", orchd.Optional[string]{}, ""
	if peer.Status != nil {
		state, task = peer.Status.State, peer.Status.Task
		if peer.Status.LastText.Set {
			last = text.Truncate(peer.Status.LastText.Value, 120)
		}
	}
	return types.PeerSummary{Key: peer.Key, Name: orchd.Some(peer.Name), Harness: orchd.Some(peer.Harness), Space: space, State: state, Drive: drive, IsSpawner: isSpawner, SpawnedBy: peer.SpawnedBy, SpawnedByLabel: peer.SpawnedByName, Worktree: peer.Worktree, Branch: peer.Branch, Task: task, LastText: last}
}

// resolveLivePeer returns the resolved peer, or the resolution failure text.
func resolveLivePeer(ctx context.Context, daemon types.DaemonAsker, target, ownKey string, allSpaces bool, getenv func(string) string) (*types.Peer, string, error) {
	resolved, err := resolvePeer(ctx, daemon, target, ownKey, allSpaces, getenv)
	if err != nil {
		return nil, "", err
	}
	switch result := resolved.(type) {
	case types.PeerResolutionPeer:
		return &result.Peer, "", nil
	case types.PeerResolutionError:
		return nil, result.Error, nil
	default:
		return nil, "", fmt.Errorf("unknown peer resolution %T", resolved)
	}
}

// peerSummaries returns live peers and, when needed, the caller's hidden spawner.
func peerSummaries(ctx context.Context, daemon types.DaemonAsker, ownKey string, allSpaces bool, getenv func(string) string) ([]types.PeerSummary, error) {
	peers, view, err := livePeers(ctx, daemon, ownKey, allSpaces, getenv)
	if err != nil {
		return nil, err
	}
	if view == nil {
		return []types.PeerSummary{}, nil
	}
	spawner, err := ownSpawner(ctx, daemon, getenv)
	if err != nil {
		return nil, err
	}
	var spawnerKey orchd.Optional[string]
	if spawner != nil {
		spawnerKey = orchd.Some(spawner.key)
	}
	rows := make([]types.PeerSummary, len(peers))
	for i, peer := range peers {
		rows[i] = summarizePeer(peer, view, spawnerKey)
	}
	if spawner != nil {
		found := false
		for _, row := range rows {
			if row.Key == spawner.key {
				found = true
				break
			}
		}
		if !found {
			peer, err := liveSpawnerPeer(ctx, daemon, ownKey, spawner.key, getenv)
			if err != nil {
				return nil, err
			}
			if peer != nil {
				rows = append([]types.PeerSummary{summarizePeer(*peer, view, orchd.Some(spawner.key))}, rows...)
			}
		}
	}
	return rows, nil
}

// sendPeerMessage resolves a peer and sends its message through orchd.
func sendPeerMessage(ctx context.Context, daemon types.DaemonAsker, target, message, ownKey string, allSpaces bool, getenv func(string) string) (string, error) {
	peer, failure, err := resolveLivePeer(ctx, daemon, target, ownKey, allSpaces, getenv)
	if err != nil {
		return "", err
	}
	if failure != "" {
		return failure, nil
	}
	params, err := json.Marshal(struct {
		Caller orchd.Caller `json:"caller"`
		Target string       `json:"target"`
		Text   string       `json:"text"`
	}{identity.CallerCredential(getenv), peer.Key, message})
	if err != nil {
		return "", err
	}
	data, err := daemon.Ask(ctx, types.RpcMethod("message"), params)
	if err != nil {
		return "", err
	}
	if len(data) == 0 || string(data) == "null" {
		return "error: daemon unreachable; message not sent", nil
	}
	var response struct {
		Ack string `json:"ack"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return "", err
	}
	label := recipientLabel(types.Recipient{Name: peer.Name, Harness: orchd.Some(peer.Harness), TransportID: types.AgentId(peer.Key)})
	if response.Ack == "sent" {
		return "sent to " + label, nil
	}
	return "queued for " + label + "; it takes it from its outbox", nil
}

func peerLine(peer types.PeerSummary) string {
	name := peer.Key
	if peer.Name.Set {
		name = peer.Name.Value
	}
	branch := ""
	if peer.Branch.Set && peer.Branch.Value != "" {
		branch = " [" + peer.Branch.Value + "]"
	}
	model := "-"
	if peer.Model.Set {
		model = peer.Model.Value
	}
	task := ""
	if peer.Task.Set {
		task = peer.Task.Value
	}
	return name + branch + " " + peer.State + " " + model + " " + text.Truncate(task, 40)
}
func driveSuffix(peer types.PeerSummary) string {
	if peer.Drive.Kind == orchd.DriveStateKindLeased {
		if peer.Drive.Mine {
			return "held by you"
		}
		return "held by " + peer.Drive.Owner
	}
	return peer.Drive.Owner
}

// formatPeerLines renders live work separately from unleased peers.
func formatPeerLines(peers []types.PeerSummary) string {
	driven, unleased := []string{}, []string{}
	for _, peer := range peers {
		line := peerLine(peer) + " — " + driveSuffix(peer)
		if peer.Drive.Kind == orchd.DriveStateKindLeased {
			driven = append(driven, line)
		} else {
			unleased = append(unleased, line)
		}
	}
	sections := []string{}
	if len(driven) > 0 {
		sections = append(sections, strings.Join(driven, "\n"))
	}
	if len(unleased) > 0 {
		sections = append(sections, unleasedHeading+"\n"+strings.Join(unleased, "\n"))
	}
	return strings.Join(sections, "\n\n")
}

// toolResult wraps text in the bridge's standard tool result.
func toolResult(value string) types.BridgeToolResult {
	return types.BridgeToolResult{Content: []types.BridgeTextContent{{Type: "text", Text: value}}}
}
