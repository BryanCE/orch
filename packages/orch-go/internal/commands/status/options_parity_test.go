package status

import (
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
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
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/options.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "formatSpace":
				id, name := parity.Arg[*string](t, call, 0), parity.Arg[*string](t, call, 1)
				parity.Same(t, call, FormatSpace(id, name))
			case "displaySpace":
				id := parity.Arg[*string](t, call, 0)
				parity.Same(t, call, DisplaySpace(id, parity.Arg[map[string]string](t, call, 1)))
			case "callerScope":
				scope := CallerScopeOf(parity.Arg[commands.CallerSelf](t, call, 0))
				parity.Same(t, call, map[string]any{"id": scope.ID, "ceiling": scope.Ceiling, "kind": scope.Kind})
			case "scopeFleetRows":
				input := parity.Arg[struct {
					All      bool     `json:"all"`
					Only     []string `json:"only"`
					Hide     []string `json:"hide"`
					AgentKey *string  `json:"agentKey"`
					Space    *string  `json:"space"`
					Caller   *struct {
						ID      *string `json:"id"`
						Ceiling *string `json:"ceiling"`
						Kind    string  `json:"kind"`
					} `json:"caller"`
				}](t, call, 1)
				options := FleetScope{All: input.All, Only: stringSet(input.Only), Hide: stringSet(input.Hide), AgentKey: input.AgentKey, Space: input.Space}
				if input.Caller != nil {
					options.Caller = &CallerScope{ID: input.Caller.ID, Ceiling: input.Caller.Ceiling, Kind: types.CallerKind(input.Caller.Kind)}
				}
				parity.Same(t, call, ScopeFleetRows(parity.Arg[[]orchd.StatusRow](t, call, 0), options))
			case "ownsLiveWorker":
				parity.Same(t, call, OwnsLiveWorker(parity.Arg[[]orchd.StatusRow](t, call, 0), parity.Arg[*string](t, call, 1)))
			case "callerNameLabel":
				parity.Same(t, call, CallerNameLabel(parity.Arg[string](t, call, 0), parity.Arg[orchd.StatusRow](t, call, 1), parity.Arg[*string](t, call, 2), parity.Arg[bool](t, call, 3)))
			case "formatNoRowsMessage":
				parity.Same(t, call, FormatNoRowsMessage(parity.Arg[NoRowsInfo](t, call, 0)))
			case "readNameList":
				at := parity.Arg[cli.CommandAt](t, call, 0)
				flag, list := parity.Arg[string](t, call, 1), parity.Arg[*string](t, call, 2)
				names, err := ReadNameList(at, flag, list)
				if err != nil {
					parity.Same(t, call, err)
				} else {
					parity.Same(t, call, names)
				}
			case "filterRowKeys":
				columns := stringSet(parity.Arg[[]string](t, call, 1))
				parity.Same(t, call, FilterRowKeys(parity.Arg[orchd.StatusRow](t, call, 0), columns))
			case "parseStatusOptions":
				options, err := ParseStatusOptions(parity.Arg[[]string](t, call, 0))
				if err != nil {
					parity.Same(t, call, err)
				} else {
					columns := sortedSetValues(options.Hide.Columns)
					states := sortedSetValues(options.Hide.States)
					hide := map[string]any{"columns": columns, "states": states}
					result := map[string]any{
						"json": options.JSON, "human": options.Human, "all": options.All,
						"hide": hide, "live": options.Live, "capacity": options.Capacity,
					}
					if options.Only != nil {
						result["only"] = sortedSetValues(options.Only)
					}
					if options.Agent != nil {
						result["agent"] = *options.Agent
					}
					if options.Space != nil {
						result["space"] = *options.Space
					}
					parity.Same(t, call, result)
				}
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
