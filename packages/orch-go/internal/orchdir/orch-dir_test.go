package orchdir_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"testing"
)

func TestOrchDirParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/orch-dir.ts") {
		switch c.Fn {
		case "orchDirAt":
			got, err := orchdir.OrchDirAt(parity.Arg[string](t, c, 0))
			parity.SameResult(t, c, got, err)
		case "envOrchDir":
			value := parity.Arg[string](t, c, 0)
			home := parity.Arg[string](t, c, 1)
			getenv := func(key string) string {
				if key == "ORCH_DIR" {
					return value
				}
				if key == "HOME" {
					return home
				}
				return ""
			}
			// The script sets both variables, so both are set, ORCH_DIR possibly to "".
			got, err := orchdir.EnvOrchDirLookup(getenv, func(key string) (string, bool) {
				return getenv(key), key == "ORCH_DIR" || key == "HOME"
			})
			parity.SameResult(t, c, got, err)
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
