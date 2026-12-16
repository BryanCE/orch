package table_test

import (
	"errors"
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHandlerTableParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/table.ts", dir)
	_, state := servertest.IdleState(t, dir)
	handlers, err := table.RpcHandlers(state, launch.HostFacts{Os: orchd.HostOsLinux})
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "methodNames":
				names := make([]string, 0, len(handlers))
				for name := range handlers {
					names = append(names, name)
				}
				sort.Strings(names)
				parity.Same(t, call, names)
			case "unknownMethod":
				method := parity.Arg[string](t, call, 0)
				if handlers[method] != nil {
					t.Fatalf("expected unknown method %q to be refused", method)
				}
				parity.SameError(t, call, errors.New("handlers[method] is not a function"))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
