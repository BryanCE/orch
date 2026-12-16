package runtime_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRuntimeParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/runtime.ts") {
		switch call.Fn {
		case "ORCH_RUNTIMES":
			parity.Same(t, call, orchd.OrchRuntimeValues)
		case "DEFAULT_RUNTIME":
			parity.Same(t, call, runtime.DefaultRuntime)
		case "RunningRuntime":
			parity.Same(t, call, runtime.RunningRuntime(map[string]string{"bun": "1.2.3"}))
		case "ShebangInterpreter":
			parity.Same(t, call, runtime.ShebangInterpreter(parity.Arg[orchd.OrchRuntime](t, call, 0)))
		case "EntrypointArgs":
			parity.Same(t, call, runtime.EntrypointArgs(parity.Arg[orchd.OrchRuntime](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[[]string](t, call, 2)))
		case "RuntimeArgv":
			parity.Same(t, call, runtime.RuntimeArgv(os.Getenv, parity.Arg[orchd.OrchRuntime](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[[]string](t, call, 2), parity.Arg[types.ShimScope](t, call, 3)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestRunningRuntimeVersionTables(t *testing.T) {
	cases := []struct {
		name     string
		versions map[string]string
		want     orchd.OrchRuntime
	}{
		{name: "bun wins", versions: map[string]string{"bun": "1", "deno": "2"}, want: orchd.Bun},
		{name: "deno", versions: map[string]string{"deno": "2"}, want: orchd.Deno},
		{name: "node fallback", versions: map[string]string{"node": "22"}, want: orchd.Node},
		{name: "empty values", versions: map[string]string{"bun": "", "deno": ""}, want: orchd.Node},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := runtime.RunningRuntime(test.versions); got != test.want {
				t.Fatalf("RunningRuntime(%v) = %q, want %q", test.versions, got, test.want)
			}
		})
	}
}
