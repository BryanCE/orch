package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"
)

func TestHomeParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/shared/home.ts") {
		switch c.Fn {
		case "homeDir":
			value := parity.Arg[string](t, c, 0)
			parity.Same(t, c, shared.HomeDir(func(key string) string {
				if key == "HOME" {
					return value
				}
				return ""
			}))
		case "expandHome":
			configured := parity.Arg[string](t, c, 0)
			home := parity.Arg[string](t, c, 1)
			parity.Same(t, c, shared.ExpandHome(func(key string) string {
				if key == "HOME" {
					return home
				}
				return ""
			}, configured))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
