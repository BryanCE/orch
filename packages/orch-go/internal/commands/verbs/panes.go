package verbs

import (
	"context"
	"encoding/json"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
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

func write(text string) { _, _ = commands.Stdout.Write([]byte(text)) }

// usageError is the usage line of the invocation's command, with the reason it was refused when there is one.
func usageError(invocation cli.Invocation, reason ...string) error {
	var text *string
	if len(reason) > 0 {
		text = &reason[0]
	}
	return cli.UsageErrorFor(invocation.Command, invocation.Path, text)
}

// paneOutcomeView is a pane verb's outcome: done, with the pane's handle and group, or an answer.
type paneOutcomeView struct {
	Kind   string  `json:"kind"`
	Reason string  `json:"reason"`
	Text   string  `json:"text"`
	Handle string  `json:"handle"`
	Group  *string `json:"group"`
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
		Id    string  `json:"id"`
		Label *string `json:"label"`
	} `json:"tab"`
}

// PaneAnswer is why a pane verb does not apply, as the verb prints it.
type PaneAnswer struct {
	Reason string `json:"reason"`
	Text   string `json:"text"`
}

func renderPaneAnswer(answer PaneAnswer, jsonOut bool) {
	if jsonOut {
		write(orchjson.Text(struct {
			Outcome string `json:"outcome"`
			Reason  string `json:"reason"`
			Text    string `json:"text"`
		}{"answer", answer.Reason, answer.Text}, false) + "\n")
	} else {
		write(answer.Text + "\n")
	}
}

// WriteEmptyOrJson prints the empty text, or the JSON of jsonValue (the items when none is given), and reports whether it wrote anything.
func WriteEmptyOrJson[T any](items []T, jsonOut bool, emptyText string, jsonValue ...any) bool {
	if len(items) == 0 {
		if jsonOut {
			write("[]\n")
		} else {
			write(emptyText + "\n")
		}
		return true
	}
	if !jsonOut {
		return false
	}
	var value any = items
	if len(jsonValue) > 0 {
		value = jsonValue[0]
	}
	write(orchjson.Text(value, true) + "\n")
	return true
}

// paneOptions are the flags every single-pane verb reads, and its one required target.
type paneOptions struct {
	json   bool
	steal  bool
	target string
}

func readPaneOptions(invocation cli.Invocation) (paneOptions, error) {
	target, err := RequiredWord(invocation, 0)
	if err != nil {
		return paneOptions{}, err
	}
	return paneOptions{json: invocation.Flags.Has("--json"), steal: invocation.Flags.Has("--steal"), target: target}, nil
}

func paneInvocation(verb string, args []string) (cli.Invocation, paneOptions, error) {
	invocation, err := parseVerbInvocation(verb, args)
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

func paneText(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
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
	if !all && self.Space != nil {
		kept := entities[:0:0]
		for _, entity := range entities {
			if shared.SameSpace(entity.Space, self.Space) {
				kept = append(kept, entity)
			}
		}
		entities = kept
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	spaces := current.Spaces
	if jsonOut {
		type paneRow struct {
			Key           string  `json:"key"`
			PaneId        *string `json:"paneId"`
			Name          *string `json:"name"`
			Tab           *string `json:"tab"`
			Agent         *string `json:"agent"`
			Focused       bool    `json:"focused"`
			State         *string `json:"state"`
			BackendStatus *string `json:"backendStatus"`
			SessionPath   *string `json:"sessionPath"`
			PresenceOnly  bool    `json:"presenceOnly"`
			Space         *string `json:"space"`
			SpaceName     *string `json:"spaceName"`
		}
		rows := make([]paneRow, len(entities))
		for i, e := range entities {
			state := e.BackendStatus
			if state == nil {
				state = presenceState(e)
			}
			rows[i] = paneRow{e.Key, e.PaneId, e.Name, e.TabLabel, e.Agent, e.Focused, state, e.BackendStatus, e.SessionPath, e.PresenceOnly, e.Space, shared.SpaceName(e.Space, spaces)}
		}
		write(orchjson.Text(rows, true) + "\n")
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
		write(strings.Join(parts, "\t") + "\n")
	}
	return nil
}

// presenceState is the state in an entity's presence record, or nil when it has none.
func presenceState(entity orchd.Entity) *string {
	if entity.Presence == nil || entity.Presence.Status == nil {
		return nil
	}
	state := string(entity.Presence.Status.State)
	return &state
}

// actedPane is a pane verb done: the agent's name and orchd's outcome.
type actedPane struct {
	name string
	done orchd.PaneOutcome0
}

// actOnPane does a pane verb to an agent's pane where it runs, after the lease gate. An answer is printed here and comes back nil.
func actOnPane(ctx context.Context, services types.Services, options paneOptions, action orchd.PaneAction) (*actedPane, error) {
	self, err := commands.WhoAmI(ctx, commands.DaemonClientOf(services))
	if err != nil {
		return nil, err
	}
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
		renderPaneAnswer(PaneAnswer{Reason: string(answer.Reason), Text: answer.Text}, options.json)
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
func parseVerbInvocation(name string, args []string) (cli.Invocation, error) {
	return commands.ParseCommand(name, args)
}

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

func runPaneAction(ctx context.Context, services types.Services, options paneOptions, action orchd.PaneAction, report func(*actedPane) (any, string)) error {
	acted, err := actOnPane(ctx, services, options, action)
	if err != nil || acted == nil {
		return err
	}
	value, line := report(acted)
	if options.json {
		write(orchjson.Text(value, false) + "\n")
	} else {
		write(line)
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
	return runPaneAction(ctx, services, options, action, func(acted *actedPane) (any, string) {
		return struct {
			Target string   `json:"target"`
			Keys   []string `json:"keys"`
			Sent   bool     `json:"sent"`
		}{acted.done.Handle, keys, true}, "Sent keys to " + acted.name + ": " + strings.Join(keys, " ") + "\n"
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
		renderPaneAnswer(PaneAnswer{Reason: lookup.Reason, Text: lookup.Text}, options.json)
		return nil
	}
	screen := lookup.Text
	if options.json {
		write(orchjson.Text(struct {
			Target string  `json:"target"`
			Host   any     `json:"host"`
			Pane   string  `json:"pane"`
			Screen string  `json:"screen"`
			Lines  float64 `json:"lines"`
		}{options.target, read.Host, lookup.Handle, screen, n}, false) + "\n")
		return nil
	}
	write(commands.HostLine(read.Host))
	write("screen (eyeball only - status/result/tail are the truth channel)\n")
	if strings.HasSuffix(screen, "\n") {
		write(screen)
	} else {
		write(screen + "\n")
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
		return tabView{Kind: string(kind), Tab: done.Tab}, nil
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
		renderPaneAnswer(PaneAnswer{Reason: outcome.Reason, Text: outcome.Text}, jsonOut)
		return nil
	}
	if outcome.Kind != kind {
		return nil
	}
	return printKind(outcome)
}

// numberText is a count as the tab table prints it, or a dash when there is none.
func numberText(value *float64) string {
	if value == nil {
		return "-"
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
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
		if WriteEmptyOrJson(tabs, jsonOut, "No groups available.") {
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
			row := []string{id, paneText(t.Label, "-"), numberText(t.Number), numberText(t.PlacementCount), paneText(t.Status, "-")}
			if showHome {
				row = append(row, paneText(t.Workspace, "-"))
			}
			rows[i] = row
		}
		write(text.RenderTable(headers, rows, caps) + "\n")
		return nil
	})
}

func cmdTabNew(ctx context.Context, services types.Services, flags cli.ParsedFlags, jsonOut bool) error {
	label := flags.Value("--label")
	space := flags.Value("--space")
	cwd := ""
	if value := flags.Value("--dir"); value != nil {
		cwd = *value
	} else if directory, err := os.Getwd(); err == nil {
		cwd = directory
	}
	request, err := orchd.NewTabActionNew(orchd.TabActionNew{Kind: orchd.New, Label: label, Cwd: cwd, Space: space})
	if err != nil {
		return err
	}
	return tabVerb(ctx, services, request, false, jsonOut, "created", func(created tabView) error {
		if jsonOut {
			write(orchjson.Text(struct {
				Group      any `json:"group"`
				RootHandle any `json:"rootHandle"`
			}{created.Group, created.RootHandle}, false) + "\n")
		} else {
			write(fmt.Sprintf("Created group %q.\n", paneText(created.Group.Label, "")))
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
		label := paneText(tab.Label, "")
		switch action.kind {
		case "rename":
			if jsonOut {
				write(orchjson.Text(struct {
					Tab     string `json:"tab"`
					Label   string `json:"label"`
					Renamed bool   `json:"renamed"`
				}{tab.Id, action.label, true}, false) + "\n")
			} else {
				write(fmt.Sprintf("Renamed group %q %s %q.\n", label, util.ARROW, action.label))
			}
		case "close":
			if jsonOut {
				write(orchjson.Text(struct {
					Tab    string `json:"tab"`
					Closed bool   `json:"closed"`
				}{tab.Id, true}, false) + "\n")
			} else {
				write(fmt.Sprintf("Closed group %q.\n", label))
			}
		case "focus":
			if jsonOut {
				write(orchjson.Text(struct {
					Tab     string `json:"tab"`
					Focused bool   `json:"focused"`
				}{tab.Id, true}, false) + "\n")
			} else {
				write(fmt.Sprintf("Focused group %q.\n", label))
			}
		default:
			return fmt.Errorf("unknown tab verb %s", action.kind)
		}
		return nil
	})
}

// RequiredWord is the positional word at index the command's grammar requires, or the usage line.
func RequiredWord(invocation cli.Invocation, index int) (string, error) {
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
		target, err := RequiredWord(invocation, 0)
		if err != nil {
			return err
		}
		label, err := RequiredWord(invocation, 1)
		if err != nil {
			return err
		}
		return cmdTabAct(ctx, services, tabAction{kind: "rename", target: target, label: label}, steal, jsonOut)
	case "close", "focus":
		target, err := RequiredWord(invocation, 0)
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
	action, err := orchd.NewPaneActionFocus(orchd.PaneActionFocus{Kind: orchd.PaneAction1KindFocus})
	if err != nil {
		return err
	}
	return runPaneAction(ctx, services, options, action, func(acted *actedPane) (any, string) {
		return struct {
			Target  string `json:"target"`
			Focused bool   `json:"focused"`
		}{acted.done.Handle, true}, "Focused " + acted.name + ".\n"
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
		return types.BackendZoomMode("on"), nil
	}
	if off {
		return types.BackendZoomMode("off"), nil
	}
	return types.BackendZoomMode("toggle"), nil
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
	action, err := orchd.NewPaneActionZoom(orchd.PaneActionZoom{Kind: orchd.Zoom, Mode: orchd.PaneAction2Mode(zoomMode)})
	if err != nil {
		return err
	}
	return runPaneAction(ctx, services, options, action, func(acted *actedPane) (any, string) {
		return struct {
			Target string                `json:"target"`
			Mode   types.BackendZoomMode `json:"mode"`
			Zoomed bool                  `json:"zoomed"`
		}{acted.done.Handle, zoomMode, true}, fmt.Sprintf("Set zoom %s on %s.\n", zoomMode, acted.name)
	})
}

func isBackendSplit(value string) bool {
	return value == "down" || value == "right"
}

// readSplit reads --split <right|down>, or nil when the planner picks.
func readSplit(invocation cli.Invocation) (*string, error) {
	given := invocation.Flags.Value("--split")
	if given == nil || isBackendSplit(*given) {
		return given, nil
	}
	return nil, usageError(invocation, fmt.Sprintf("--split takes right or down, not %q", *given))
}

// CmdMove moves an agent's pane to a group.
func CmdMove(ctx context.Context, services types.Services, args []string) error {
	invocation, options, err := paneInvocation("move", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	tab := flags.Value("--tab")
	newTab := flags.Has("--new-tab")
	label := flags.Value("--label")
	splitValue, err := readSplit(invocation)
	if err != nil {
		return err
	}
	var split *orchd.PaneAction4Split
	if splitValue != nil {
		value := orchd.PaneAction4Split(*splitValue)
		split = &value
	}
	if tab == nil && !newTab {
		return usageError(invocation)
	}
	var moveTab *string
	if !newTab {
		moveTab = tab
	}
	action, err := orchd.NewPaneActionMove(orchd.PaneActionMove{Kind: orchd.Move, Tab: moveTab, Split: split, Label: label})
	if err != nil {
		return err
	}
	acted, err := actOnPane(ctx, services, options, action)
	if err != nil {
		return commands.Die("move failed: " + util.ErrorMessage(err))
	}
	if acted == nil {
		return nil
	}
	var groupID any
	if acted.done.Group != nil {
		groupID = *acted.done.Group
	}
	if options.json {
		write(orchjson.Text(struct {
			Target string `json:"target"`
			Moved  bool   `json:"moved"`
			NewTab bool   `json:"newTab"`
			Tab    any    `json:"tab"`
		}{acted.done.Handle, true, newTab, groupID}, false) + "\n")
	} else if newTab {
		write(fmt.Sprintf("Moved %sto a new group.\n", acted.name))
	} else {
		write(fmt.Sprintf("Moved %sto group %v.\n", acted.name, groupID))
	}
	return nil
}
