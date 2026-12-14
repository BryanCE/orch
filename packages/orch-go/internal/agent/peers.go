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
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/recipient"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const unreachableSpawnerAdvice = " Write your result and end the turn; it is collected from your result file."
const unleasedHeading = "unleased (no orch driving these; `orch adopt` takes them):"

type peerViewParams struct {
	OwnKey      string   `json:"ownKey"`
	Keys        []string `json:"keys"`
	AllSpaces   bool     `json:"allSpaces"`
	ProjectRoot string   `json:"projectRoot"`
}

func peerProjectRoot(getenv func(string) string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return util.ProjectRoot(getenv, cwd)
}

func peerViewFor(ctx context.Context, daemon types.DaemonLink, ownKey string, keys []string, allSpaces bool) (*orchd.PeerView, error) {
	params, err := json.Marshal(peerViewParams{OwnKey: ownKey, Keys: keys, AllSpaces: allSpaces, ProjectRoot: peerProjectRoot(os.Getenv)})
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

func livePeers(ctx context.Context, daemon types.DaemonLink, ownKey string, allSpaces bool) ([]types.Peer, *orchd.PeerView, error) {
	view, err := peerViewFor(ctx, daemon, ownKey, []string{}, allSpaces)
	if err != nil || view == nil {
		return nil, view, err
	}
	peers := make([]types.Peer, 0)
	if view.Peers != nil {
		for _, peer := range *view.Peers {
			if peer.Key == ownKey {
				continue
			}
			peers = append(peers, peerOf(peer))
		}
	}
	sort.Slice(peers, func(i, j int) bool { return peers[i].Key < peers[j].Key })
	return peers, view, nil
}

func peerOf(item orchd.PeerViewPeer) types.Peer {
	return types.Peer{Key: item.Key, Name: item.Name, Harness: item.Harness, SpawnedBy: item.SpawnedBy, SpawnedByName: item.SpawnedByName, Worktree: item.Worktree, Branch: item.Branch, Status: peerStatus(item.Status), Result: item.Result}
}

func peerStatus(status *orchd.PeerStatus) *types.JsonRecord {
	if status == nil {
		return nil
	}
	result, err := orchjson.Reshape[types.JsonRecord](status)
	if err != nil {
		return nil
	}
	return &result
}

type peerSpawner struct {
	key  string
	name *string
}

func ownSpawner(ctx context.Context, daemon types.DaemonLink, getenv func(string) string) (*peerSpawner, error) {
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
			SpawnedBy     *string `json:"spawnedBy"`
			SpawnedByName *string `json:"spawnedByName"`
		} `json:"view"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}
	if response.View == nil || response.View.SpawnedBy == nil || *response.View.SpawnedBy == "" {
		return nil, nil
	}
	return &peerSpawner{key: *response.View.SpawnedBy, name: response.View.SpawnedByName}, nil
}

func liveSpawnerPeer(ctx context.Context, daemon types.DaemonLink, ownKey, key string) (*types.Peer, error) {
	view, err := peerViewFor(ctx, daemon, ownKey, []string{key}, true)
	if err != nil || view == nil || view.Peers == nil {
		return nil, err
	}
	for _, item := range *view.Peers {
		if item.Key == key {
			peer := peerOf(item)
			return &peer, nil
		}
	}
	return nil, nil
}

func resolveSpawnerPeer(ctx context.Context, daemon types.DaemonLink, ownKey string, getenv func(string) string) (types.PeerResolution, error) {
	spawner, err := ownSpawner(ctx, daemon, getenv)
	if err != nil {
		return nil, err
	}
	if spawner == nil {
		return types.PeerResolutionError{Error: "error: no spawner address recorded for this agent." + unreachableSpawnerAdvice}, nil
	}
	peer, err := liveSpawnerPeer(ctx, daemon, ownKey, spawner.key)
	if err != nil {
		return nil, err
	}
	if peer == nil {
		name := spawner.key
		if spawner.name != nil {
			name = *spawner.name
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

// ResolvePeer resolves an exact key, unique key suffix, name, or the caller's spawner.
func ResolvePeer(ctx context.Context, daemon types.DaemonLink, target, ownKey string, allRequested bool, getenv func(string) string) (types.PeerResolution, error) {
	if target == "spawner" {
		return resolveSpawnerPeer(ctx, daemon, ownKey, getenv)
	}
	peers, _, err := livePeers(ctx, daemon, ownKey, allRequested)
	if err != nil {
		return nil, err
	}
	if peers == nil {
		return types.PeerResolutionError{Error: "error: peer view unavailable"}, nil
	}
	matches := make([]types.Peer, 0)
	for _, peer := range peers {
		if peer.Key == target {
			matches = []types.Peer{peer}
			break
		}
	}
	if len(matches) == 0 {
		for _, peer := range peers {
			if strings.HasSuffix(peer.Key, target) || peer.Name == target {
				matches = append(matches, peer)
			}
		}
	}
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
	if spawner != nil && spawner.name != nil && *spawner.name == target {
		return resolveSpawnerPeer(ctx, daemon, ownKey, getenv)
	}
	return types.PeerResolutionError{Error: "error: target not found. Candidates: " + strings.Join(peerCandidateLabels(peers), ", ")}, nil
}

func peerString(status *types.JsonRecord, key string) *string {
	if status == nil {
		return nil
	}
	var value string
	if json.Unmarshal((*status)[key], &value) != nil {
		return nil
	}
	return &value
}
func peerModel(status *types.JsonRecord) *string {
	if status == nil {
		return nil
	}
	var model struct {
		Provider string `json:"provider"`
		ID       string `json:"id"`
	}
	if json.Unmarshal((*status)["model"], &model) != nil || model.Provider == "" || model.ID == "" {
		return nil
	}
	value := policy.ModelSpec(model.Provider+"/"+model.ID, peerString(status, "thinking"))
	return &value
}

func summarizePeer(peer types.Peer, view *orchd.PeerView, spawnerKey *string) types.PeerSummary {
	status := peer.Status
	space := view.Spaces[peer.Key]
	drive, ok := view.Drive[peer.Key]
	if !ok {
		drive = orchd.DriveState{Kind: orchd.DriveStateKindUnleased, Owner: "unleased", Mine: false}
	}
	var isSpawner *bool
	if spawnerKey != nil && peer.Key == *spawnerKey {
		yes := true
		isSpawner = &yes
	}
	task := peerString(status, "task")
	last := ""
	if value := peerString(status, "lastText"); value != nil {
		last = *value
	}
	last = text.Truncate(last, 120)
	var cost *float64
	if status != nil {
		var value float64
		if json.Unmarshal((*status)["cost"], &value) == nil {
			cost = &value
		}
	}
	return types.PeerSummary{Key: peer.Key, Name: nullableString(peer.Name), Harness: nullableString(peer.Harness), Space: space, State: orString(peerString(status, "state"), "unknown"), Drive: drive, IsSpawner: isSpawner, SpawnedBy: peer.SpawnedBy, SpawnedByLabel: peer.SpawnedByName, Worktree: peer.Worktree, Branch: peer.Branch, Model: peerModel(status), Task: task, LastText: last, Cost: cost, UpdatedAt: peerString(status, "updatedAt")}
}
func nullableString(s string) *string { return &s }
func orString(s *string, fallback string) string {
	if s == nil {
		return fallback
	}
	return *s
}

// resolveLivePeer returns the resolved peer, or the resolution failure text.
func resolveLivePeer(ctx context.Context, daemon types.DaemonLink, target, ownKey string, allSpaces bool, getenv func(string) string) (*types.Peer, string, error) {
	resolved, err := ResolvePeer(ctx, daemon, target, ownKey, allSpaces, getenv)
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

// PeerSummaries returns live peers and, when needed, the caller's hidden spawner.
func PeerSummaries(ctx context.Context, daemon types.DaemonLink, ownKey string, allSpaces bool, getenv func(string) string) ([]types.PeerSummary, error) {
	peers, view, err := livePeers(ctx, daemon, ownKey, allSpaces)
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
	var spawnerKey *string
	if spawner != nil {
		spawnerKey = &spawner.key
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
			peer, err := liveSpawnerPeer(ctx, daemon, ownKey, spawner.key)
			if err != nil {
				return nil, err
			}
			if peer != nil {
				rows = append([]types.PeerSummary{summarizePeer(*peer, view, &spawner.key)}, rows...)
			}
		}
	}
	return rows, nil
}

// SendPeerMessage resolves a peer and sends its message through orchd.
func SendPeerMessage(ctx context.Context, daemon types.DaemonLink, target, message, ownKey string, allSpaces bool, getenv func(string) string) (string, error) {
	peer, failure, err := resolveLivePeer(ctx, daemon, target, ownKey, allSpaces, getenv)
	if err != nil {
		return "", err
	}
	if failure != "" {
		return failure, nil
	}
	caller, err := json.Marshal(identity.CallerCredential(getenv))
	if err != nil {
		return "", err
	}
	params, err := json.Marshal(map[string]any{"target": peer.Key, "text": message, "caller": json.RawMessage(caller)})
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
	label := recipient.RecipientLabel(types.Recipient{Name: peer.Name, Harness: nullableString(peer.Harness), TransportID: peer.Key})
	if response.Ack == "sent" {
		return "sent to " + label, nil
	}
	return "queued for " + label + "; it takes it from its outbox", nil
}

func peerLine(peer types.PeerSummary) string {
	name := peer.Key
	if peer.Name != nil {
		name = *peer.Name
	}
	branch := ""
	if peer.Branch != nil && *peer.Branch != "" {
		branch = " [" + *peer.Branch + "]"
	}
	model := "-"
	if peer.Model != nil {
		model = *peer.Model
	}
	task := ""
	if peer.Task != nil {
		task = *peer.Task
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

// FormatPeerLines renders live work separately from unleased peers.
func FormatPeerLines(peers []types.PeerSummary) string {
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

// ToolResult wraps text in the bridge's standard tool result.
func ToolResult(value string) types.BridgeToolResult {
	return types.BridgeToolResult{Content: []types.BridgeTextContent{{Type: "text", Text: value}}}
}
