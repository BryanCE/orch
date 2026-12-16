package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestVersionsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/shared/versions.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "extractVersion":
				output := parity.Arg[string](t, call, 0)
				parity.Same(t, call, ExtractVersion(output))
			case "compareVersions":
				left := parity.Arg[string](t, call, 0)
				right := parity.Arg[string](t, call, 1)
				got, err := CompareVersions(left, right)
				if err != nil {
					parity.SameError(t, call, err)
				} else {
					parity.Same(t, call, got)
				}
			case "versionInRange":
				version := parity.Arg[string](t, call, 0)
				rangeValue := parity.Arg[string](t, call, 1)
				parity.Same(t, call, VersionInRange(version, rangeValue))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
