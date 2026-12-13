package lifecycle

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ClearedAgent is one agent whose session orchd cleared.
type ClearedAgent struct {
	Key    string
	Handle string
	Name   string
}

// ClearSession clears one agent's session and waits for it to come back ready. orchd does both where
// the agent runs: here, or through its host's orchd, which clears and waits on its own agent.
func ClearSession(ctx context.Context, services types.DaemonClient, target string, steal bool) (ClearedAgent, error) {
	self, err := commands.WhoAmI(ctx, services)
	if err != nil {
		return ClearedAgent{}, err
	}
	resolved, err := commands.ResolveLifecycle(ctx, services, target)
	if err != nil {
		return ClearedAgent{}, err
	}
	if err := commands.RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, steal); err != nil {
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
	if _, err := commands.WriteRpc[wire.ClearSessionResult](ctx, services, "clear-session", map[string]any{"target": resolved.Key}, types.WriteGovernance{Steal: steal}, &waitMs); err != nil {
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
	Harness *string
}

// resetResult is one agent's entry in `orch reset --json`.
type resetResult struct {
	Target  string `json:"target"`
	Cleared bool   `json:"cleared"`
	Ready   bool   `json:"ready"`
}

// resetResults is the JSON a reset prints: the one result when one agent was reset, else the list.
func resetResults(cleared []clearedTuning) any {
	results := make([]resetResult, len(cleared))
	for i, agent := range cleared {
		results[i] = resetResult{Target: agent.Handle, Cleared: true, Ready: true}
	}
	if len(results) == 1 {
		return results[0]
	}
	return results
}

func pinnedLine(agent clearedTuning) string {
	thinking := string(agent.Tuning.Thinking)
	return fmt.Sprintf("Pinned %s to %s.\n", agent.Name, policy.ModelSpec(agent.Tuning.Model, &thinking))
}

func pinTarget(agent clearedTuning) spawn.ModelPin {
	return spawn.ModelPin{Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Model: agent.Tuning.Model, Thinking: types.ThinkingLevel(agent.Tuning.Thinking)}
}

// CmdNew gives each target a fresh session; the same agent keeps the tuning it holds.
func CmdNew(ctx context.Context, services types.DaemonClient, args []string) error {
	lifecycleTargets, err := RequireLifecycleTargets(ctx, services, "reset", args)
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
		resolved, err := commands.ResolveLifecycle(ctx, services, target)
		if err != nil {
			return ownedTarget{}, err
		}
		if err := commands.RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, steal); err != nil {
			return ownedTarget{}, err
		}
		tuning := policy.NoTuning
		var harness *string
		if resolved.View != nil {
			tuning = policy.AgentTuning(resolved.View.Tuning)
			harness = &resolved.View.HarnessId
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
		admitted, err := spawn.AdmitModel(ctx, services, adapter, tuning.Model, &item.Target)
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
			fmt.Printf("Cleared %s's session; ready.\n", agent.Name)
		}
	}
	// A reset that could not re-pin its model left the agent on the wrong one, and re-running reset is
	// idempotent — unlike a spawn, nothing duplicates on retry.
	if warnings := spawn.PinModels(ctx, services, services.Logger, pins); len(warnings) > 0 {
		commands.ExitCode = 1
	}
	if json {
		return commands.PrintJSON(resetResults(cleared), false)
	}
	for _, agent := range cleared {
		fmt.Print(pinnedLine(agent))
	}
	return nil
}
