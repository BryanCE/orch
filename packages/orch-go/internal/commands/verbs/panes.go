package verbs

import (
	"context"
	"encoding/json"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"os"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// usageError is the usage line of the invocation's command, with the reason it was refused when there is one.
func usageError(invocation cli.Invocation, reason ...string) error {
	var text string
	if len(reason) > 0 {
		text = reason[0]
	}
	return cli.UsageErrorFor(invocation.Command, invocation.Path, text)
}

// tabView is a tab verb's result: an answer, the tabs listed, the tab created, or the tab acted on.
type tabView struct {
	Kind       string               `json:"kind"`
	Reason     string               `json:"reason"`
	Text       string               `json:"text"`
	Tabs       []orchd.BackendGroup `json:"tabs"`
	Group      orchd.BackendGroup   `json:"group"`
	RootHandle string               `json:"rootHandle"`
	Tab        struct {
		Id    types.GroupId          `json:"id"`
		Label orchd.Optional[string] `json:"label"`
	} `json:"tab"`
}

// paneAnswer is why a pane verb does not apply, as the verb prints it.
type paneAnswer struct {
	Reason string `json:"reason"`
	Text   string `json:"text"`
}

func renderPaneAnswer(answer paneAnswer, jsonOut bool) {
	if jsonOut {
		commands.Stdout.Print(orchjson.Text(orchd.PaneAnswerOutput{Outcome: orchd.PaneAnswerOutputOutcomeAnswer, Reason: orchd.PaneAnswerReason(answer.Reason), Text: answer.Text}, false) + "\n")
	} else {
		commands.Stdout.Print(answer.Text + "\n")
	}
}

// writeEmptyOrJson prints the empty text, or the JSON of jsonValue (the items when none is given), and reports whether it wrote anything.
func writeEmptyOrJson[T any](items []T, jsonOut bool, emptyText string, jsonValue ...json.RawMessage) bool {
	if len(items) == 0 {
		if jsonOut {
			commands.Stdout.Print("[]\n")
		} else {
			commands.Stdout.Print(emptyText + "\n")
		}
		return true
	}
	if !jsonOut {
		return false
	}
	if len(jsonValue) > 0 {
		commands.Stdout.Print(orchjson.Text(jsonValue[0], true) + "\n")
	} else {
		commands.Stdout.Print(orchjson.Text(items, true) + "\n")
	}
	return true
}

// paneOptions are the flags every single-pane verb reads, and its one required target.
type paneOptions struct {
	json   bool
	steal  bool
	target string
}

func readPaneOptions(invocation cli.Invocation) (paneOptions, error) {
	target, err := requiredWord(invocation, 0)
	if err != nil {
		return paneOptions{}, err
	}
	return paneOptions{json: invocation.Flags.Has("--json"), steal: invocation.Flags.Has("--steal"), target: target}, nil
}

func paneInvocation(verb string, args []string) (cli.Invocation, paneOptions, error) {
	invocation, err := commands.ParseCommand(verb, args)
	if err != nil {
		return cli.Invocation{}, paneOptions{}, err
	}
	options, err := readPaneOptions(invocation)
	if err != nil {
		return cli.Invocation{}, paneOptions{}, err
	}
	return invocation, options, nil
}

// CmdPane is orch pane list: the raw panes, for scripts.
func CmdPane(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("pane", args)
	if err != nil {
		return err
	}
	if invocation.Command.Name != "list" || len(invocation.Positional) > 0 {
		return usageError(invocation)
	}
	return listPanes(ctx, services, invocation.Flags)
}

func paneText(value orchd.Optional[string], fallback string) string {
	if !value.Set {
		return fallback
	}
	return value.Value
}

// inSpace are the entities in space.
func inSpace(entities []orchd.Entity, space orchd.Optional[string]) []orchd.Entity {
	kept := entities[:0:0]
	for _, entity := range entities {
		if shared.SameSpace(entity.Space, space) {
			kept = append(kept, entity)
		}
	}
	return kept
}

// paneListRows are the `--json` rows of the panes, each state its backend's, else its presence's.
func paneListRows(entities []orchd.Entity, spaces map[string]string) orchd.PaneListOutput {
	rows := make(orchd.PaneListOutput, len(entities))
	for i, e := range entities {
		state := e.BackendStatus
		if !state.Set {
			state = presenceState(e)
		}
		rows[i] = orchd.PaneListRow{Key: e.Key, PaneId: e.PaneId, Name: e.Name, Tab: e.TabLabel, Agent: e.Agent, Focused: e.Focused, State: state, BackendStatus: e.BackendStatus, SessionPath: e.SessionPath, PresenceOnly: e.PresenceOnly, Space: e.Space, SpaceName: shared.SpaceName(e.Space, spaces)}
	}
	return rows
}

func listPanes(ctx context.Context, services types.Services, flags cli.ParsedFlags) error {
	all := flags.Has("--all")
	jsonOut := flags.Has("--json")
	client := commands.DaemonClientOf(services)
	self, fleet, err := commands.ReadCallerFleet(ctx, client, all)
	if err != nil {
		return err
	}
	entities := fleet.Entities
	if !all && self.Space.Set {
		entities = inSpace(entities, self.Space)
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	spaces := current.Spaces
	if jsonOut {
		commands.Stdout.Print(orchjson.Text(paneListRows(entities, spaces), true) + "\n")
		return nil
	}
	homes := map[string]bool{}
	for _, e := range entities {
		homes[paneText(e.Space, "-")] = true
	}
	showSpace := all && len(homes) > 1
	for _, e := range entities {
		name := paneText(e.Name, "-")
		if showSpace {
			name = status.DisplaySpace(e.Space, spaces) + " / " + name
		}
		parts := []string{
			paneText(e.PaneId, e.Key),
			name,
			paneText(e.TabLabel, "-"),
			paneText(e.Agent, "-"),
			paneText(e.BackendStatus, paneText(presenceState(e), "-")),
			paneText(e.SessionPath, "-"),
		}
		commands.Stdout.Print(strings.Join(parts, "\t") + "\n")
	}
	return nil
}

// presenceState is the state in an entity's presence record, or nil when it has none.
func presenceState(entity orchd.Entity) orchd.Optional[string] {
	if entity.Presence == nil || entity.Presence.Status == nil {
		return orchd.Optional[string]{}
	}
	state := string(entity.Presence.Status.State)
	return orchd.Some(state)
}

// actedPane is a pane verb done: the agent's name and orchd's outcome.
type actedPane struct {
	name string
	done orchd.PaneOutcomeDone
}

// actOnPane does a pane verb to an agent's pane where it runs, after the lease gate. An answer is printed here and comes back nil.
func actOnPane(ctx context.Context, services types.Services, self commands.CallerSelf, options paneOptions, action orchd.PaneAction) (*actedPane, error) {
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveLifecycle(ctx, client, options.target)
	if err != nil {
		return nil, err
	}
	if err := commands.RefuseForeignHolder(self, options.target, resolved.Holder, resolved.CallerOwns, options.steal); err != nil {
		return nil, err
	}
	reply, err := commands.WriteRpc(ctx, client, wire.AgentPaneCall(wire.AgentPaneParams{Target: resolved.Key, Action: action}), types.WriteGovernance{Steal: options.steal}, nil)
	if err != nil {
		return nil, err
	}
	kind, err := reply.Kind()
	if err != nil {
		return nil, err
	}
	switch kind {
	case orchd.PaneOutcomeKindAnswer:
		answer, err := reply.AsAnswer()
		if err != nil {
			return nil, err
		}
		renderPaneAnswer(paneAnswer{Reason: string(answer.Reason), Text: answer.Text}, options.json)
		return nil, nil
	case orchd.PaneOutcomeKindDone:
		done, err := reply.AsDone()
		if err != nil {
			return nil, err
		}
		return &actedPane{name: commands.LifecycleTargetName(resolved), done: done}, nil
	default:
		return nil, fmt.Errorf("agent-pane: unknown outcome kind %q", kind)
	}
}

// CmdKeys sends keys to an agent's pane.
// runPaneAction acts on the pane and writes what report gives for it: the JSON value under --json,
// else the line.
// countOr is the count --count asks for, else the one the verb's setting gives.
func countOr(services types.Services, invocation cli.Invocation, setting func(types.OrchSettingsCounts) int64) (float64, error) {
	given, err := cli.ReadCount(invocation)
	if err != nil {
		return 0, err
	}
	if given != nil {
		return *given, nil
	}
	current, err := services.Settings.Current()
	if err != nil {
		return 0, err
	}
	return float64(setting(current.Counts)), nil
}

func runPaneAction[T any](ctx context.Context, services types.Services, options paneOptions, action orchd.PaneAction, report func(*actedPane) (T, string)) error {
	self, err := commands.WhoAmI(ctx, commands.DaemonClientOf(services))
	if err != nil {
		return err
	}
	acted, err := actOnPane(ctx, services, self, options, action)
	if err != nil || acted == nil {
		return err
	}
	value, line := report(acted)
	if options.json {
		commands.Stdout.Print(orchjson.Text(value, false) + "\n")
	} else {
		commands.Stdout.Print(line)
	}
	return nil
}

func CmdKeys(ctx context.Context, services types.Services, args []string) error {
	invocation, options, err := paneInvocation("keys", args)
	if err != nil {
		return err
	}
	keys := invocation.Positional[1:]
	if len(keys) == 0 {
		return usageError(invocation)
	}
	action, err := orchd.NewPaneActionKeys(orchd.PaneActionKeys{Kind: orchd.Keys, Keys: keys})
	if err != nil {
		return err
	}
	return runPaneAction(ctx, services, options, action, func(acted *actedPane) (orchd.KeysOutput, string) {
		return orchd.KeysOutput{Target: acted.done.Handle, Keys: keys, Sent: orchd.KeysOutputSentTrue}, "Sent keys to " + acted.name + ": " + strings.Join(keys, " ") + "\n"
	})
}

// CmdPeek prints what an agent's screen shows.
func CmdPeek(ctx context.Context, services types.Services, args []string) error {
	invocation, options, err := paneInvocation("peek", args)
	if err != nil {
		return err
	}
	n, err := countOr(services, invocation, func(counts types.OrchSettingsCounts) int64 { return counts.Peek })
	if err != nil {
		return err
	}
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveLifecycle(ctx, client, options.target)
	if err != nil {
		return err
	}
	request, err := orchd.NewAgentReadScreen(orchd.AgentReadScreen{Kind: orchd.AgentReadScreenKindScreen, Lines: int64(n)})
	if err != nil {
		return err
	}
	read, err := commands.ReadAgentThroughOrchd(ctx, client, resolved.Key, request)
	if err != nil {
		return err
	}
	var lookup struct {
		Kind   string `json:"kind"`
		Reason string `json:"reason"`
		Text   string `json:"text"`
		Handle string `json:"handle"`
	}
	if err := json.Unmarshal(read.Lookup, &lookup); err != nil {
		return err
	}
	if lookup.Kind == "answer" {
		renderPaneAnswer(paneAnswer{Reason: lookup.Reason, Text: lookup.Text}, options.json)
		return nil
	}
	screen := lookup.Text
	if options.json {
		commands.Stdout.Print(orchjson.Text(orchd.PeekOutput{Target: options.target, Host: read.Host, Pane: lookup.Handle, Screen: screen, Lines: n}, false) + "\n")
		return nil
	}
	commands.Stdout.Print(commands.HostLine(read.Host))
	commands.Stdout.Print("screen (eyeball only - status/result/tail are the truth channel)\n")
	if strings.HasSuffix(screen, "\n") {
		commands.Stdout.Print(screen)
	} else {
		commands.Stdout.Print(screen + "\n")
	}
	return nil
}

// tabViewOf reads orchd's answer to a tab verb as the tab view the verbs print, with the fields of its variant set.
func tabViewOf(result wire.TabResult) (tabView, error) {
	kind, err := result.Kind()
	if err != nil {
		return tabView{}, err
	}
	switch kind {
	case orchd.TabResultKindAnswer:
		answer, err := result.AsAnswer()
		if err != nil {
			return tabView{}, err
		}
		return tabView{Kind: string(kind), Reason: string(answer.Reason), Text: answer.Text}, nil
	case orchd.TabResultKindList:
		listed, err := result.AsList()
		if err != nil {
			return tabView{}, err
		}
		return tabView{Kind: string(kind), Tabs: listed.Tabs}, nil
	case orchd.TabResultKindCreated:
		created, err := result.AsCreated()
		if err != nil {
			return tabView{}, err
		}
		return tabView{Kind: string(kind), Group: created.Group, RootHandle: created.RootHandle}, nil
	case orchd.TabResultKindDone:
		done, err := result.AsDone()
		if err != nil {
			return tabView{}, err
		}
		view := tabView{Kind: string(kind)}
		view.Tab.Id = types.GroupId(done.Tab.Id)
		view.Tab.Label = done.Tab.Label
		return view, nil
	default:
		return tabView{}, fmt.Errorf("tab result kind %q is not answer, list, created or done", kind)
	}
}

// tabVerb is one tab verb, done by orchd on the caller's plexer. An answer is printed here. An outcome
// of the kind the verb expects goes to print, and any other outcome is dropped.
func tabVerb(ctx context.Context, services types.Services, action orchd.TabAction, steal bool, jsonOut bool, kind string, printKind func(tabView) error) error {
	gov := types.WriteGovernance{}
	if steal {
		gov.Steal = true
	}
	result, err := commands.WriteRpc(ctx, commands.DaemonClientOf(services), wire.TabCall(wire.TabParams{Action: action}), gov, nil)
	if err != nil {
		return err
	}
	outcome, err := tabViewOf(result)
	if err != nil {
		return err
	}
	if outcome.Kind == "answer" {
		renderPaneAnswer(paneAnswer{Reason: outcome.Reason, Text: outcome.Text}, jsonOut)
		return nil
	}
	if outcome.Kind != kind {
		return nil
	}
	return printKind(outcome)
}

// numberText is a count as the tab table prints it, or a dash when there is none.
func numberText(value orchd.Optional[float64]) string {
	if !value.Set {
		return "-"
	}
	return strconv.FormatFloat(value.Value, 'f', -1, 64)
}

// listTabs is orch tab list.
func listTabs(ctx context.Context, services types.Services, flags cli.ParsedFlags) error {
	all := flags.Has("--all")
	jsonOut := flags.Has("--json")
	request, err := orchd.NewTabActionList(orchd.TabActionList{Kind: orchd.TabActionListKindList, All: all})
	if err != nil {
		return err
	}
	return tabVerb(ctx, services, request, false, jsonOut, "list", func(listed tabView) error {
		tabs := listed.Tabs
		if writeEmptyOrJson(tabs, jsonOut, "No groups available.") {
			return nil
		}
		// The plexer coordinate each tab sits in: a space's home, in orch's words.
		homes := map[string]bool{}
		for _, t := range tabs {
			homes[paneText(t.Workspace, "-")] = true
		}
		showHome := all && len(homes) > 1
		headers := []string{"TAB", "LABEL", "NUM", "PANES", "STATUS"}
		caps := []int{12, 20, 4, 5, 10}
		if showHome {
			headers = append(headers, "HOME")
			caps = append(caps, 12)
		}
		rows := make([][]string, len(tabs))
		for i, t := range tabs {
			id := t.Id
			if t.Focused {
				id += "*"
			}
			row := []string{id, t.Label.Else("-").Value, numberText(t.Number), numberText(t.PlacementCount), paneText(t.Status, "-")}
			if showHome {
				row = append(row, paneText(t.Workspace, "-"))
			}
			rows[i] = row
		}
		commands.Stdout.Print(text.RenderTable(headers, rows, caps) + "\n")
		return nil
	})
}

func cmdTabNew(ctx context.Context, services types.Services, flags cli.ParsedFlags, jsonOut bool) error {
	label := orchd.Maybe(flags.Value("--label"))
	space := orchd.Maybe(flags.Value("--space"))
	cwd := ""
	if value, given := flags.Value("--dir"); given {
		cwd = value
	} else if directory, err := os.Getwd(); err == nil {
		cwd = directory
	}
	request, err := orchd.NewTabActionNew(orchd.TabActionNew{Kind: orchd.New, Label: label, Cwd: cwd, Space: space})
	if err != nil {
		return err
	}
	return tabVerb(ctx, services, request, false, jsonOut, "created", func(created tabView) error {
		if jsonOut {
			commands.Stdout.Print(orchjson.Text(orchd.TabNewOutput{Group: created.Group, RootHandle: created.RootHandle}, false) + "\n")
		} else {
			commands.Stdout.Print(fmt.Sprintf("Created group %q.\n", created.Group.Label.Value))
		}
		return nil
	})
}

// tabAction is a rename, close or focus of one tab.
type tabAction struct {
	kind   string
	target string
	label  string
}

// request is the tab action orchd is asked to do.
func (action tabAction) request() (orchd.TabAction, error) {
	switch action.kind {
	case "rename":
		return orchd.NewTabActionRename(orchd.TabActionRename{Kind: orchd.TabActionRenameKindRename, Target: action.target, Label: action.label})
	case "close":
		return orchd.NewTabActionClose(orchd.TabActionClose{Kind: orchd.TabActionCloseKindClose, Target: action.target})
	case "focus":
		return orchd.NewTabActionFocus(orchd.TabActionFocus{Kind: orchd.TabActionFocusKindFocus, Target: action.target})
	default:
		return orchd.TabAction{}, fmt.Errorf("unknown tab verb %s", action.kind)
	}
}

// cmdTabAct renames, closes or focuses a tab. A foreign-owned agent in it refuses without --steal.
func cmdTabAct(ctx context.Context, services types.Services, action tabAction, steal bool, jsonOut bool) error {
	request, err := action.request()
	if err != nil {
		return err
	}
	return tabVerb(ctx, services, request, steal, jsonOut, "done", func(done tabView) error {
		tab := done.Tab
		label := tab.Label.Value
		switch action.kind {
		case "rename":
			if jsonOut {
				commands.Stdout.Print(orchjson.Text(orchd.TabRenameOutput{Tab: string(tab.Id), Label: action.label, Renamed: orchd.TabRenameOutputRenamedTrue}, false) + "\n")
			} else {
				commands.Stdout.Print(fmt.Sprintf("Renamed group %q %s %q.\n", label, util.ARROW, action.label))
			}
		case "close":
			if jsonOut {
				commands.Stdout.Print(orchjson.Text(orchd.TabCloseOutput{Tab: string(tab.Id), Closed: orchd.TabCloseOutputClosedTrue}, false) + "\n")
			} else {
				commands.Stdout.Print(fmt.Sprintf("Closed group %q.\n", label))
			}
		case "focus":
			if jsonOut {
				commands.Stdout.Print(orchjson.Text(orchd.TabFocusOutput{Tab: string(tab.Id), Focused: orchd.TabFocusOutputFocusedTrue}, false) + "\n")
			} else {
				commands.Stdout.Print(fmt.Sprintf("Focused group %q.\n", label))
			}
		default:
			return fmt.Errorf("unknown tab verb %s", action.kind)
		}
		return nil
	})
}

// requiredWord is the positional word at index the command's grammar requires, or the usage line.
func requiredWord(invocation cli.Invocation, index int) (string, error) {
	if index >= len(invocation.Positional) || invocation.Positional[index] == "" {
		return "", usageError(invocation)
	}
	return invocation.Positional[index], nil
}

// CmdTab runs one orch tab subcommand.
func CmdTab(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("tab", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	jsonOut := flags.Has("--json")
	steal := flags.Has("--steal")
	switch invocation.Command.Name {
	case "list":
		return listTabs(ctx, services, flags)
	case "new":
		return cmdTabNew(ctx, services, flags, jsonOut)
	case "rename":
		target, err := requiredWord(invocation, 0)
		if err != nil {
			return err
		}
		label, err := requiredWord(invocation, 1)
		if err != nil {
			return err
		}
		return cmdTabAct(ctx, services, tabAction{kind: "rename", target: target, label: label}, steal, jsonOut)
	case "close", "focus":
		target, err := requiredWord(invocation, 0)
		if err != nil {
			return err
		}
		return cmdTabAct(ctx, services, tabAction{kind: invocation.Command.Name, target: target}, steal, jsonOut)
	default:
		return usageError(invocation)
	}
}

// CmdFocus focuses an agent's pane.
func CmdFocus(ctx context.Context, services types.Services, args []string) error {
	_, options, err := paneInvocation("focus", args)
	if err != nil {
		return err
	}
	action, err := orchd.NewPaneActionFocus(orchd.PaneActionFocus{Kind: orchd.PaneActionFocusKindFocus})
	if err != nil {
		return err
	}
	return runPaneAction(ctx, services, options, action, func(acted *actedPane) (orchd.FocusOutput, string) {
		return orchd.FocusOutput{Target: acted.done.Handle, Focused: orchd.FocusOutputFocusedTrue}, "Focused " + acted.name + ".\n"
	})
}

// readZoomMode reads --zoom as zoom in, --no-zoom as zoom out, neither as flip.
func readZoomMode(invocation cli.Invocation) (types.BackendZoomMode, error) {
	on := invocation.Flags.Has("--zoom")
	off := invocation.Flags.Has("--no-zoom")
	if on && off {
		return "", usageError(invocation, "--zoom and --no-zoom contradict each other")
	}
	if on {
		return orchd.ZoomModeOn, nil
	}
	if off {
		return orchd.ZoomModeOff, nil
	}
	return orchd.ZoomModeToggle, nil
}

// CmdZoom zooms an agent's pane.
func CmdZoom(ctx context.Context, services types.Services, args []string) error {
	invocation, options, err := paneInvocation("zoom", args)
	if err != nil {
		return err
	}
	zoomMode, err := readZoomMode(invocation)
	if err != nil {
		return err
	}
	action, err := orchd.NewPaneActionZoom(orchd.PaneActionZoom{Kind: orchd.Zoom, Mode: zoomMode})
	if err != nil {
		return err
	}
	return runPaneAction(ctx, services, options, action, func(acted *actedPane) (orchd.ZoomOutput, string) {
		return orchd.ZoomOutput{Target: acted.done.Handle, Mode: zoomMode, Zoomed: orchd.ZoomOutputZoomedTrue}, fmt.Sprintf("Set zoom %s on %s.\n", zoomMode, acted.name)
	})
}

func isBackendSplit(value string) bool {
	return value == "down" || value == "right"
}

// readSplit reads --split <right|down>, or "" when the planner picks.
func readSplit(invocation cli.Invocation) (string, error) {
	given, isGiven := invocation.Flags.Value("--split")
	if !isGiven || isBackendSplit(given) {
		return given, nil
	}
	return "", usageError(invocation, fmt.Sprintf("--split takes right or down, not %q", given))
}

// CmdMove moves an agent's pane to a group.
func CmdMove(ctx context.Context, services types.Services, args []string) error {
	invocation, options, err := paneInvocation("move", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	tab, _ := flags.Value("--tab")
	newTab := flags.Has("--new-tab")
	label := orchd.Maybe(flags.Value("--label"))
	splitValue, err := readSplit(invocation)
	if err != nil {
		return err
	}
	var split orchd.Optional[orchd.PaneActionMoveSplit]
	if splitValue != "" {
		value := orchd.PaneActionMoveSplit(splitValue)
		split = orchd.Some(value)
	}
	if tab == "" && !newTab {
		return usageError(invocation)
	}
	action, err := orchd.NewPaneActionMove(orchd.PaneActionMove{Kind: orchd.Move, Tab: orchd.Maybe(tab, !newTab), Split: split, Label: label})
	if err != nil {
		return err
	}
	// Who the caller is is asked first, and its refusal is reported as it is: only the move itself is a failed move.
	self, err := commands.WhoAmI(ctx, commands.DaemonClientOf(services))
	if err != nil {
		return err
	}
	acted, err := actOnPane(ctx, services, self, options, action)
	if err != nil {
		return refusal.Die("move failed: " + err.Error())
	}
	if acted == nil {
		return nil
	}
	printMoved(*acted, options.json, newTab)
	return nil
}

// printMoved reports a done move: as JSON, or as the group it went to.
func printMoved(acted actedPane, asJSON, newTab bool) {
	switch {
	case asJSON:
		commands.Stdout.Print(orchjson.Text(orchd.MoveOutput{Target: acted.done.Handle, Moved: orchd.MoveOutputMovedTrue, NewTab: newTab, Tab: acted.done.Group}, false) + "\n")
	case newTab:
		commands.Stdout.Print(fmt.Sprintf("Moved %sto a new group.\n", acted.name))
	default:
		groupID := "<nil>"
		if acted.done.Group.Set {
			groupID = acted.done.Group.Value
		}
		commands.Stdout.Print(fmt.Sprintf("Moved %sto group %s.\n", acted.name, groupID))
	}
}
