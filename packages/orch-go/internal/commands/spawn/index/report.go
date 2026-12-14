// After orchd launched a fleet: wait for each agent to come up, pin its model, hand it its first
// task, and report. Everything here asks orchd; nothing touches an agent.
package index

import (
	"context"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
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

// Spawned is what orchd answered a spawn that launched.
type Spawned = orchd.SpawnResultSpawned

// SpawnedAgent is one agent orchd launched, with the tuning it launched on.
type SpawnedAgent = orchd.SpawnedAgent

func spawnLogger(logger types.Logger, key string) types.Logger {
	if key != "" && shared.IsAgentId(key) {
		return logger.ForAgent(key)
	}
	return logger
}

// awaitAgentsUp holds one agent-wait per agent until that agent comes up, all at once; it returns only the ones that
// did. Each agent is printed when its own request answers.
func awaitAgentsUp(ctx context.Context, services types.DaemonClient, created []SpawnedAgent, startup orchd.StartupSignal, json bool) ([]SpawnedAgent, error) {
	answers, err := util.MapWithLimit(ctx.Done(), created, max(1, len(created)), func(agent SpawnedAgent) (bool, error) {
		up, err := spawn.AgentCameUp(ctx, services, agent.Key, startup)
		if err != nil {
			return false, err
		}
		if up && !json {
			fmt.Fprintf(commands.Stdout, "Spawned %s\n", agent.Name)
		}
		return up, nil
	})
	if err != nil {
		return nil, err
	}
	up := make([]SpawnedAgent, 0, len(created))
	for i, agent := range created {
		if answers[i] {
			up = append(up, agent)
			continue
		}
		// A stalled agent is a failed spawn: it holds its name and answers no control traffic. Reporting it
		// on stdout while exiting 0 is what let a scripted fleet launch read as success and dispatch into
		// agents that never came up.
		spawnLogger(services.Logger, agent.Key).Error("spawn.stalled", orchlog.Fields(map[string]any{"handle": agent.Handle, "name": agent.Name}), nil)
		fmt.Fprintf(commands.Stdout, "STALLED %s  %s - never came up; try: orch restart %s\n", agent.Handle, agent.Name, agent.Name)
		commands.ExitCode = orchd.ExitCodeFailure
	}
	return up, nil
}

// reportShortfall fails a launch that placed fewer agents than were asked for; a warning line and a
// zero exit is how "spawn 3" quietly delivering 1 read as success.
func reportShortfall(logger types.Logger, requested, placed int64) {
	if placed >= requested {
		return
	}
	failLaunch(logger, "spawn.shortfall", map[string]any{"requested": requested, "placed": placed}, fmt.Sprintf("placed %d of %d requested agent(s)", placed, requested))
}

// failLaunch records a launch that did not do what was asked: an error in the log, the line on stdout, and a
// failing exit code.
func failLaunch(logger types.Logger, event string, fields map[string]any, line string) {
	logger.Error(event, orchlog.Fields(fields), nil)
	fmt.Fprintln(commands.Stdout, line)
	commands.ExitCode = orchd.ExitCodeFailure
}

// confirmAgentsCameUp says how many agents actually came up, and whether the harness could say. A
// harness with no start-up presence signal leaves a launch unverifiable, and reporting an unverified
// launch as a success is how a fleet of ghosts reads as a healthy one.
func confirmAgentsCameUp(ctx context.Context, services types.DaemonClient, traits orchd.HarnessTraits, created []SpawnedAgent, json bool) ([]SpawnedAgent, bool, error) {
	if traits.Startup != nil {
		up, err := awaitAgentsUp(ctx, services, created, *traits.Startup, json)
		return up, true, err
	}
	services.Logger.Warn("spawn.unverified", orchlog.Fields(map[string]any{"adapter": traits.Id, "count": len(created)}), nil)
	fmt.Fprintf(commands.Stdout, "warning: %s writes no presence record at session start - %d agent(s) UNVERIFIED; check 'orch status' before dispatching\n", traits.Id, len(created))
	return nil, false, nil
}

// HarnessConfirmation is one harness's agents and the ones that came up; Known is false when the
// harness cannot say.
type HarnessConfirmation struct {
	Traits orchd.HarnessTraits
	Agents []SpawnedAgent
	Up     []SpawnedAgent
	Known  bool
}

// confirmFleetCameUp confirms each harness's agents by that harness's own start-up signal, all at once.
func confirmFleetCameUp(ctx context.Context, services types.DaemonClient, spawned Spawned, json bool) ([]HarnessConfirmation, error) {
	groups := map[orchd.AdapterId][]SpawnedAgent{}
	order := []orchd.AdapterId{}
	for _, agent := range spawned.Agents {
		if _, seen := groups[agent.Harness]; !seen {
			order = append(order, agent.Harness)
		}
		groups[agent.Harness] = append(groups[agent.Harness], agent)
	}
	return util.MapWithLimit(ctx.Done(), order, max(1, len(order)), func(id orchd.AdapterId) (HarnessConfirmation, error) {
		var traits *orchd.HarnessTraits
		for i := range spawned.Harnesses {
			if spawned.Harnesses[i].Id == id {
				traits = &spawned.Harnesses[i]
				break
			}
		}
		if traits == nil {
			return HarnessConfirmation{}, fmt.Errorf("orchd named no traits for harness %s", id)
		}
		agents := groups[id]
		up, known, err := confirmAgentsCameUp(ctx, services, *traits, agents, json)
		if err != nil {
			return HarnessConfirmation{}, err
		}
		return HarnessConfirmation{Traits: *traits, Agents: agents, Up: up, Known: known}, nil
	})
}

// registeredCount is how many agents came up, or nil when any harness in the fleet cannot say.
func registeredCount(confirmed []HarnessConfirmation) *int {
	total := 0
	for _, group := range confirmed {
		if !group.Known {
			return nil
		}
		total += len(group.Up)
	}
	return &total
}

// WriteNotes prints what orchd reported while it launched: warnings and why a launch went headless.
func WriteNotes(notes []string) {
	for _, note := range notes {
		fmt.Fprintf(commands.Stdout, "%s\n", note)
	}
}

// reportControlPlaneOutage announces a fleet whose control plane is down, and fails the launch. Panes
// without orchd are UNMANAGED: no message, model pin, or result reaches them, and printing "Spawned N
// agent(s)" over that silence is what sent an operator dispatching into a fleet that answered nothing.
// It returns an empty string when orchd answers.
func reportControlPlaneOutage(ctx context.Context, orchDir types.OrchDir, logger types.Logger, placementCount int) (string, error) {
	found, err := client.DaemonOutage(ctx, os.Getenv, orchDir)
	if err != nil {
		return "", err
	}
	if found == nil || *found == "" {
		return "", nil
	}
	outage := *found
	failLaunch(logger, "spawn.control-plane-unreachable", map[string]any{"panes": placementCount, "error": outage}, fmt.Sprintf("CONTROL PLANE UNREACHABLE - %d pane(s) are UNMANAGED: %s", placementCount, outage))
	return outage, nil
}

func warnUnregisteredAgents(logger types.Logger, created, registeredAgents []SpawnedAgent) {
	registeredKeys := map[string]bool{}
	for _, agent := range registeredAgents {
		registeredKeys[agent.Key] = true
	}
	for _, agent := range created {
		if !registeredKeys[agent.Key] {
			spawnLogger(logger, agent.Key).Warn("spawn.not-attached", orchlog.Fields(map[string]any{"name": agent.Name}), nil)
			fmt.Fprintf(commands.Stdout, "not pinned: %s bridge not attached; try: orch model %s <model>\n", agent.Name, agent.Name)
		}
	}
}

// dispatchRecord is one launch prompt orchd took.
type dispatchRecord struct {
	Name string            `json:"name"`
	Key  string            `json:"key"`
	Id   string            `json:"id"`
	Ack  types.DeliveryAck `json:"ack"`
}

// dispatchSpawnPrompts hands every launch prompt to orchd. The outbox holds a write whose bridge is
// not attached yet and re-pushes it on attach, so a stalled agent still gets its prompt: skipping it
// here is what turned a slow attach into a dropped dispatch.
func dispatchSpawnPrompts(ctx context.Context, services types.DaemonClient, self commands.CallerSelf, request spawn.SpawnRequest, created []SpawnedAgent) ([]dispatchRecord, error) {
	logger := services.Logger
	settingsFile, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	dispatches := []dispatchRecord{}
	maySpawn := placement.MaySpawnBelow(self.Depth, settingsFile.Fleet.MaxDepth)
	for _, agent := range created {
		var prompt *string
		for _, plan := range request.Params.Agents {
			if plan.Name == agent.Name {
				prompt = plan.Prompt
				break
			}
		}
		if prompt == nil {
			continue
		}
		cwd := agent.Cwd
		repliable := self.Id != nil
		workerContext := orchd.WorkerCallerContext{MaySpawn: maySpawn, Cwd: &cwd, WorktreeBranch: agent.Branch, SpawnerRepliable: &repliable}
		dispatched, err := control.DispatchToAgent(ctx, services, logger, agent.Key, *prompt, types.DispatchToAgentOptions{Harness: agent.Harness, Context: &workerContext})
		if err != nil {
			message := util.ErrorMessage(err)
			spawnLogger(logger, agent.Key).Error("spawn.dispatch-failed", orchlog.Fields(map[string]any{"name": agent.Name, "error": message}), nil)
			fmt.Fprintf(commands.Stdout, "warning: could not dispatch %s: %s\n", agent.Name, message)
			continue
		}
		dispatches = append(dispatches, dispatchRecord{Name: agent.Name, Key: agent.Key, Id: dispatched.ID, Ack: dispatched.Ack})
		if !request.JSON {
			if err := shared.WriteDelivery(shared.Delivery{Target: agent.Key, Name: agent.Name, Action: shared.DeliveryActionDispatch, ID: dispatched.ID, Ack: dispatched.Ack}, shared.DeliveryOptions{}); err != nil {
				return nil, err
			}
		}
	}
	return dispatches, nil
}

// createdAgentView is an agent as a spawn's JSON names it.
type createdAgentView struct {
	Key    string  `json:"key"`
	Handle string  `json:"handle"`
	Name   string  `json:"name"`
	Cwd    string  `json:"cwd"`
	Branch *string `json:"branch"`
}

func createdAgent(agent SpawnedAgent) createdAgentView {
	return createdAgentView{Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Cwd: agent.Cwd, Branch: agent.Branch}
}

func createdAgents(agents []SpawnedAgent) []createdAgentView {
	views := make([]createdAgentView, len(agents))
	for i, agent := range agents {
		views[i] = createdAgent(agent)
	}
	return views
}

// pinTargets are the agents orchd launched, as the model pin names them, each waiting on the harness's start-up signal.
func pinTargets(agents []SpawnedAgent, startup *orchd.StartupSignal) []spawn.ModelPin {
	targets := make([]spawn.ModelPin, len(agents))
	for i, agent := range agents {
		targets[i] = spawn.ModelPin{Key: agent.Key, Handle: agent.Handle, Name: agent.Name, Model: agent.Model, Thinking: types.ThinkingLevel(agent.Thinking), Startup: startup}
	}
	return targets
}

// placedReport is what a placed fleet's --json prints.
type placedReport struct {
	Backend    string             `json:"backend"`
	Tab        any                `json:"tab"`
	Agents     []createdAgentView `json:"agents"`
	Requested  int64              `json:"requested"`
	Created    int                `json:"created"`
	Registered *int               `json:"registered"`
	Warnings   []string           `json:"warnings"`
	Dispatches []dispatchRecord   `json:"dispatches"`
	Daemon     string             `json:"daemon"`
}

// ReportSpawnResults confirms a placed fleet came up, pins each model a running session takes,
// dispatches the launch prompts, and reports.
func ReportSpawnResults(ctx context.Context, services types.DaemonClient, self commands.CallerSelf, request spawn.SpawnRequest, spawned Spawned) error {
	logger := services.Logger
	created := spawned.Agents
	reportShortfall(logger, spawned.Requested, int64(len(created)))
	confirmed, err := confirmFleetCameUp(ctx, services, spawned, request.JSON)
	if err != nil {
		return err
	}
	registered := registeredCount(confirmed)
	// A harness that cannot change a running session's model launched on it already.
	pinnable := []HarnessConfirmation{}
	for _, group := range confirmed {
		if group.Traits.TakesModel && group.Known {
			pinnable = append(pinnable, group)
		}
	}
	pins := []spawn.ModelPin{}
	for _, group := range pinnable {
		warnUnregisteredAgents(logger, group.Agents, group.Up)
		pins = append(pins, pinTargets(group.Up, group.Traits.Startup)...)
	}
	warnings := spawn.PinModels(ctx, services, logger, pins)
	dispatches, err := dispatchSpawnPrompts(ctx, services, self, request, created)
	if err != nil {
		return err
	}
	outage := ""
	if len(warnings) > 0 {
		outage, err = reportControlPlaneOutage(ctx, services.OrchDir, logger, len(created))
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
	return commands.PrintJSON(placedReport{Backend: string(spawned.Backend), Tab: spawned.Tab, Agents: createdAgents(created), Requested: spawned.Requested, Created: len(created), Registered: registered, Warnings: warnings, Dispatches: dispatches, Daemon: daemon}, false)
}

// hostReport is what a fleet started on another host prints under --json.
type hostReport struct {
	Backend    string             `json:"backend"`
	Host       any                `json:"host"`
	Agents     []createdAgentView `json:"agents"`
	Panes      any                `json:"panes"`
	Requested  int64              `json:"requested"`
	Created    int                `json:"created"`
	Registered *int               `json:"registered"`
}

// headlessReport is what a headless fleet prints under --json.
type headlessReport struct {
	Backend    string             `json:"backend"`
	Agents     []createdAgentView `json:"agents"`
	Requested  int64              `json:"requested"`
	Created    int                `json:"created"`
	Registered *int               `json:"registered"`
}

// ReportHeadlessSpawn reports a headless fleet: the same gate the placed path uses, since returning
// before an agent comes up hands the caller a key it cannot dispatch to yet. An agent on another host
// comes up to that host's orchd, never this one, so nothing here watches for it.
func ReportHeadlessSpawn(ctx context.Context, services types.DaemonClient, request spawn.SpawnRequest, spawned Spawned) error {
	created := spawned.Agents
	reportShortfall(services.Logger, spawned.Requested, int64(len(created)))
	if spawned.Host != nil {
		if request.JSON {
			return commands.PrintJSON(hostReport{Backend: string(spawned.Backend), Host: spawned.Host, Agents: createdAgents(created), Panes: spawned.Panes, Requested: spawned.Requested, Created: len(created)}, false)
		}
		for _, agent := range created {
			shown := ""
			for _, pane := range spawned.Panes {
				if pane.Key == agent.Key {
					shown = fmt.Sprintf(" Pane %s shows it here.", pane.Handle)
					break
				}
			}
			fmt.Fprintf(commands.Stdout, "%s  %s - started on %s.%s orch monitor follows it.\n", agent.Key, agent.Name, *spawned.Host, shown)
		}
		return nil
	}
	confirmed, err := confirmFleetCameUp(ctx, services, spawned, request.JSON)
	if err != nil {
		return err
	}
	if !request.JSON {
		return nil
	}
	return commands.PrintJSON(headlessReport{Backend: string(spawned.Backend), Agents: createdAgents(created), Requested: spawned.Requested, Created: len(created), Registered: registeredCount(confirmed)}, false)
}
