package client_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRuntimeFilesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/runtime-files.ts") {
		switch call.Fn {
		case "daemonDiscoveryFiles":
			// The script sets ORCH_DAEMON_DISCOVERY_DIR to the empty string and XDG_RUNTIME_DIR to a root.
			getenv := func(name string) string {
				if name == "XDG_RUNTIME_DIR" {
					return "/tmp/parity-runtime"
				}
				return ""
			}
			parity.Same(t, call, client.DaemonDiscoveryFiles(getenv, "linux", "", ""))
		case "daemonRuntimeFiles":
			got := client.DaemonRuntimeFiles(types.OrchDir(parity.Arg[string](t, call, 0)))
			parity.Same(t, call, got)
		case "daemonOwnershipFiles":
			got := client.DaemonOwnershipFiles(types.OrchDir(parity.Arg[string](t, call, 0)))
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestReadPortPath(t *testing.T) {
	for _, test := range []struct {
		input string
		want  int64
		ok    bool
	}{{" 1234\n", 1234, true}, {"0", 0, false}, {"65536", 0, false}, {"bad", 0, false}} {
		file := filepath.Join(t.TempDir(), "orchd.port")
		if err := os.WriteFile(file, []byte(test.input), 0600); err != nil {
			t.Fatal(err)
		}
		got := client.ReadPortPath(file)
		if (got != nil) != test.ok || got != nil && *got != test.want {
			t.Errorf("ReadPortPath(%q) = %v", test.input, got)
		}
	}
}
