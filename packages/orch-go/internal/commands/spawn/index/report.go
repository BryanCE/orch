// After orchd launched a fleet: wait for each agent to come up, pin its model, hand it its first
// task, and report. Everything here asks orchd; nothing touches an agent.
package index

import (
	"context"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// spawned is what orchd answered a spawn that launched.
type spawned = orchd.SpawnResultSpawned

// spawnedAgent is one agent orchd launched, with the tuning it launched on.
type spawnedAgent = orchd.SpawnedAgent

// awaitAgentsUp holds one agent-wait per agent until that agent comes up, all at once; it returns only the ones that
// did. Each agent is printed when its own request answers.
func awaitAgentsUp(ctx context.Context, out *output.Output, services types.DaemonClient, created []spawnedAgent, startup orchd.StartupSignal, json bool) ([]spawnedAgent, error) {
	answers, err := util.MapWithLimit(ctx.Done(), created, max(1, len(created)), func(agent spawnedAgent) (bool, error) {
		up, err := spawn.AgentCameUp(ctx, services, agent.Key, startup)
		if err != nil {
			return false, err
		}
		if up && !json {
			out.Print(fmt.Sprintf("Spawned %s\n", agent.Name))
		}
		return up, nil
	})
	if err != nil {
		return nil, err
	}
	up := make([]spawnedAgent, 0, len(created))
	stalled := false
	for i, agent := range created {
		if answers[i] {
			up = append(up, agent)
			continue
		}
		// A stalled agent is a failed spawn: it holds its name and answers no control traffic. Reporting it
		// on stdout while exiting 0 is what let a scripted fleet launch read as success and dispatch into
		// agents that never came up.
		shared.AgentLogger(services.Logger, agent.Key).Error("spawn.stalled", orchlog.Text("handle", agent.Handle), orchlog.Text("name", agent.Name))
		out.Print(fmt.Sprintf("STALLED %s  %s - never came up; try: orch restart %s\n", agent.Handle, agent.Name, agent.Name))
		stalled = true
	}
	if stalled {
		return nil, commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return up, nil
}

// reportShortfall fails a launch that placed fewer agents than were asked for; a warning line and a
// zero exit is how "spawn 3" quietly delivering 1 read as success.
func reportShortfall(out *output.Output, logger types.Logger, requested, placed int64) error {
	if placed >= requested {
		return nil
	}
	return failLaunch(out, logger, "spawn.shortfall", []types.LogField{orchlog.Int("requested", requested), orchlog.Int("placed", placed)}, fmt.Sprintf("placed %d of %d requested agent(s)", placed, requested))
}

// failLaunch records a launch that did not do what was asked: an error in the log, the line on stdout, and a
// failing exit code.
func failLaunch(out *output.Output, logger types.Logger, event string, fields []types.LogField, line string) error {
	logger.Error(event, fields...)
	out.Print(line + "\n")
	return commands.ExitStatus(orchd.ExitCodeFailure)
}

// confirmAgentsCameUp says how many agents actually came up, and whether the harness could say. A
// harness with no start-up presence signal leaves a launch unverifiable, and reporting an unverified
// launch as a success is how a fleet of ghosts reads as a healthy one.
func confirmAgentsCameUp(ctx context.Context, out *output.Output, services types.DaemonClient, traits orchd.HarnessTraits, created []spawnedAgent, json bool) ([]spawnedAgent, bool, error) {
	if traits.Startup.Set {
		up, err := awaitAgentsUp(ctx, out, services, created, traits.Startup.Value, json)
		return up, true, err
	}
	services.Logger.Warn("spawn.unverified", orchlog.Text("adapter", string(traits.Id)), orchlog.Int("count", int64(len(created))))
	out.Print(fmt.Sprintf("warning: %s writes no presence record at session start - %d agent(s) UNVERIFIED; check 'orch status' before dispatching\n", traits.Id, len(created)))
	return nil, false, nil
}

// harnessConfirmation is one harness's agents and the ones that came up; Known is false when the
// harness cannot say.
type harnessConfirmation struct {
	traits orchd.HarnessTraits
	agents []spawnedAgent
	Up     []spawnedAgent
	Known  bool
}

// confirmFleetCameUp confirms each harness's agents by that harness's own start-up signal, all at once.
func confirmFleetCameUp(ctx context.Context, out *output.Output, services types.DaemonClient, spawned spawned, json bool) ([]harnessConfirmation, error) {
	groups := make(map[orchd.AdapterId][]spawnedAgent)
	order := []orchd.AdapterId{}
	for _, agent := range spawned.Agents {
		if _, seen := groups[agent.Harness]; !seen {
			order = append(order, agent.Harness)
		}
		groups[agent.Harness] = append(groups[agent.Harness], agent)
	}
	return util.MapWithLimit(ctx.Done(), order, max(1, len(order)), func(id orchd.AdapterId) (harnessConfirmation, error) {
		var traits *orchd.HarnessTraits
		for i := range spawned.Harnesses {
			if spawned.Harnesses[i].Id == id {
				traits = &spawned.Harnesses[i]
				break
			}
		}
		if traits == nil {
			return harnessConfirmation{}, fmt.Errorf("orchd named no traits for harness %s", id)
		}
		agents := groups[id]
		up, known, err := confirmAgentsCameUp(ctx, out, services, *traits, agents, json)
		if err != nil {
			return harnessConfirmation{}, err
		}
		return harnessConfirmation{traits: *traits, agents: agents, Up: up, Known: known}, nil
	})
}

// registeredCount is how many agents came up, or nil when any harness in the fleet cannot say.
func registeredCount(confirmed []harnessConfirmation) *int {
	total := 0
	for _, group := range confirmed {
		if !group.Known {
			return nil
		}
		total += len(group.Up)
	}
	return &total
}

// writeNotes prints what orchd reported while it launched: warnings and why a launch went headless.
func writeNotes(out *output.Output, notes []string) {
	for _, note := range notes {
		out.Print(fmt.Sprintf("%s\n", note))
	}
}

// reportControlPlaneOutage announces a fleet whose control plane is down, and fails the launch. Panes
// without orchd are UNMANAGED: no message, model pin, or result reaches them, and printing "spawned N
// agent(s)" over that silence is what sent an operator dispatching into a fleet that answered nothing.
// It returns an empty string when orchd answers.
func reportControlPlaneOutage(ctx context.Context, out *output.Output, getenv func(string) string, source client.TimeoutsSource, orchDir types.OrchDir, logger types.Logger, placementCount int) (string, error) {
	found, err := client.DaemonOutage(ctx, source, getenv, orchDir)
	if err != nil {
		return "", err
	}
	if found == nil || *found == "" {
		return "", nil
	}
	outage := *found
	if err := failLaunch(out, logger, "spawn.control-plane-unreachable", []types.LogField{orchlog.Int("panes", int64(placementCount)), orchlog.Text("error", outage)}, fmt.Sprintf("CONTROL PLANE UNREACHABLE - %d pane(s) are UNMANAGED: %s", placementCount, outage)); err != nil {
		return outage, err
	}
	return outage, nil
}

func warnUnregisteredAgents(out *output.Output, logger types.Logger, created, registeredAgents []spawnedAgent) {
	registeredKeys := map[string]bool{}
	for _, agent := range registeredAgents {
		registeredKeys[agent.Key] = true
	}
	for _, agent := range created {
		if !registeredKeys[agent.Key] {
			shared.AgentLogger(logger, agent.Key).Warn("spawn.not-attached", orchlog.Text("name", agent.Name))
			out.Print(fmt.Sprintf("not pinned: %s bridge not attached; try: orch model %s <model>\n", agent.Name, agent.Name))
		}
	}
}

// dispatchRecord is one launch prompt orchd took.
type dispatchRecord = orchd.SpawnDispatchOutput

// dispatchSpawnPrompts hands every launch prompt to orchd. The outbox holds a write whose bridge is
// not attached yet and re-pushes it on attach, so a stalled agent still gets its prompt: skipping it
// here is what turned a slow attach into a dropped dispatch.
func dispatchSpawnPrompts(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, request spawn.SpawnRequest, created []spawnedAgent) ([]dispatchRecord, error) {
	logger := services.Logger
	settingsFile, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	dispatches := []dispatchRecord{}
	maySpawn := placement.MaySpawnBelow(self.Depth, settingsFile.Fleet.MaxDepth)
	for _, agent := range created {
		var prompt orchd.Optional[string]
		for _, plan := range request.Params.Agents {
			if plan.Name == agent.Name {
				prompt = plan.Prompt
				break
			}
		}
		if !prompt.Set {
			continue
		}
		cwd := agent.Cwd
		repliable := self.Id.Set
		workerContext := orchd.WorkerCallerContext{MaySpawn: maySpawn, Cwd: cwd, WorktreeBranch: agent.Branch.Value, SpawnerRepliable: orchd.Some(repliable)}
		dispatched, err := control.DispatchToAgent(ctx, out, services, logger, agent.Key, prompt.Value, types.DispatchToAgentOptions{Harness: agent.Harness, Context: &workerContext})
		if err != nil {
			message := err.Error()
			shared.AgentLogger(logger, agent.Key).Error("spawn.dispatch-failed", orchlog.Text("name", agent.Name), orchlog.Text("error", message))
			out.Print(fmt.Sprintf("warning: could not dispatch %s: %s\n", agent.Name, message))
			continue
		}
		dispatches = append(dispatches, dispatchRecord{Name: agent.Name, Key: agent.Key, Id: string(dispatched.ID), Ack: dispatched.Ack})
		if !request.JSON {
			if err := shared.WriteDelivery(out, orchd.DispatchOutput{Target: agent.Key, Name: agent.Name, Action: orchd.DispatchOutputActionDispatch, Id: string(dispatched.ID), Ack: dispatched.Ack}, shared.DeliveryOptions{}); err != nil {
				return nil, err
			}
		}
	}
	return dispatches, nil
}

func createdAgent(agent spawnedAgent) orchd.SpawnCreatedAgent {
	return orchd.SpawnCreatedAgent{Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Cwd: agent.Cwd, Branch: agent.Branch}
}

func createdAgents(agents []spawnedAgent) []orchd.SpawnCreatedAgent {
	views := make([]orchd.SpawnCreatedAgent, len(agents))
	for i, agent := range agents {
		views[i] = createdAgent(agent)
	}
	return views
}

// pinTargets are the agents orchd launched, as the model pin names them, each waiting on the harness's start-up signal.
func pinTargets(agents []spawnedAgent, startup orchd.Optional[orchd.StartupSignal]) []spawn.ModelPin {
	targets := make([]spawn.ModelPin, len(agents))
	for i, agent := range agents {
		targets[i] = spawn.ModelPin{Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Model: agent.Model, Thinking: types.ThinkingLevel(agent.Thinking), Startup: startup}
	}
	return targets
}

// takesModelGroups keeps the confirmed harnesses that are known and whose running session takes a model pin.
func takesModelGroups(confirmed []harnessConfirmation) []harnessConfirmation {
	pinnable := []harnessConfirmation{}
	for _, group := range confirmed {
		if group.traits.TakesModel && group.Known {
			pinnable = append(pinnable, group)
		}
	}
	return pinnable
}

// pinTargetsOf warns about unregistered agents and lists the model pin each group's agents need.
func pinTargetsOf(out *output.Output, logger types.Logger, groups []harnessConfirmation) []spawn.ModelPin {
	pins := []spawn.ModelPin{}
	for _, group := range groups {
		warnUnregisteredAgents(out, logger, group.agents, group.Up)
		pins = append(pins, pinTargets(group.Up, group.traits.Startup)...)
	}
	return pins
}

// optionalRegistered wraps the registered count for the JSON report when one was counted.
func optionalRegistered(registered *int) orchd.Optional[float64] {
	var registeredOutput orchd.Optional[float64]
	if registered != nil {
		value := float64(*registered)
		registeredOutput = orchd.Some(value)
	}
	return registeredOutput
}

// reportSpawnResults confirms a placed fleet came up, pins each model a running session takes,
// dispatches the launch prompts, and reports.
func reportSpawnResults(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, request spawn.SpawnRequest, spawned spawned) error {
	logger := services.Logger
	created := spawned.Agents
	if err := reportShortfall(out, logger, spawned.Requested, int64(len(created))); err != nil {
		return err
	}
	confirmed, err := confirmFleetCameUp(ctx, out, services, spawned, request.JSON)
	if err != nil {
		return err
	}
	registered := registeredCount(confirmed)
	// A harness that cannot change a running session's model launched on it already.
	pins := pinTargetsOf(out, logger, takesModelGroups(confirmed))
	warnings := spawn.PinModels(ctx, out, services, logger, pins)
	dispatches, err := dispatchSpawnPrompts(ctx, out, services, self, request, created)
	if err != nil {
		return err
	}
	outage := ""
	if len(warnings) > 0 {
		outage, err = reportControlPlaneOutage(ctx, out, services.Getenv, services.Settings, services.OrchDir, logger, len(created))
		if err != nil {
			return err
		}
	}
	if !request.JSON {
		return nil
	}
	daemon := "ok"
	if outage != "" {
		daemon = outage
	}
	if warnings == nil {
		warnings = []string{}
	}
	registeredOutput := optionalRegistered(registered)
	return commands.PrintJSON(out, orchd.SpawnPlaced{Backend: string(spawned.Backend), Tab: spawned.Tab, Agents: createdAgents(created), Requested: float64(spawned.Requested), Created: float64(len(created)), Registered: registeredOutput, Warnings: warnings, Dispatches: dispatches, Daemon: daemon}, false)
}

// reportHeadlessSpawn reports a headless fleet: the same gate the placed path uses, since returning
// before an agent comes up hands the caller a key it cannot dispatch to yet. An agent on another host
// comes up to that host's orchd, never this one, so nothing here watches for it.
func reportHeadlessSpawn(ctx context.Context, out *output.Output, services types.DaemonClient, request spawn.SpawnRequest, spawned spawned) error {
	created := spawned.Agents
	if err := reportShortfall(out, services.Logger, spawned.Requested, int64(len(created))); err != nil {
		return err
	}
	if spawned.Host.Set {
		if request.JSON {
			panes := make([]orchd.SpawnPaneOutput, len(spawned.Panes))
			for i, pane := range spawned.Panes {
				panes[i] = orchd.SpawnPaneOutput{Key: pane.Key, Handle: pane.Handle}
			}
			return commands.PrintJSON(out, orchd.SpawnRemote{Backend: string(spawned.Backend), Host: spawned.Host.Value, Agents: createdAgents(created), Panes: panes, Requested: float64(spawned.Requested), Created: float64(len(created)), Registered: nil}, false)
		}
		for _, agent := range created {
			shown := ""
			for _, pane := range spawned.Panes {
				if pane.Key == agent.Key {
					shown = fmt.Sprintf(" Pane %s shows it here.", pane.Handle)
					break
				}
			}
			out.Print(fmt.Sprintf("%s  %s - started on %s.%s orch monitor follows it.\n", agent.Key, agent.Name, spawned.Host.Value, shown))
		}
		return nil
	}
	confirmed, err := confirmFleetCameUp(ctx, out, services, spawned, request.JSON)
	if err != nil {
		return err
	}
	if !request.JSON {
		return nil
	}
	registered := registeredCount(confirmed)
	var registeredOutput orchd.Optional[float64]
	if registered != nil {
		value := float64(*registered)
		registeredOutput = orchd.Some(value)
	}
	return commands.PrintJSON(out, orchd.SpawnHeadless{Backend: string(spawned.Backend), Agents: createdAgents(created), Requested: float64(spawned.Requested), Created: float64(len(created)), Registered: registeredOutput}, false)
}
