package spawn

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLocalAgentPlanRefusesFarAgent(t *testing.T) {
	_, err := LocalAgentPlan(SpawnAgentPlan{Name: "far"})
	if err == nil || err.Error() != "agent far has no form resolved here" {
		t.Fatalf("err = %v", err)
	}
}

func TestLocalAgentPlanKeepsForm(t *testing.T) {
	form := types.FormIdTui
	plan, err := LocalAgentPlan(SpawnAgentPlan{Name: "near", Form: orchd.Some(form)})
	if err != nil || plan.Form != types.FormIdTui || plan.Name != "near" {
		t.Fatalf("plan = %+v, err = %v", plan, err)
	}
}

func TestWorktreeIntentOf(t *testing.T) {
	var settings types.OrchSettings
	settings.Worktrees.BranchPrefix = "orch/"
	if got := WorktreeIntentOf(nil, settings); got != nil {
		t.Fatalf("no request: %+v", got)
	}
	got := WorktreeIntentOf(&orchd.SpawnWorktree{Provider: "git"}, settings)
	if got == nil || got.Provider != orchd.Git || got.Config.BranchPrefix != "orch/" {
		t.Fatalf("intent = %+v", got)
	}
}

func TestSelectSpawnFormRefusesUnsupportedForm(t *testing.T) {
	adapter := types.AgentAdapter{Id: orchd.AdapterIdValues[0]}
	form := types.FormIdAcp
	_, err := SelectSpawnForm(orchd.Some(form), nil, adapter, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "has no acp form") {
		t.Fatalf("err = %v", err)
	}
}
