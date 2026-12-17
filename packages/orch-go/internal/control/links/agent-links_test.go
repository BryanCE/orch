package links_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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

func TestAgentLinkRegistryOperations(t *testing.T) {
	first := &testAgentLink{takes: []types.BridgeAction{"abort"}}
	second := &testAgentLink{takes: []types.BridgeAction{"dispatch"}}
	agentLinks := links.HoldLinks([]string{"first", "second"}, map[string]types.AgentLink{"first": first, "second": second})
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
	held := &testAgentLink{}
	keys := []string{"a", "b", "c", "d", "e"}
	attached := make(map[string]types.AgentLink, len(keys))
	for _, key := range keys {
		attached[key] = held
	}
	agentLinks := links.HoldLinks(keys, attached)
	// An empty key fails to normalize without reading the store, so the fallback walks every held key.
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	book := presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {})
	released := agentLinks.DetachLink(context.Background(), handle.Get(), book, "", held)
	if released == nil || *released != "e" {
		t.Fatalf("DetachLink() = %v, want last held key e", released)
	}
	if len(agentLinks.AttachedBridgeKeys()) != 0 {
		t.Fatalf("DetachLink left keys attached: %v", agentLinks.AttachedBridgeKeys())
	}
}
