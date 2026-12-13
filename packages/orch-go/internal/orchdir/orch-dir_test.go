package orchdir

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestOrchDirParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/orch-dir.ts") {
		switch c.Fn {
		case "orchDirAt":
			parity.Same(t, c, OrchDirAt(parity.Arg[string](t, c, 0)))
		case "envOrchDir":
			value := parity.Arg[string](t, c, 0)
			home := parity.Arg[string](t, c, 1)
			parity.Same(t, c, EnvOrchDir(func(key string) string {
				if key == "ORCH_DIR" {
					return value
				}
				if key == "HOME" {
					return home
				}
				return ""
			}))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
