package handlers

import (
	"context"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRequireOperatorForHost(t *testing.T) {
	yes := true
	if err := requireOperatorForHost(orchd.Governance{ActorIsOperator: orchd.Some(yes)}, "far"); err != nil {
		t.Errorf("operator refused: %v", err)
	}
	err := requireOperatorForHost(orchd.Governance{}, "far")
	if err == nil || !strings.Contains(err.Error(), "run orch settings --host far in your own terminal") {
		t.Errorf("err = %v", err)
	}
}

func TestRuleOnWriteRefusesGrantsFromPeer(t *testing.T) {
	peer := orchd.HostId("far")
	request := types.RpcRequestContext{Peer: orchd.Some(peer)}
	if err := ruleOnWrite(context.Background(), &server.DaemonState{}, orchd.Governance{}, orchd.Optional[string]{}, request, []string{"notify"}); err != nil {
		t.Errorf("a non-grant key from a peer was refused: %v", err)
	}
	err := ruleOnWrite(context.Background(), &server.DaemonState{}, orchd.Governance{}, orchd.Optional[string]{}, request, []string{"grants.mode", "grants"})
	if err == nil || !strings.HasPrefix(err.Error(), "grants.mode, grants changes how this host approves grants") {
		t.Errorf("err = %v", err)
	}
}

func TestRuleOnWriteAllowsOperator(t *testing.T) {
	yes := true
	if err := ruleOnWrite(context.Background(), &server.DaemonState{}, orchd.Governance{ActorIsOperator: orchd.Some(yes)}, orchd.Optional[string]{}, types.RpcRequestContext{}, []string{"notify"}); err != nil {
		t.Errorf("operator refused: %v", err)
	}
}

func TestSettingsMethodsRefuseChainedHost(t *testing.T) {
	peer := orchd.HostId("near")
	request := types.RpcRequestContext{Peer: orchd.Some(peer)}
	host := "far"
	ctx := context.Background()
	state := &server.DaemonState{}
	if _, err := ReadSettings(ctx, state, wire.SettingsReadParams{Host: host}, request); err == nil {
		t.Error("ReadSettings accepted a chained host")
	}
	if _, err := InstallSkillsOn(ctx, state, wire.SkillsInstallParams{Host: orchd.Some(host)}, request); err == nil {
		t.Error("InstallSkillsOn accepted a chained host")
	}
	if _, err := ChangePromptEntriesOn(ctx, state, wire.PromptEntriesParams{Host: orchd.Some(host)}, request); err == nil {
		t.Error("ChangePromptEntriesOn accepted a chained host")
	}
	if _, err := WriteSettings(ctx, state, wire.SettingsWriteParams{Host: orchd.Some(host)}, request); err == nil {
		t.Error("WriteSettings accepted a chained host")
	}
}
