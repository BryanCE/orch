package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestMetadataParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/bridge-bundles/metadata.ts") {
		switch call.Fn {
		case "extensionBundlePath":
			parity.Same(t, call, adapters.ExtensionBundlePath(parity.Arg[string](t, call, 0), parity.Arg[types.ExtensionName](t, call, 1)))
		case "extensionNames":
			parity.Same(t, call, []types.ExtensionName{adapters.XpiExtension, adapters.XompExtension})
		case "extensionSourceDir":
			parity.Same(t, call, map[string]string{"pi-bridge": "pi", "omp-bridge": "omp"})
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
