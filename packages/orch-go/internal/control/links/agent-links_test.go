package links

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type testAgentLink struct {
	takes   []types.BridgeAction
	pushed  int
	closed  int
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
			got := ClosedLinkError("bridge", orchd.BridgeDelivery{Id: "delivery", Message: mustBridgeMessage(t, `{"action":"abort"}`)})
			parity.Same(t, call, map[string]string{"message": got.Error(), "name": "Error"})
		case "isLinkDetached":
			var err error
			if index == 1 {
				err = &LinkDetachedError{Key: "agent"}
			}
			parity.Same(t, call, IsLinkDetached(err))
		case "detachedMessage":
			parity.Same(t, call, (&LinkDetachedError{Key: "agent"}).Error())
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestAgentLinkRegistryOperations(t *testing.T) {
	DropLinks()
	first := &testAgentLink{takes: []types.BridgeAction{"abort"}}
	second := &testAgentLink{takes: []types.BridgeAction{"dispatch"}}
	agentLinks.Lock()
	agentLinks.links["first"] = first
	agentLinks.links["second"] = second
	agentLinks.order = []string{"first", "second"}
	agentLinks.Unlock()
	if !LinkAttached("first") || len(AttachedBridgeKeys()) != 2 {
		t.Fatal("attached link registry did not preserve entries")
	}
	if got := DropLinks(); got != 2 || first.closed != 1 || second.closed != 1 {
		t.Fatalf("DropLinks() = %d, closes = %d/%d", got, first.closed, second.closed)
	}
	if LinkAttached("first") || len(AttachedBridgeKeys()) != 0 {
		t.Fatal("DropLinks left links attached")
	}
	if err := PushToLink(types.HereAgent{ID: "agent"}, orchd.BridgeDelivery{}); !IsLinkDetached(err) {
		t.Fatalf("PushToLink() error = %v, want LinkDetachedError", err)
	}
}

func mustBridgeMessage(t *testing.T, value string) orchd.BridgeDelivery_Message {
	t.Helper()
	var message orchd.BridgeDelivery_Message
	if err := message.UnmarshalJSON([]byte(value)); err != nil {
		t.Fatal(err)
	}
	return message
}
