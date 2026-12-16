package agent_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type peerDaemonFake struct {
	answer json.RawMessage
	method types.RpcMethod
	params json.RawMessage
	err    error
}

func (f *peerDaemonFake) IsAcked(string) bool { return false }
func (f *peerDaemonFake) MarkAcked(string)    {}
func (f *peerDaemonFake) Identify(context.Context, string, orchd.Optional[string]) (orchd.Optional[string], error) {
	return orchd.Optional[string]{}, nil
}
func (f *peerDaemonFake) Ask(_ context.Context, method types.RpcMethod, params json.RawMessage) (json.RawMessage, error) {
	f.method, f.params = method, params
	return f.answer, f.err
}
func (f *peerDaemonFake) Attach(context.Context, string, func(types.BridgeDelivery), func()) {}
func (f *peerDaemonFake) Detach()                                                            {}
func (f *peerDaemonFake) Attached() bool                                                     { return false }
func (f *peerDaemonFake) PostAck(context.Context, string) (bool, error)                      { return false, nil }
func (f *peerDaemonFake) PostQuestion(context.Context, types.AgentNotice) error              { return nil }
func (f *peerDaemonFake) PostControlOutcome(context.Context, types.ControlOutcomeReport) (bool, error) {
	return false, nil
}
func (f *peerDaemonFake) ReportStatus(context.Context, string, types.StatusPatch) (bool, error) {
	return false, nil
}
func (f *peerDaemonFake) ReportResult(context.Context, string, types.ResultReport) (bool, error) {
	return false, nil
}

func TestResolvePeerUsesDaemonLink(t *testing.T) {
	peer := orchd.PeerViewPeer{Key: "key", Name: "worker", Harness: "pi"}
	peers := []orchd.PeerViewPeer{peer}
	view, err := json.Marshal(orchd.PeerView{Peers: peers, Spaces: map[string]orchd.Optional[string]{}, Drive: map[string]orchd.DriveState{}, Visible: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	fake := &peerDaemonFake{answer: view}
	got, err := agent.ResolvePeer(context.Background(), fake, "worker", "self", false, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	switch resolved := got.(type) {
	case types.PeerResolutionPeer:
		if resolved.Peer.Key != "key" {
			t.Fatalf("ResolvePeer() = %#v", got)
		}
	default:
		t.Fatalf("ResolvePeer() = %#v", got)
	}
	if fake.method != types.RpcMethod("peer-view") {
		t.Fatalf("method = %q", fake.method)
	}
	var params map[string]any
	if err := json.Unmarshal(fake.params, &params); err != nil {
		t.Fatal(err)
	}
	if params["ownKey"] != "self" || params["allSpaces"] != false {
		t.Fatalf("params = %s", fake.params)
	}
}
