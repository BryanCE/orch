package presence_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// A commit publishes the fleet before the presence's refresh listener places the agents it wrote. A reader in that
// gap, such as a bridge that reports the moment its agent starts, gets the agent's presence and no error.
func TestAReaderBetweenCommitAndPlacementGetsThePresence(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	here, err := hoststest.Here(t).Identity()
	if err != nil {
		t.Fatal(err)
	}
	book := presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {})
	var read *types.PresenceEntry
	var readErr error
	// Registered before the presence loads, this listener runs before the presence's own: inside the gap.
	db.OnAgentRefreshed(func(agentID types.AgentId) {
		if read == nil && readErr == nil {
			read, readErr = book.PresenceEntry(ctx, agentID)
		}
	})
	if _, err := book.PresenceList(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := registration.RegisterSpawnedAgent(ctx, hoststest.Here(t), db, types.SpawnRegistration{
		Form: types.FormIdOneshot, Key: "agent-one", HarnessID: "pi", Placed: false, Cwd: "/work", Name: "one", Model: "fake/model",
		Process: orchd.HostedProcess{Host: here.Id, Pid: 999999999},
	}, time.UnixMilli(1)); err != nil {
		t.Fatal(err)
	}
	if readErr != nil || read == nil || read.Key != "agent-one" {
		t.Fatalf("PresenceEntry in the gap = %+v, %v", read, readErr)
	}
}
