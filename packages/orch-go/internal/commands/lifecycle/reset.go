package lifecycle

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ClearedAgent is one agent whose session orchd cleared.
type ClearedAgent struct {
	Key    string `json:"key"`
	Handle string `json:"handle"`
	Name   string `json:"name"`
}

// ClearSession clears one agent's session and waits for it to come back ready. orchd does both where
// the agent runs: here, or through its host's orchd, which clears and waits on its own agent.
func ClearSession(ctx context.Context, services types.DaemonClient, target string, steal bool) (ClearedAgent, error) {
	self, err := commands.WhoAmI(ctx, services)
	if err != nil {
		return ClearedAgent{}, err
	}
	resolved, err := commands.ResolveOwnedLifecycle(ctx, services, self, target, steal)
	if err != nil {
		return ClearedAgent{}, err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return ClearedAgent{}, err
	}
	hostWait, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return ClearedAgent{}, err
	}
	waitMs := settings.Timeouts.ResetReadyMS + hostWait
	if _, err := commands.WriteRpc(ctx, services, wire.ClearSessionCall(wire.ClearSessionParams{Target: resolved.Key}), types.WriteGovernance{Steal: steal}, &waitMs); err != nil {
		return ClearedAgent{}, err
	}
	return ClearedAgent{Key: resolved.Key, Handle: commands.PlaceLabel(resolved), Name: commands.LifecycleTargetName(resolved)}, nil
}

// clearedTuning is a cleared agent with the tuning it runs on.
type clearedTuning struct {
	ClearedAgent
	Tuning policy.Tuning
}

// resetPlan is what one reset does once its model is admitted.
type resetPlan struct {
	Target   string
	Pinnable bool
	Tuning   policy.Tuning
}

// ownedTarget is one reset target whose ownership was checked.
type ownedTarget struct {
	Target  string
	Key     string
	Tuning  policy.AgentTuning
	Harness orchd.Optional[string]
}

// resetResults is the JSON a reset prints: the one result when one agent was reset, else the list.
func resetResults(cleared []clearedTuning) (orchd.ResetOutput, error) {
	results := make([]orchd.ResetResult, len(cleared))
	for i, agent := range cleared {
		results[i] = orchd.ResetResult{Target: agent.Handle, Cleared: true, Ready: true}
	}
	output := orchd.ResetOutput{}
	if len(results) == 1 {
		return output, output.FromResetResult(results[0])
	}
	return output, output.FromResetOutput1(results)
}

func pinnedLine(agent clearedTuning) string {
	thinking := string(agent.Tuning.Thinking)
	return fmt.Sprintf("Pinned %s to %s.\n", agent.Name, policy.ModelSpec(agent.Tuning.Model, orchd.Some(thinking)))
}

func pinTarget(agent clearedTuning) spawn.ModelPin {
	return spawn.ModelPin{Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Model: agent.Tuning.Model, Thinking: types.ThinkingLevel(agent.Tuning.Thinking)}
}

// CmdNew gives each target a fresh session; the same agent keeps the tuning it holds.
func CmdNew(ctx context.Context, services types.DaemonClient, args []string) error {
	lifecycleTargets, err := requireLifecycleTargets(ctx, services, "reset", args)
	if err != nil {
		return err
	}
	self, targets, json, steal, flags := lifecycleTargets.Self, lifecycleTargets.Targets, lifecycleTargets.JSON, lifecycleTargets.Steal, lifecycleTargets.Selection
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	// Check ownership before resolving model configuration: a driving verb must name a live foreign
	// holder even when this caller has no model selected.
	owned, err := util.MapWithLimit(ctx.Done(), targets, max(1, len(targets)), func(target string) (ownedTarget, error) {
		resolved, err := commands.ResolveOwnedLifecycle(ctx, services, self, target, steal)
		if err != nil {
			return ownedTarget{}, err
		}
		tuning := policy.AgentTuning{}
		var harness orchd.Optional[string]
		if resolved.View != nil {
			tuning = policy.PinnedTuning(*resolved.View)
			harness = orchd.Some(resolved.View.HarnessId)
		}
		return ownedTarget{Target: target, Key: resolved.Key, Tuning: tuning, Harness: harness}, nil
	})
	if err != nil {
		return err
	}
	// Each agent keeps the tuning it holds unless this reset names another: a reset clears the session,
	// never the model the orchestrator chose.
	plans, err := util.MapWithLimit(ctx.Done(), owned, max(1, len(owned)), func(item ownedTarget) (resetPlan, error) {
		adapter, err := commands.AgentAdapter(flags, settings, item.Harness)
		if err != nil {
			return resetPlan{}, err
		}
		pinned := item.Tuning
		tuning, err := session.ResolveTuningOrDie(flags, settings, adapter, &pinned)
		if err != nil {
			return resetPlan{}, err
		}
		admitted, err := spawn.AdmitModel(ctx, services, adapter, tuning.Model, orchd.Some(item.Target))
		if err != nil {
			return resetPlan{}, err
		}
		if err := spawn.RefuseModelChange(adapter, admitted, pinned.Model, admitted.Model); err != nil {
			return resetPlan{}, err
		}
		tuning.Model = admitted.Model
		return resetPlan{Target: item.Target, Pinnable: admitted.TakesModel, Tuning: tuning}, nil
	})
	if err != nil {
		return err
	}
	cleared := []clearedTuning{}
	pins := []spawn.ModelPin{}
	for _, plan := range plans {
		agent, err := ClearSession(ctx, services, plan.Target, steal)
		if err != nil {
			return err
		}
		item := clearedTuning{ClearedAgent: agent, Tuning: plan.Tuning}
		cleared = append(cleared, item)
		if plan.Pinnable {
			pins = append(pins, pinTarget(item))
		}
		if !json {
			commands.Stdout.Print(fmt.Sprintf("Cleared %s's session; ready.\n", agent.Name))
		}
	}
	// A reset that could not re-pin its model left the agent on the wrong one, and re-running reset is
	// idempotent — unlike a spawn, nothing duplicates on retry.
	if warnings := spawn.PinModels(ctx, services, services.Logger, pins); len(warnings) > 0 {
		commands.ExitCode = orchd.ExitCodeFailure
	}
	if json {
		output, err := resetResults(cleared)
		if err != nil {
			return err
		}
		return commands.PrintJSON(output, false)
	}
	for _, agent := range cleared {
		commands.Stdout.Print(pinnedLine(agent))
	}
	return nil
}
