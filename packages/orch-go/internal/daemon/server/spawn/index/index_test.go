package index_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestJoinSpawnedRefusesEmpty(t *testing.T) {
	if _, err := index.JoinSpawned(nil, nil); err == nil || err.Error() != "spawn requires at least one agent" {
		t.Fatalf("err = %v", err)
	}
}

func TestJoinSpawnedMergesLaunches(t *testing.T) {
	first := index.SpawnedFleet{Outcome: "spawned", Backend: "tmux", Headless: true, Requested: 1,
		Agents: []index.SpawnedAgent{{Key: "a"}}, Panes: []index.SpawnPane{{Key: "a", Handle: "1"}}, Harnesses: []orchd.HarnessTraits{{Id: "pi"}}}
	second := index.SpawnedFleet{Outcome: "spawned", Backend: "held", Headless: false, Requested: 2,
		Agents: []index.SpawnedAgent{{Key: "b"}, {Key: "c"}}, Harnesses: []orchd.HarnessTraits{{Id: "claude"}}}
	joined, err := index.JoinSpawned([]index.SpawnedFleet{first, second}, []string{"note"})
	if err != nil {
		t.Fatal(err)
	}
	if joined.Backend != "tmux" || joined.Requested != 3 || len(joined.Agents) != 3 || len(joined.Panes) != 1 || len(joined.Harnesses) != 2 {
		t.Fatalf("joined = %+v", joined)
	}
	if joined.Headless {
		t.Fatal("headless only when every launch is")
	}
	if len(joined.Notes) != 1 || joined.Notes[0] != "note" {
		t.Fatalf("notes = %v", joined.Notes)
	}
}

func TestNoEnvironmentRole(t *testing.T) {
	result, err := index.NoEnvironmentRole("why")
	if err != nil {
		t.Fatal(err)
	}
	variant, err := result.Variant()
	if err != nil {
		t.Fatal(err)
	}
	switch answer := variant.(type) {
	case orchd.EnvironmentAnswer:
		if answer.Outcome != "answer" || answer.Reason != "no-environment-role" || answer.Text != "why" {
			t.Fatalf("result = %+v", answer)
		}
	case orchd.Spawned:
		t.Fatalf("result = %+v, want an environment answer", answer)
	}
}

func TestPlanFor(t *testing.T) {
	settings := spawn.SpawnSettings{Agents: []spawn.SpawnAgentPlan{{Name: "one"}, {Name: "two"}}}
	plan, err := index.PlanFor(settings, "two")
	if err != nil || plan.Name != "two" {
		t.Fatalf("plan = %+v, err = %v", plan, err)
	}
	if _, err := index.PlanFor(settings, "three"); err == nil || err.Error() != "missing spawn plan for three" {
		t.Fatalf("err = %v", err)
	}
}

func TestSpawnedCarriesTuning(t *testing.T) {
	settings := spawn.SpawnSettings{Agents: []spawn.SpawnAgentPlan{{Name: "one", Adapter: orchd.AdapterIdValues[0], Model: "m", Thinking: types.ThinkingLevelHigh}}}
	got, err := index.Spawned(settings, orchd.SpawnCreatedAgent{Key: "k", Handle: "h", Name: "one", Cwd: "/c"})
	if err != nil || got.Key != "k" || got.Model != "m" || got.Thinking != orchd.ThinkingLevel(types.ThinkingLevelHigh) {
		t.Fatalf("got = %+v, err = %v", got, err)
	}
}

func TestAssertWorkUpFront(t *testing.T) {
	none := types.FormIdOneshot
	prompt := "do it"
	idle := spawn.SpawnSettings{Backend: "headless", Agents: []spawn.SpawnAgentPlan{{Name: "a", Form: orchd.Some(none)}}}
	if err := index.AssertWorkUpFront(idle); err == nil || !strings.Contains(err.Error(), "needs its work up front") {
		t.Fatalf("err = %v", err)
	}
	withPrompt := spawn.SpawnSettings{Backend: "headless", Agents: []spawn.SpawnAgentPlan{{Name: "a", Form: orchd.Some(none), Prompt: orchd.Some(prompt)}}}
	if err := index.AssertWorkUpFront(withPrompt); err != nil {
		t.Fatalf("with a prompt: %v", err)
	}
	idle.Host = &types.SpawnHost{Name: "far"}
	if err := index.AssertWorkUpFront(idle); err != nil {
		t.Fatalf("on a linked host: %v", err)
	}
}

func TestFirstWork(t *testing.T) {
	blank := "  "
	if prompt, worker := index.FirstWork(spawn.SpawnAgentPlan{Prompt: orchd.Some(blank)}, orchd.WorkerCallerContext{}); prompt.Set || worker != nil {
		t.Fatalf("blank prompt gave work: %v %v", prompt, worker)
	}
	text := "go"
	prompt, worker := index.FirstWork(spawn.SpawnAgentPlan{Prompt: orchd.Some(text), Adapter: orchd.AdapterIdValues[0]}, orchd.WorkerCallerContext{MaySpawn: true})
	if !prompt.Set || prompt.Value != "go" || worker == nil || !worker.Context.MaySpawn {
		t.Fatalf("prompt = %v, worker = %+v", prompt, worker)
	}
}

func TestCallerEnvironmentRefusesNoRow(t *testing.T) {
	id := "ghost"
	_, err := index.CallerEnvironment(orchd.SelfResult{Id: orchd.Some(id)})
	if err == nil || err.Error() != "spawner ghost has no agent row" {
		t.Fatalf("err = %v", err)
	}
}

func TestHarnessTraitsStartupFromHooks(t *testing.T) {
	adapter := types.AgentAdapter{Id: orchd.AdapterIdValues[0]}
	extension := types.ExtensionRole{Id: "hooks", Hooks: &types.HookReportRole{Reports: []types.HookReport{types.HookReportStart}}}
	traits := index.HarnessTraits(adapter, orchd.Optional[types.FormId]{}, extension)
	if !traits.Startup.Set || traits.Startup.Value != orchd.StartupSignal("start") || traits.Id != orchd.AdapterId(adapter.Id) {
		t.Fatalf("traits = %+v", traits)
	}
	if none := index.HarnessTraits(adapter, orchd.Optional[types.FormId]{}, types.ExtensionRole{Id: "none"}); none.Startup.Set {
		t.Fatalf("no extension has no startup: %+v", none)
	}
}
