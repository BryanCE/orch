package lifecycle

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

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

// clearedAgent is one agent whose session orchd cleared.
type clearedAgent struct {
	Key    string `json:"key"`
	Handle string `json:"handle"`
	Name   string `json:"name"`
}

// ClearSession clears one agent's session and waits for it to come back ready. orchd does both where
// the agent runs: here, or through its host's orchd, which clears and waits on its own agent.
func ClearSession(ctx context.Context, out *output.Output, services types.DaemonClient, target string, steal bool) (clearedAgent, error) {
	self, err := commands.WhoAmI(ctx, out, services)
	if err != nil {
		return clearedAgent{}, err
	}
	resolved, err := commands.ResolveOwnedLifecycle(ctx, out, services, self, target, steal)
	if err != nil {
		return clearedAgent{}, err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return clearedAgent{}, err
	}
	hostWait, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return clearedAgent{}, err
	}
	waitMs := settings.Timeouts.ResetReadyMS + hostWait
	if _, err := commands.WriteRpc(ctx, out, services, wire.ClearSessionCall(wire.ClearSessionParams{Target: resolved.Key}), types.WriteGovernance{Steal: steal}, &waitMs); err != nil {
		return clearedAgent{}, err
	}
	return clearedAgent{Key: resolved.Key, Handle: commands.PlaceLabel(resolved), Name: commands.LifecycleTargetName(resolved)}, nil
}

// clearedTuning is a cleared agent with the tuning it runs on.
type clearedTuning struct {
	clearedAgent
	tuning policy.Tuning
}

// resetPlan is what one reset does once its model is admitted.
type resetPlan struct {
	target   string
	pinnable bool
	Tuning   policy.Tuning
}

// ownedTarget is one reset target whose ownership was checked.
type ownedTarget struct {
	Target  string
	key     string
	tuning  policy.AgentTuning
	Harness orchd.Optional[string]
}

// resetResults is the json a reset prints: the one result when one agent was reset, else the list.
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
	thinking := string(agent.tuning.Thinking)
	return fmt.Sprintf("Pinned %s to %s.\n", agent.Name, policy.ModelSpec(agent.tuning.Model, orchd.Some(thinking)))
}

func pinTarget(agent clearedTuning) spawn.ModelPin {
	return spawn.ModelPin{Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Model: agent.tuning.Model, Thinking: types.ThinkingLevel(agent.tuning.Thinking)}
}

// resolveOwnedResetTargets checks that each reset target is owned by this caller before any model is resolved.
func resolveOwnedResetTargets(ctx context.Context, out *output.Output, services types.DaemonClient, required requiredTargets) ([]ownedTarget, error) {
	return util.MapWithLimit(ctx.Done(), required.Targets, max(1, len(required.Targets)), func(target string) (ownedTarget, error) {
		resolved, err := commands.ResolveOwnedLifecycle(ctx, out, services, required.self, target, required.steal)
		if err != nil {
			return ownedTarget{}, err
		}
		tuning := policy.AgentTuning{}
		var harness orchd.Optional[string]
		if resolved.View != nil {
			tuning = policy.PinnedTuning(*resolved.View)
			harness = orchd.Some(resolved.View.HarnessId)
		}
		return ownedTarget{Target: target, key: resolved.Key, tuning: tuning, Harness: harness}, nil
	})
}

// planResetTargets resolves and admits each owned target's model before any session is cleared.
// Each agent keeps the tuning it holds unless this reset names another: a reset clears the session,
// never the model the orchestrator chose.
func planResetTargets(ctx context.Context, out *output.Output, services types.DaemonClient, required requiredTargets, settings types.OrchSettings, owned []ownedTarget) ([]resetPlan, error) {
	flags := required.selection
	return util.MapWithLimit(ctx.Done(), owned, max(1, len(owned)), func(item ownedTarget) (resetPlan, error) {
		adapter, err := commands.AgentAdapter(flags, settings, item.Harness)
		if err != nil {
			return resetPlan{}, err
		}
		pinned := item.tuning
		tuning, err := session.ResolveTuningOrDie(flags, settings, adapter, &pinned)
		if err != nil {
			return resetPlan{}, err
		}
		admitted, err := spawn.AdmitModel(ctx, out, services, adapter, tuning.Model, orchd.Some(item.Target))
		if err != nil {
			return resetPlan{}, err
		}
		if err := spawn.RefuseModelChange(adapter, admitted, pinned.Model, admitted.Model); err != nil {
			return resetPlan{}, err
		}
		tuning.Model = admitted.Model
		return resetPlan{target: item.Target, pinnable: admitted.TakesModel, Tuning: tuning}, nil
	})
}

// clearResetSessions clears each planned session in order, prints a line per agent for a text run,
// and returns the cleared agents with the model pins to re-apply.
func clearResetSessions(ctx context.Context, out *output.Output, services types.DaemonClient, plans []resetPlan, steal bool, asJSON bool) ([]clearedTuning, []spawn.ModelPin, error) {
	cleared := []clearedTuning{}
	pins := []spawn.ModelPin{}
	for _, plan := range plans {
		agent, err := ClearSession(ctx, out, services, plan.target, steal)
		if err != nil {
			return nil, nil, err
		}
		item := clearedTuning{clearedAgent: agent, tuning: plan.Tuning}
		cleared = append(cleared, item)
		if plan.pinnable {
			pins = append(pins, pinTarget(item))
		}
		if !asJSON {
			out.Print(fmt.Sprintf("Cleared %s's session; ready.\n", agent.Name))
		}
	}
	return cleared, pins, nil
}

// CmdNew gives each target a fresh session; the same agent keeps the tuning it holds.
func CmdNew(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	lifecycleTargets, err := requireLifecycleTargets(ctx, out, services, "reset", args)
	if err != nil {
		return err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	// Check ownership before resolving model configuration: a driving verb must name a live foreign
	// holder even when this caller has no model selected.
	owned, err := resolveOwnedResetTargets(ctx, out, services, lifecycleTargets)
	if err != nil {
		return err
	}
	plans, err := planResetTargets(ctx, out, services, lifecycleTargets, settings, owned)
	if err != nil {
		return err
	}
	cleared, pins, err := clearResetSessions(ctx, out, services, plans, lifecycleTargets.steal, lifecycleTargets.json)
	if err != nil {
		return err
	}
	// A reset that could not re-pin its model left the agent on the wrong one, and re-running reset is
	// idempotent — unlike a spawn, nothing duplicates on retry.
	warnings := spawn.PinModels(ctx, out, services, services.Logger, pins)
	if lifecycleTargets.json {
		output, err := resetResults(cleared)
		if err != nil {
			return err
		}
		if err := commands.PrintJSON(out, output, false); err != nil {
			return err
		}
	} else {
		for _, agent := range cleared {
			out.Print(pinnedLine(agent))
		}
	}
	if len(warnings) > 0 {
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return nil
}
