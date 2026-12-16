package links_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type testAgentLink struct {
	takes  []types.BridgeAction
	pushed int
	closed int
}

func (l *testAgentLink) Takes() []types.BridgeAction { return l.takes }
func (l *testAgentLink) Push(orchd.BridgeDelivery)   { l.pushed++ }
func (l *testAgentLink) Abort() func()               { return nil }
func (l *testAgentLink) Reset() func() error         { return nil }
func (l *testAgentLink) Close()                      { l.closed++ }

func TestAgentLinksParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/control/links/agent-links.ts")
	for index, call := range calls {
		switch call.Fn {
		case "closedLinkError":
			got := links.ClosedLinkError("bridge", orchd.BridgeDelivery{Id: "delivery", Message: mustBridgeMessage(t, `{"action":"abort"}`)})
			parity.Same(t, call, map[string]string{"message": got.Error(), "name": "Error"})
		case "isLinkDetached":
			var err error
			if index == 1 {
				err = &links.LinkDetachedError{key: "agent"}
			}
			parity.Same(t, call, links.IsLinkDetached(err))
		case "detachedMessage":
			parity.Same(t, call, (&links.LinkDetachedError{key: "agent"}).Error())
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestAgentLinkRegistryOperations(t *testing.T) {
	agentLinks := &links.Held{links: map[string]types.AgentLink{}}
	first := &testAgentLink{takes: []types.BridgeAction{"abort"}}
	second := &testAgentLink{takes: []types.BridgeAction{"dispatch"}}
	agentLinks.mu.Lock()
	agentLinks.links["first"] = first
	agentLinks.links["second"] = second
	agentLinks.order = []string{"first", "second"}
	agentLinks.mu.Unlock()
	if !agentLinks.LinkAttached("first") || len(agentLinks.AttachedBridgeKeys()) != 2 {
		t.Fatal("attached link registry did not preserve entries")
	}
	if got := agentLinks.DropLinks(); got != 2 || first.closed != 1 || second.closed != 1 {
		t.Fatalf("DropLinks() = %d, closes = %d/%d", got, first.closed, second.closed)
	}
	if agentLinks.LinkAttached("first") || len(agentLinks.AttachedBridgeKeys()) != 0 {
		t.Fatal("DropLinks left links attached")
	}
	if err := agentLinks.PushToLink(types.HereAgent{ID: "agent"}, orchd.BridgeDelivery{}); !links.IsLinkDetached(err) {
		t.Fatalf("PushToLink() error = %v, want LinkDetachedError", err)
	}
}

func TestDetachLinkReturnsLastHeldKeyInInsertionOrder(t *testing.T) {
	agentLinks := &links.Held{links: map[string]types.AgentLink{}}
	held := &testAgentLink{}
	keys := []string{"a", "b", "c", "d", "e"}
	agentLinks.mu.Lock()
	for _, key := range keys {
		agentLinks.links[key] = held
	}
	agentLinks.order = append([]string(nil), keys...)
	agentLinks.mu.Unlock()
	// An empty key fails to normalize without reading the store, so the fallback walks every held key.
	released := agentLinks.DetachLink(context.Background(), nil, nil, "", held)
	if released == nil || *released != "e" {
		t.Fatalf("DetachLink() = %v, want last held key e", released)
	}
	if len(agentLinks.AttachedBridgeKeys()) != 0 {
		t.Fatalf("DetachLink left keys attached: %v", agentLinks.AttachedBridgeKeys())
	}
}

func mustBridgeMessage(t *testing.T, value string) orchd.BridgeMessage {
	t.Helper()
	var message orchd.BridgeMessage
	if err := message.UnmarshalJSON([]byte(value)); err != nil {
		t.Fatal(err)
	}
	return message
}
