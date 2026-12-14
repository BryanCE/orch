package status

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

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
				parity.Same(t, call, CallerScopeOf(parity.Arg[commands.CallerSelf](t, call, 0)))
			case "scopeFleetRows":
				parity.Same(t, call, ScopeFleetRows(parity.Arg[[]orchd.StatusRow](t, call, 0), parity.Arg[FleetScope](t, call, 1)))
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
				parity.Same(t, call, FilterRowKeys(parity.Arg[orchd.StatusRow](t, call, 0), parity.Arg[map[string]struct{}](t, call, 1)))
			case "parseStatusOptions":
				options, err := ParseStatusOptions(parity.Arg[[]string](t, call, 0))
				if err != nil {
					parity.Same(t, call, err)
				} else {
					parity.Same(t, call, options)
				}
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
