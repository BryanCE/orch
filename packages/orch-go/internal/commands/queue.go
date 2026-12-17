package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// renderQueueTasks prints the queue as a table, or says it is empty.
func renderQueueTasks(out *output.Output, tasks []types.TaskRec, now time.Time) {
	if len(tasks) == 0 {
		out.Print("No queue tasks.\n")
		return
	}
	headers := []string{"ID", "STATE", "LANE", "ATTEMPTS", "AGENT", "TASK", "ERROR"}
	caps := []int{36, 10, 16, 8, 16, 60, 40}
	rows := make([][]string, len(tasks))
	for i, task := range tasks {
		state := string(task.State)
		if types.TaskIsStale(task, now) {
			state += " (stale)"
		}
		lane := "-"
		if task.Opts.Lane != "" {
			lane = string(task.Opts.Lane)
		}
		agent, failure := "-", ""
		if len(task.Attempts) > 0 {
			attempt := task.Attempts[len(task.Attempts)-1]
			if attempt.AgentId != "" {
				agent = attempt.AgentId
			}
			if attempt.Error.Set {
				failure = attempt.Error.Value
			}
		}
		rows[i] = []string{task.Id, state, lane, strconv.Itoa(len(task.Attempts)), agent, task.Text, failure}
	}
	out.Print(text.RenderTable(headers, rows, caps) + "\n")
}

func writeQueueTasks(out *output.Output, tasks []types.TaskRec, jsonOut bool, now time.Time) {
	if jsonOut {
		if tasks == nil {
			tasks = []types.TaskRec{}
		}
		out.Print(orchjson.Text(tasks, true) + "\n")
	} else {
		renderQueueTasks(out, tasks, now)
	}
}

func writeQueueTask(out *output.Output, task types.TaskRec, jsonOut bool, plainText string) {
	if jsonOut {
		out.Print(orchjson.Text(task, true) + "\n")
	} else {
		out.Print(plainText + "\n")
	}
}

// withQueueCaller runs a queue verb against the daemon as the registered caller; any failure is a refusal.
func withQueueCaller(ctx context.Context, out *output.Output, services types.DaemonClient, run func(callerID types.AgentId) error) error {
	callerID, err := callerId(ctx, out, services)
	if err == nil {
		err = run(types.AgentId(callerID))
	}
	if err != nil {
		return refusal.Die(err.Error())
	}
	return nil
}

// orchAgent is the orch agent a target names, through the one resolver. A pane orch did not spawn has no queue.
func orchAgent(ctx context.Context, out *output.Output, services types.DaemonClient, target string) (orchd.AgentView, error) {
	resolved, err := ResolveEntity(ctx, out, services, target, ResolveOptions{})
	if err != nil {
		return orchd.AgentView{}, err
	}
	if resolved.View == nil {
		return orchd.AgentView{}, refusal.Die(fmt.Sprintf("Target %q is not an agent orch spawned.", target))
	}
	return *resolved.View, nil
}

// scopeFromFlags is one of the three scopes, chosen at enqueue. A pack is named by its root agent, so --pack accepts any member and resolves to the root: the scope is the pack, never the member that named it.
//
// No flag returns no selection: the facade fills in the enqueuer's own pack, and saying so here would be a second place that decides the default.
func scopeFromFlags(ctx context.Context, out *output.Output, services types.DaemonClient, flags types.QueueScopeFlags) (types.TaskScopeSelection, error) {
	chosen := 0
	for _, value := range []orchd.Optional[string]{flags.Agent, flags.Pack, flags.Space} {
		if value.Set {
			chosen++
		}
	}
	if chosen > 1 {
		return types.TaskScopeSelection{}, refusal.Die("Choose exactly one of --agent, --pack or --space")
	}
	if flags.Agent.Set {
		agent, err := orchAgent(ctx, out, services, flags.Agent.Value)
		if err != nil {
			return types.TaskScopeSelection{}, err
		}
		return types.TaskScopeSelection{AgentId: types.AgentId(agent.Id)}, nil
	}
	if flags.Pack.Set {
		agent, err := orchAgent(ctx, out, services, flags.Pack.Value)
		if err != nil {
			return types.TaskScopeSelection{}, err
		}
		return types.TaskScopeSelection{PackId: types.PackId(agent.RootAgentId)}, nil
	}
	if flags.Space.Set {
		return types.TaskScopeSelection{SpaceId: types.SpaceId(flags.Space.Value)}, nil
	}
	return types.TaskScopeSelection{}, nil
}

// scopeFlags are the scope flags orch queue add was given, present ones only.
func scopeFlags(flags cli.ParsedFlags) types.QueueScopeFlags {
	return types.QueueScopeFlags{Agent: orchd.Maybe(flags.Value("--agent")), Pack: orchd.Maybe(flags.Value("--pack")), Space: orchd.Maybe(flags.Value("--space"))}
}

// takerOptions are the lane, harness and model an agent must have to take the task, present ones only.
func takerOptions(flags cli.ParsedFlags) (types.TaskOptions, error) {
	lane, laneGiven := flags.Value("--lane")
	harness, harnessGiven := flags.Value("--harness")
	model, _ := flags.Value("--model")
	options := types.TaskOptions{}
	if laneGiven {
		parsed, ok := protocol.ParseLane(lane)
		if !ok {
			return options, refusal.Die(fmt.Sprintf("--lane %s is not a lane name; give non-blank text with no space at either end", orchjson.Text(lane, false)))
		}
		options.Lane = string(parsed)
	}
	if harnessGiven {
		if !shared.IsAdapterId(harness) {
			ids := make([]string, len(orchd.AdapterIdValues))
			for i, id := range orchd.AdapterIdValues {
				ids[i] = string(id)
			}
			return options, refusal.Die(fmt.Sprintf("--harness %s is not a harness; use one of %s", harness, strings.Join(ids, ", ")))
		}
		options.Harness = harness
	}
	options.Model = model
	return options, nil
}

// enqueueTexts adds the texts as tasks, in order, under the scope and taker the flags name.
func enqueueTexts(ctx context.Context, out *output.Output, services types.DaemonClient, flags cli.ParsedFlags, texts []string) ([]types.TaskRec, error) {
	enqueuedBy, err := callerId(ctx, out, services)
	if err != nil {
		return nil, err
	}
	scope, err := scopeFromFlags(ctx, out, services, scopeFlags(flags))
	if err != nil {
		return nil, err
	}
	options, err := takerOptions(flags)
	if err != nil {
		return nil, err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	params := wire.EnqueueParams{EnqueuedBy: enqueuedBy, Texts: texts, Opts: options}
	params.Scope.AgentId, params.Scope.PackId, params.Scope.SpaceId = string(scope.AgentId), string(scope.PackId), string(scope.SpaceId)
	call := wire.EnqueueCall(params)
	enqueued, err := client.RpcCall(ctx, string(services.OrchDir), call, settings.Daemon.RequestTimeoutMS)
	if err != nil {
		return nil, err
	}
	return enqueued.Tasks, nil
}

func queueAdd(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	text := strings.Join(invocation.Positional, " ")
	if text == "" {
		return usageError(invocation)
	}
	tasks, err := enqueueTexts(ctx, out, services, invocation.Flags, []string{text})
	if err != nil {
		return err
	}
	writeQueueTask(out, tasks[0], invocation.Flags.Has("--json"), "Added task "+tasks[0].Id+".")
	return nil
}

// queueLoad is orch queue load <file>: every "## " section of a plan file, as one task each, in one call.
func queueLoad(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	file, err := onePositional(invocation)
	if err != nil {
		return err
	}
	body, err := ReadPromptFile(file)
	if err != nil {
		return err
	}
	sections := planSections(body)
	if len(sections) == 0 {
		return refusal.Die(file + " has no '## ' section; each task starts at a '## ' heading.")
	}
	tasks, err := enqueueTexts(ctx, out, services, invocation.Flags, sections)
	if err != nil {
		return err
	}
	writeQueueTasks(out, tasks, invocation.Flags.Has("--json"), services.Now())
	return nil
}

func queueCollection(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	if len(invocation.Positional) > 0 {
		return usageError(invocation)
	}
	listed, err := AskDaemon(ctx, out, services, wire.QueueListCall(wire.QueueListParams{History: invocation.Command.Name == "history"}), nil)
	if err != nil {
		return err
	}
	writeQueueTasks(out, listed.Tasks, invocation.Flags.Has("--json"), services.Now())
	return nil
}

func queueEdit(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	positional := invocation.Positional
	if len(positional) == 0 || positional[0] == "" {
		return usageError(invocation)
	}
	id := positional[0]
	text := strings.Join(positional[1:], " ")
	if text == "" {
		return usageError(invocation)
	}
	return withQueueCaller(ctx, out, services, func(callerID types.AgentId) error {
		edited, err := CallDaemon(ctx, out, services, wire.QueueEditCall(wire.QueueEditParams{Target: id, By: string(callerID), Text: text}), types.WriteGovernance{}, nil)
		if err != nil {
			return err
		}
		writeQueueTask(out, edited.Task, invocation.Flags.Has("--json"), "Edited task "+edited.Task.Id+".")
		return nil
	})
}

// onePositional is the one argument a subcommand names, a task id or a file, or the usage line.
func onePositional(invocation cli.Invocation) (string, error) {
	if len(invocation.Positional) != 1 || invocation.Positional[0] == "" {
		return "", usageError(invocation)
	}
	return invocation.Positional[0], nil
}

// actOnTask runs one verb on the one task the invocation names, as the caller, and prints the task it leaves.
func actOnTask(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation, done string, act func(id string, callerID types.AgentId) (types.TaskRec, error)) error {
	id, err := onePositional(invocation)
	if err != nil {
		return err
	}
	return withQueueCaller(ctx, out, services, func(callerID types.AgentId) error {
		task, err := act(id, callerID)
		if err != nil {
			return err
		}
		writeQueueTask(out, task, invocation.Flags.Has("--json"), done+" task "+task.Id+".")
		return nil
	})
}

func queueTakeOn(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	agent, _ := invocation.Flags.Value("--agent")
	return actOnTask(ctx, out, services, invocation, "Took on", func(id string, callerID types.AgentId) (types.TaskRec, error) {
		taker := callerID
		if agent != "" {
			view, err := orchAgent(ctx, out, services, agent)
			if err != nil {
				return types.TaskRec{}, err
			}
			taker = types.AgentId(view.Id)
		}
		taken, err := CallDaemon(ctx, out, services, wire.QueueTakeOnCall(wire.QueueTakeOnParams{Target: id, Taker: string(taker)}), types.WriteGovernance{}, nil)
		return taken.Task, err
	})
}

func queueReap(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	id, err := onePositional(invocation)
	if err != nil {
		return err
	}
	return withQueueCaller(ctx, out, services, func(callerID types.AgentId) error {
		if _, err := CallDaemon(ctx, out, services, wire.QueueReapCall(wire.QueueReapParams{Target: id, By: string(callerID)}), types.WriteGovernance{}, nil); err != nil {
			return err
		}
		if invocation.Flags.Has("--json") {
			output := orchd.QueueReapOutput{Id: id, State: orchd.Reaped}
			out.Print(orchjson.Text(output, false) + "\n")
		} else {
			out.Print("Reaped task " + id + ".\n")
		}
		return nil
	})
}

// queueIntake is orch queue intake: the consuming half of space scope (Cq3). Publishing a task into a space is an offer; this is the pack saying it will take them.
func queueIntake(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	flags, positional := invocation.Flags, invocation.Positional
	closing := flags.Has("--close")
	if len(positional) > 1 {
		return usageError(invocation)
	}
	space := ""
	if len(positional) == 1 {
		space = positional[0]
	}
	if space == "" && closing {
		return usageError(invocation, "--close needs the <space> it closes")
	}
	agent, _ := flags.Value("--agent")
	return withQueueCaller(ctx, out, services, func(callerID types.AgentId) error {
		params, err := buildIntakeParams(ctx, out, services, callerID, closing, agent, positional)
		if err != nil {
			return err
		}
		answer, err := CallDaemon(ctx, out, services, wire.QueueIntakeCall(params), types.WriteGovernance{}, nil)
		if err != nil {
			return err
		}
		printIntakeList(out, flags.Has("--json"), answer.Intakes)
		return nil
	})
}

// buildIntakeParams fills the queue intake request: the caller, whether it closes, the agent resolved to its id, and the space when one is named.
func buildIntakeParams(ctx context.Context, out *output.Output, services types.DaemonClient, caller types.AgentId, closing bool, agent string, positional []string) (wire.QueueIntakeParams, error) {
	params := wire.QueueIntakeParams{By: string(caller), Close: closing}
	if agent != "" {
		view, err := orchAgent(ctx, out, services, agent)
		if err != nil {
			return params, err
		}
		params.Agent = view.Id
	}
	if len(positional) == 1 {
		params.Space = positional[0]
	}
	return params, nil
}

// printIntakeList prints the queue intakes as JSON or as one "space state" line each.
func printIntakeList(out *output.Output, asJSON bool, intakes []orchd.PackIntake) {
	if asJSON {
		if intakes == nil {
			intakes = []orchd.PackIntake{}
		}
		out.Print(orchjson.Text(intakes, true) + "\n")
		return
	}
	if len(intakes) == 0 {
		out.Print("No space intakes.\n")
		return
	}
	for _, intake := range intakes {
		state := "open"
		if intake.Until.Set {
			state = "closed"
		}
		out.Print(intake.SpaceId + " " + state + "\n")
	}
}

func queueCancel(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	return actOnTask(ctx, out, services, invocation, "Cancelled", func(id string, callerID types.AgentId) (types.TaskRec, error) {
		cancelled, err := CallDaemon(ctx, out, services, wire.QueueCancelCall(wire.QueueCancelParams{Target: id, By: string(callerID)}), types.WriteGovernance{}, nil)
		return cancelled.Task, err
	})
}

// queueVerb runs one orch queue subcommand.
type queueVerb func(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error

// queueVerbOf is the function that runs an orch queue subcommand, and whether the name is one.
func queueVerbOf(name string) (queueVerb, bool) {
	switch name {
	case "add":
		return queueAdd, true
	case "load":
		return queueLoad, true
	case "list", "history":
		return queueCollection, true
	case "cancel":
		return queueCancel, true
	case "edit":
		return queueEdit, true
	case "take-on":
		return queueTakeOn, true
	case "reap":
		return queueReap, true
	case "intake":
		return queueIntake, true
	}
	return nil, false
}

// CmdQueue runs one orch queue subcommand.
func CmdQueue(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := ParseCommand("queue", args)
	if err != nil {
		return err
	}
	verb, ok := queueVerbOf(invocation.Command.Name)
	if !ok {
		return usageError(invocation)
	}
	return verb(ctx, out, DaemonClientOf(services), invocation)
}
