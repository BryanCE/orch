package status_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func sortedSetValues(values map[string]struct{}) []string {
	items := make([]string, 0, len(values))
	for value := range values {
		items = append(items, value)
	}
	sort.Strings(items)
	return items
}

func stringSet(values []string) map[string]struct{} {
	if values == nil {
		return nil
	}
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}

func TestOptionsParity(t *testing.T) {
	checks := optionsChecks()
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/options.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			check, known := checks[call.Fn]
			if !known {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			check(t, call)
		})
	}
}

// optionsChecks maps each TypeScript function the parity script calls to the check of one call.
func optionsChecks() map[string]func(*testing.T, parity.Call) {
	return map[string]func(*testing.T, parity.Call){
		"formatSpace": func(t *testing.T, call parity.Call) {
			id, name := parity.Arg[orchd.Optional[string]](t, call, 0), parity.Arg[orchd.Optional[string]](t, call, 1)
			parity.Same(t, call, status.FormatSpace(id, name))
		},
		"displaySpace": func(t *testing.T, call parity.Call) {
			id := parity.Arg[orchd.Optional[string]](t, call, 0)
			parity.Same(t, call, status.DisplaySpace(id, parity.Arg[map[string]string](t, call, 1)))
		},
		"callerScope": func(t *testing.T, call parity.Call) {
			scope := status.CallerScopeOf(parity.Arg[commands.CallerSelf](t, call, 0))
			parity.Same(t, call, map[string]any{"id": scope.ID, "ceiling": scope.Ceiling, "kind": scope.Kind})
		},
		"scopeFleetRows": scopeFleetRowsSame,
		"ownsLiveWorker": func(t *testing.T, call parity.Call) {
			parity.Same(t, call, status.OwnsLiveWorker(parity.Arg[[]orchd.StatusRow](t, call, 0), parity.Arg[orchd.Optional[string]](t, call, 1)))
		},
		"callerNameLabel": func(t *testing.T, call parity.Call) {
			parity.Same(t, call, status.CallerNameLabel(parity.Arg[string](t, call, 0), parity.Arg[orchd.StatusRow](t, call, 1), parity.Arg[orchd.Optional[string]](t, call, 2), parity.Arg[bool](t, call, 3)))
		},
		"formatNoRowsMessage": func(t *testing.T, call parity.Call) {
			parity.Same(t, call, status.FormatNoRowsMessage(parity.Arg[status.NoRowsInfo](t, call, 0)))
		},
		"readNameList": func(t *testing.T, call parity.Call) {
			at := parity.Arg[cli.CommandAt](t, call, 0)
			flag := parity.Arg[string](t, call, 1)
			names, err := status.ReadNameList(at, flag, parity.Arg[orchd.Optional[string]](t, call, 2))
			parity.SameResult(t, call, names, err)
		},
		"filterRowKeys": func(t *testing.T, call parity.Call) {
			columns := stringSet(parity.Arg[[]string](t, call, 1))
			parity.Same(t, call, status.FilterRowKeys(parity.Arg[orchd.StatusRow](t, call, 0), columns))
		},
		"parseStatusOptions": parseStatusOptionsSame,
	}
}

// scopeFleetRowsSame checks ScopeFleetRows against one recorded call.
func scopeFleetRowsSame(t *testing.T, call parity.Call) {
	input := parity.Arg[struct {
		All      bool                   `json:"all"`
		Only     []string               `json:"only"`
		Hide     []string               `json:"hide"`
		AgentKey orchd.Optional[string] `json:"agentKey"`
		Space    orchd.Optional[string] `json:"space"`
		Caller   *struct {
			ID      orchd.Optional[string] `json:"id"`
			Ceiling orchd.Optional[string] `json:"ceiling"`
			Kind    orchd.CallerKind       `json:"kind"`
		} `json:"caller"`
	}](t, call, 1)
	options := status.FleetScope{All: input.All, Only: stringSet(input.Only), Hide: stringSet(input.Hide), AgentKey: input.AgentKey, Space: input.Space}
	if input.Caller != nil {
		options.Caller = &status.CallerScope{ID: input.Caller.ID, Ceiling: input.Caller.Ceiling, Kind: input.Caller.Kind}
	}
	parity.Same(t, call, status.ScopeFleetRows(parity.Arg[[]orchd.StatusRow](t, call, 0), options))
}

// parseStatusOptionsSame checks ParseStatusOptions against one recorded call, as the TypeScript
// options object.
func parseStatusOptionsSame(t *testing.T, call parity.Call) {
	options, err := status.ParseStatusOptions(parity.Arg[[]string](t, call, 0))
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	hide := map[string]any{"columns": sortedSetValues(options.Hide.Columns), "states": sortedSetValues(options.Hide.States)}
	result := map[string]any{
		"json": options.JSON, "human": options.Human, "all": options.All,
		"hide": hide, "live": options.Live, "capacity": options.Capacity,
	}
	if options.Only != nil {
		result["only"] = sortedSetValues(options.Only)
	}
	if options.Agent.Set {
		result["agent"] = options.Agent.Value
	}
	if options.Space.Set {
		result["space"] = options.Space.Value
	}
	parity.Same(t, call, result)
}
