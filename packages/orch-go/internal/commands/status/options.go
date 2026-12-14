package status

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// isTTY reports whether standard output is a terminal.
func isTTY(stdout *os.File) bool { return util.IsTerminal(stdout) }

// FormatSpace shows a space as its name and id, or whichever it has, or a dash.
func FormatSpace(id *string, name *string) string {
	if id == nil || *id == "" {
		return "-"
	}
	if name != nil && *name != "" && *name != *id {
		return fmt.Sprintf("%s (%s)", *name, *id)
	}
	if name != nil {
		return *name
	}
	return *id
}

// DisplaySpace shows a space by the name the settings give its id.
func DisplaySpace(id *string, resolver map[string]string) string {
	return FormatSpace(id, shared.SpaceName(id, resolver))
}

// CallerScope is who is asking, and how far they may see.
type CallerScope struct {
	// ID is the caller's agent id, or nil for an operator without an agent row.
	ID *string
	// Ceiling is the space a session or agent caller may never see past.
	Ceiling *string
	Kind    types.CallerKind
}

// callerScopeOf is the scope a caller's self gives it.
func callerScopeOf(self commands.CallerSelf) CallerScope {
	var ceiling *string
	if string(self.Kind) != "operator" && self.Id != nil {
		ceiling = self.Space
	}
	return CallerScope{ID: self.Id, Ceiling: ceiling, Kind: types.CallerKind(self.Kind)}
}

// fleetScope is which rows of the fleet a caller asked for.
type fleetScope struct {
	All bool
	// Only is `--only`: the states a row must be in, or nil for every state.
	Only map[string]struct{}
	// Hide is `--hide`: the states whose rows are dropped.
	Hide map[string]struct{}
	// AgentKey is the row key `--agent` resolved to; nil means the fleet.
	AgentKey *string
	Space    *string
	Caller   *CallerScope
}

// keepsState is whether a row's state survives `--only` and `--hide`.
func keepsState(row orchd.StatusRow, only map[string]struct{}, hide map[string]struct{}) bool {
	state := agentstate.DisplayStatusState(row)
	if only != nil {
		if _, kept := only[state]; !kept {
			return false
		}
	}
	_, hidden := hide[state]
	return !hidden
}

func matchesRequestedRow(row orchd.StatusRow, opts fleetScope) bool {
	spaceMatches := opts.Space == nil || (row.SpaceId.Ptr() != nil && *row.SpaceId.Ptr() == *opts.Space)
	return spaceMatches && (opts.AgentKey == nil || row.Key == *opts.AgentKey)
}

func belongsToCallerFleet(row orchd.StatusRow, opts fleetScope, caller CallerScope) bool {
	return (opts.All || row.Managed) &&
		shared.WithinSpaceCeiling(row.SpaceId.Ptr(), caller.Ceiling) &&
		(opts.All || row.Owned)
}

func isCurrentFleetRow(row orchd.StatusRow, opts fleetScope, caller CallerScope) bool {
	// The table is the fleet as it is NOW. An agent that has exited is history:
	// `orch result` and `orch tail` still read it, and keeping every dead one
	// that ever recorded a line buried ten working agents under thirty corpses.
	// Naming one agent in `--agent` is how you ask for it back.
	return opts.AgentKey != nil || isCaller(row, caller.ID) || (row.Alive && !row.Exited)
}

func isCaller(row orchd.StatusRow, callerID *string) bool {
	return callerID != nil && row.Key == *callerID
}

func keepsFleetRow(row orchd.StatusRow, opts fleetScope, caller CallerScope) bool {
	return matchesRequestedRow(row, opts) &&
		belongsToCallerFleet(row, opts, caller) &&
		keepsState(row, opts.Only, opts.Hide) &&
		isCurrentFleetRow(row, opts, caller)
}

// ScopeFleetRows keeps the rows the scope asks for, the caller's own first.
func ScopeFleetRows(rows []orchd.StatusRow, opts fleetScope) []orchd.StatusRow {
	caller := CallerScope{Kind: types.CallerKind("operator")}
	if opts.Caller != nil {
		caller = *opts.Caller
	}
	kept := make([]orchd.StatusRow, 0, len(rows))
	for _, row := range rows {
		if keepsFleetRow(row, opts, caller) {
			kept = append(kept, row)
		}
	}
	sort.SliceStable(kept, func(left, right int) bool {
		return isCaller(kept[left], caller.ID) && !isCaller(kept[right], caller.ID)
	})
	return kept
}

// OwnsLiveWorker is whether the caller holds a live agent other than itself.
func OwnsLiveWorker(rows []orchd.StatusRow, callerID *string) bool {
	for _, row := range rows {
		if row.Owned && !isCaller(row, callerID) && row.Alive && !row.Exited {
			return true
		}
	}
	return false
}

// CallerNameLabel marks the caller's own row.
func CallerNameLabel(name string, row orchd.StatusRow, callerID *string, ownsOthers bool) string {
	if !isCaller(row, callerID) {
		return name
	}
	if ownsOthers {
		return fmt.Sprintf("%s (you, %s)", name, policy.Term("orch"))
	}
	return fmt.Sprintf("%s (you)", name)
}

// RootCount is the live roots of one kind: whether the caller is one of them, and how many others there are.
type RootCount struct {
	Yours  bool
	Others int
}

// rootTally is the live roots in the fleet: terminals and harness sessions. Roots are nobody's agents.
type rootTally struct {
	Terminals RootCount
	Sessions  RootCount
}

func rootPhrase(singular, plural string, count RootCount) *string {
	total := count.Others
	if count.Yours {
		total++
	}
	if total == 0 {
		return nil
	}
	whose := make([]string, 0, 2)
	if count.Yours {
		whose = append(whose, "yours")
	}
	if count.Others > 0 {
		noun := "others"
		if count.Others == 1 {
			noun = "other"
		}
		whose = append(whose, fmt.Sprintf("%d %s", count.Others, noun))
	}
	noun := plural
	if total == 1 {
		noun = singular
	}
	phrase := fmt.Sprintf("%d %s: %s", total, noun, strings.Join(whose, " and "))
	return &phrase
}

// noRowsInfo is what the no-rows message says: the live agents of other orchs, and the live roots.
type noRowsInfo struct {
	OtherLive int
	Roots     rootTally
}

// FormatNoRowsMessage says why the caller holds no agents.
func FormatNoRowsMessage(info noRowsInfo) string {
	singular := info.OtherLive == 1
	noun, verb := "live agents", "belong"
	if singular {
		noun, verb = "live agent", "belongs"
	}
	parts := []string{"you hold 0 agents"}
	if phrase := rootPhrase("terminal", "terminals", info.Roots.Terminals); phrase != nil {
		parts = append(parts, *phrase)
	}
	if phrase := rootPhrase("harness session", "harness sessions", info.Roots.Sessions); phrase != nil {
		parts = append(parts, *phrase)
	}
	parts = append(parts, fmt.Sprintf("%d %s %s to other %ss", info.OtherLive, noun, verb, policy.Term("orch")))
	return strings.Join(parts, "; ") + "\n"
}

// ReadNameList is `--hide=a,b`: the trimmed names in the list, lower-cased; nil when the flag is absent.
// A list that names nothing selects nothing, so it is a typo and refused.
func ReadNameList(invocation cli.CommandAt, flag string, list *string) ([]string, error) {
	if list == nil {
		return nil, nil
	}
	names := []string{}
	for _, name := range strings.Split(*list, ",") {
		name = strings.ToLower(js.Trim(name))
		if len(name) > 0 {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		reason := flag + " names nothing"
		return nil, cli.UsageErrorFor(invocation.Command, invocation.Path, &reason)
	}
	return names, nil
}

// statusColumnKeys returns the JSON row keys for a lower-cased table column.
func statusColumnKeys(column string) ([]string, bool) {
	switch column {
	case "host":
		return []string{"host"}, true
	case "id":
		return []string{"key", "agentId"}, true
	case "env":
		return []string{"paneId"}, true
	case "name":
		return []string{"name"}, true
	case "owner":
		return []string{"lease", "leaseKnown"}, true
	case "branch":
		return []string{"branch"}, true
	case "tab":
		return []string{"tab"}, true
	case "agent", "harness":
		return []string{"agent"}, true
	case "form":
		return []string{"form"}, true
	case "cwd":
		return []string{"cwd"}, true
	case "worktree":
		return []string{"worktree"}, true
	case "model":
		return []string{"model"}, true
	case "state":
		return []string{"state", "stateFallback", "exited"}, true
	case "cost":
		return []string{"cost"}, true
	case "ctx":
		return []string{"ctxPercent"}, true
	case "task":
		return []string{"task"}, true
	case "last":
		return []string{"lastText"}, true
	default:
		return nil, false
	}
}

// StatusHide is what `--hide` removes: whole columns, and the rows in some states.
type StatusHide struct {
	Columns map[string]struct{}
	States  map[string]struct{}
}

// statusHide is `--hide=owner,env,done`: a column name drops that column; any other name drops rows in that state.
func statusHide(names []string) StatusHide {
	if names == nil {
		return StatusHide{Columns: map[string]struct{}{}, States: map[string]struct{}{}}
	}
	hide := StatusHide{Columns: map[string]struct{}{}, States: map[string]struct{}{}}
	for _, name := range names {
		if _, isColumn := statusColumnKeys(name); isColumn {
			hide.Columns[name] = struct{}{}
		} else {
			hide.States[name] = struct{}{}
		}
	}
	return hide
}

// FilterRowKeys fills a status output row with the columns that were not hidden.
func FilterRowKeys(row orchd.StatusRow, columns map[string]struct{}) orchd.StatusOutputRow {
	return statusOutputRow(row, columns)
}

// readAgentTarget is `--agent=<target>`: one agent to show, whatever its state. orchd resolves it.
func readAgentTarget(invocation cli.CommandAt, given *string) (*string, error) {
	if given == nil {
		return nil, nil
	}
	target := js.Trim(*given)
	if len(target) == 0 {
		reason := "--agent needs a target, e.g. --agent=ctx-edges"
		return nil, cli.UsageErrorFor(invocation.Command, invocation.Path, &reason)
	}
	return &target, nil
}

// statusOptions are the flags of one `status` call.
type statusOptions struct {
	JSON  bool
	Human bool
	// All is `--all`: the other orchs' agents in the caller's space, and panes orch did not spawn.
	All bool
	// Only is the states `--only` keeps, or nil for every state.
	Only map[string]struct{}
	// Hide is the columns and states `--hide` removes; both empty by default.
	Hide StatusHide
	// Agent is the target named with `--agent`, still unresolved; nil means the fleet.
	Agent    *string
	Live     bool
	Capacity bool
	Space    *string
}

// ParseStatusOptions reads the flags of one `status` call.
func ParseStatusOptions(args []string) (statusOptions, error) {
	invocation, flags, err := commands.ParseCommandWithoutPositionals("status", args)
	if err != nil {
		return statusOptions{}, err
	}
	at := cli.CommandAt{Command: invocation.Command, Path: invocation.Path}
	agent, err := readAgentTarget(at, flags.Value("--agent"))
	if err != nil {
		return statusOptions{}, err
	}
	only, err := ReadNameList(at, "--only", flags.Value("--only"))
	if err != nil {
		return statusOptions{}, err
	}
	hidden, err := ReadNameList(at, "--hide", flags.Value("--hide"))
	if err != nil {
		return statusOptions{}, err
	}
	options := statusOptions{
		JSON:     flags.Has("--json"),
		Human:    flags.Has("--human"),
		All:      flags.Has("--all"),
		Hide:     statusHide(hidden),
		Agent:    agent,
		Live:     flags.Has("--live"),
		Capacity: flags.Has("--capacity"),
		Space:    flags.Value("--space"),
	}
	if only != nil {
		options.Only = map[string]struct{}{}
		for _, name := range only {
			options.Only[name] = struct{}{}
		}
	}
	return options, nil
}
