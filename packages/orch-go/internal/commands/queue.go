package commands

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/queue"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// RenderQueueTasks prints the queue as a table, or says it is empty.
func RenderQueueTasks(tasks []queue.TaskRec) {
	if len(tasks) == 0 {
		writeText("No queue tasks.\n")
		return
	}
	headers := []string{"ID", "STATE", "LANE", "ATTEMPTS", "AGENT", "TASK", "ERROR"}
	caps := []int{36, 10, 16, 8, 16, 60, 40}
	rows := make([][]string, len(tasks))
	for i, task := range tasks {
		state := string(task.State)
		if task.Stale {
			state += " (stale)"
		}
		lane := "-"
		if task.Opts.Lane != nil {
			lane = string(*task.Opts.Lane)
		}
		agent, failure := "-", ""
		if len(task.Attempts) > 0 {
			attempt := task.Attempts[len(task.Attempts)-1]
			if attempt.AgentId != "" {
				agent = attempt.AgentId
			}
			if attempt.Error != nil {
				failure = *attempt.Error
			}
		}
		rows[i] = []string{task.Id, state, lane, strconv.Itoa(len(task.Attempts)), agent, task.Text, failure}
	}
	writeText(table.RenderTable(headers, rows, caps) + "\n")
}

func writeQueueTasks(tasks []queue.TaskRec, jsonOut bool) {
	if jsonOut {
		if tasks == nil {
			tasks = []queue.TaskRec{}
		}
		writeText(orchjson.Text(tasks, true) + "\n")
	} else {
		RenderQueueTasks(tasks)
	}
}

func writeQueueTask(task queue.TaskRec, jsonOut bool, plainText string) {
	if jsonOut {
		writeText(orchjson.Text(task, true) + "\n")
	} else {
		writeText(plainText + "\n")
	}
}

// withQueueCaller runs a queue verb against the daemon as the registered caller; any failure is a refusal.
func withQueueCaller(ctx context.Context, services types.DaemonClient, run func(callerID string) error) error {
	callerID, err := CallerId(ctx, services)
	if err == nil {
		err = run(callerID)
	}
	if err != nil {
		return Die(util.ErrorMessage(err))
	}
	return nil
}

// orchAgent is the orch agent a target names, through the one resolver. A pane orch did not spawn has no queue.
func orchAgent(ctx context.Context, services types.DaemonClient, target string) (orchd.AgentView, error) {
	resolved, err := ResolveEntity(ctx, services, target, ResolveOptions{})
	if err != nil {
		return orchd.AgentView{}, err
	}
	if resolved.View == nil {
		return orchd.AgentView{}, Die(fmt.Sprintf("Target %q is not an agent orch spawned.", target))
	}
	return *resolved.View, nil
}

// ScopeFromFlags is one of the three scopes, chosen at enqueue. A pack is named by its root agent, so --pack accepts any member and resolves to the root: the scope is the pack, never the member that named it.
//
// No flag returns no selection: the facade fills in the enqueuer's own pack, and saying so here would be a second place that decides the default.
func ScopeFromFlags(ctx context.Context, services types.DaemonClient, flags types.QueueScopeFlags) (types.TaskScopeSelection, error) {
	chosen := 0
	for _, value := range []*string{flags.Agent, flags.Pack, flags.Space} {
		if value != nil {
			chosen++
		}
	}
	if chosen > 1 {
		return types.TaskScopeSelection{}, Die("Choose exactly one of --agent, --pack or --space")
	}
	if flags.Agent != nil {
		agent, err := orchAgent(ctx, services, *flags.Agent)
		if err != nil {
			return types.TaskScopeSelection{}, err
		}
		return types.TaskScopeSelection{AgentId: &agent.Id}, nil
	}
	if flags.Pack != nil {
		agent, err := orchAgent(ctx, services, *flags.Pack)
		if err != nil {
			return types.TaskScopeSelection{}, err
		}
		return types.TaskScopeSelection{PackId: &agent.RootAgentId}, nil
	}
	if flags.Space != nil {
		return types.TaskScopeSelection{SpaceId: flags.Space}, nil
	}
	return types.TaskScopeSelection{}, nil
}

// scopeFlags are the scope flags orch queue add was given, present ones only.
func scopeFlags(flags cli.ParsedFlags) types.QueueScopeFlags {
	return types.QueueScopeFlags{Agent: flags.Value("--agent"), Pack: flags.Value("--pack"), Space: flags.Value("--space")}
}

// takerOptions are the lane, harness and model an agent must have to take the task, present ones only.
func takerOptions(flags cli.ParsedFlags) (queue.TaskOptions, error) {
	lane := flags.Value("--lane")
	harness := flags.Value("--harness")
	model := flags.Value("--model")
	options := queue.TaskOptions{}
	if lane != nil {
		parsed, ok := protocol.ParseLane(*lane)
		if !ok {
			return options, Die(fmt.Sprintf("--lane %s is not a lane name; give non-blank text with no space at either end", orchjson.Text(*lane, false)))
		}
		value := string(parsed)
		options.Lane = &value
	}
	if harness != nil {
		if !shared.IsAdapterId(*harness) {
			ids := make([]string, len(types.ADAPTER_IDS))
			for i, id := range types.ADAPTER_IDS {
				ids[i] = string(id)
			}
			return options, Die(fmt.Sprintf("--harness %s is not a harness; use one of %s", *harness, strings.Join(ids, ", ")))
		}
		options.Harness = harness
	}
	if model != nil {
		options.Model = model
	}
	return options, nil
}

// enqueueTexts adds the texts as tasks, in order, under the scope and taker the flags name.
func enqueueTexts(ctx context.Context, services types.DaemonClient, flags cli.ParsedFlags, texts []string) ([]queue.TaskRec, error) {
	enqueuedBy, err := CallerId(ctx, services)
	if err != nil {
		return nil, err
	}
	scope, err := ScopeFromFlags(ctx, services, scopeFlags(flags))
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
	enqueued, err := client.RpcCall[wire.EnqueueResult](ctx, string(services.OrchDir), "enqueue", map[string]any{"enqueuedBy": enqueuedBy, "texts": texts, "opts": options, "scope": scope}, settings.Daemon.RequestTimeoutMS)
	if err != nil {
		return nil, err
	}
	return enqueued.Tasks, nil
}

func queueAdd(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	text := strings.Join(invocation.Positional, " ")
	if text == "" {
		return usageError(invocation)
	}
	tasks, err := enqueueTexts(ctx, services, invocation.Flags, []string{text})
	if err != nil {
		return err
	}
	writeQueueTask(tasks[0], invocation.Flags.Has("--json"), "Added task "+tasks[0].Id+".")
	return nil
}

// queueLoad is orch queue load <file>: every "## " section of a plan file, as one task each, in one call.
func queueLoad(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	file, err := onePositional(invocation)
	if err != nil {
		return err
	}
	body, err := ReadPromptFile(file)
	if err != nil {
		return err
	}
	sections := PlanSections(body)
	if len(sections) == 0 {
		return Die(file + " has no '## ' section; each task starts at a '## ' heading.")
	}
	tasks, err := enqueueTexts(ctx, services, invocation.Flags, sections)
	if err != nil {
		return err
	}
	writeQueueTasks(tasks, invocation.Flags.Has("--json"))
	return nil
}

func queueCollection(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	if len(invocation.Positional) > 0 {
		return usageError(invocation)
	}
	listed, err := AskDaemon[wire.QueueListResult](ctx, services, "queue-list", map[string]any{"history": invocation.Command.Name == "history"}, nil)
	if err != nil {
		return err
	}
	writeQueueTasks(listed.Tasks, invocation.Flags.Has("--json"))
	return nil
}

func queueEdit(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	positional := invocation.Positional
	if len(positional) == 0 || positional[0] == "" {
		return usageError(invocation)
	}
	id := positional[0]
	text := strings.Join(positional[1:], " ")
	if text == "" {
		return usageError(invocation)
	}
	return withQueueCaller(ctx, services, func(callerID string) error {
		edited, err := CallDaemon[wire.QueueEditResult](ctx, services, "queue-edit", map[string]any{"target": id, "by": callerID, "text": text}, types.WriteGovernance{}, nil)
		if err != nil {
			return err
		}
		writeQueueTask(edited.Task, invocation.Flags.Has("--json"), "Edited task "+edited.Task.Id+".")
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
func actOnTask(ctx context.Context, services types.DaemonClient, invocation cli.Invocation, done string, act func(id, callerID string) (queue.TaskRec, error)) error {
	id, err := onePositional(invocation)
	if err != nil {
		return err
	}
	return withQueueCaller(ctx, services, func(callerID string) error {
		task, err := act(id, callerID)
		if err != nil {
			return err
		}
		writeQueueTask(task, invocation.Flags.Has("--json"), done+" task "+task.Id+".")
		return nil
	})
}

func queueTakeOn(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	agent := invocation.Flags.Value("--agent")
	return actOnTask(ctx, services, invocation, "Took on", func(id, callerID string) (queue.TaskRec, error) {
		taker := callerID
		if agent != nil {
			view, err := orchAgent(ctx, services, *agent)
			if err != nil {
				return queue.TaskRec{}, err
			}
			taker = view.Id
		}
		taken, err := CallDaemon[wire.QueueTakeOnResult](ctx, services, "queue-take-on", map[string]any{"target": id, "taker": taker}, types.WriteGovernance{}, nil)
		return taken.Task, err
	})
}

func queueReap(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	id, err := onePositional(invocation)
	if err != nil {
		return err
	}
	return withQueueCaller(ctx, services, func(callerID string) error {
		if _, err := CallDaemon[wire.QueueReapResult](ctx, services, "queue-reap", map[string]any{"target": id, "by": callerID}, types.WriteGovernance{}, nil); err != nil {
			return err
		}
		if invocation.Flags.Has("--json") {
			writeText(orchjson.Text(struct {
				Id    string `json:"id"`
				State string `json:"state"`
			}{id, "reaped"}, false) + "\n")
		} else {
			writeText("Reaped task " + id + ".\n")
		}
		return nil
	})
}

// queueIntake is orch queue intake: the consuming half of space scope (Cq3). Publishing a task into a space is an offer; this is the pack saying it will take them.
func queueIntake(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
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
	agent := flags.Value("--agent")
	return withQueueCaller(ctx, services, func(callerID string) error {
		params := map[string]any{"by": callerID, "close": closing}
		if agent != nil {
			view, err := orchAgent(ctx, services, *agent)
			if err != nil {
				return err
			}
			params["agent"] = view.Id
		}
		if len(positional) == 1 {
			params["space"] = space
		}
		answer, err := CallDaemon[wire.QueueIntakeResult](ctx, services, "queue-intake", params, types.WriteGovernance{}, nil)
		if err != nil {
			return err
		}
		if flags.Has("--json") {
			intakes := answer.Intakes
			if intakes == nil {
				intakes = []orchd.PackIntake{}
			}
			writeText(orchjson.Text(intakes, true) + "\n")
		} else if len(answer.Intakes) == 0 {
			writeText("No space intakes.\n")
		} else {
			for _, intake := range answer.Intakes {
				state := "open"
				if intake.Until != nil {
					state = "closed"
				}
				writeText(intake.SpaceId + " " + state + "\n")
			}
		}
		return nil
	})
}

func queueCancel(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error {
	return actOnTask(ctx, services, invocation, "Cancelled", func(id, callerID string) (queue.TaskRec, error) {
		cancelled, err := CallDaemon[wire.QueueCancelResult](ctx, services, "queue-cancel", map[string]any{"target": id, "by": callerID}, types.WriteGovernance{}, nil)
		return cancelled.Task, err
	})
}

// queueVerbs is each orch queue subcommand and the function that runs it.
var queueVerbs = map[string]func(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) error{
	"add":     queueAdd,
	"load":    queueLoad,
	"list":    queueCollection,
	"history": queueCollection,
	"cancel":  queueCancel,
	"edit":    queueEdit,
	"take-on": queueTakeOn,
	"reap":    queueReap,
	"intake":  queueIntake,
}

// CmdQueue runs one orch queue subcommand.
func CmdQueue(ctx context.Context, services types.Services, args []string) error {
	invocation, err := ParseCommand("queue", args)
	if err != nil {
		return err
	}
	verb, ok := queueVerbs[invocation.Command.Name]
	if !ok {
		return usageError(invocation)
	}
	return verb(ctx, DaemonClientOf(services), invocation)
}
