// Package bridgebundles contains metadata for shipped extension bundles.
package bridgebundles

import (
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ExtensionSourceDir maps shipped extension names to their source directories.
var ExtensionSourceDir = map[string]string{"pi-bridge": "pi", "omp-bridge": "omp"}

// ExtensionNames are the basenames of prebuilt ESM bundles.
var ExtensionNames = []types.ExtensionName{"pi-bridge", "omp-bridge"}

// ExtensionBundlePath resolves a shipped bundle in the package checkout or installed package.
func ExtensionBundlePath(root string, name types.ExtensionName) string {
	return filepath.Join(root, "dist", "extensions", string(name)+".js")
}
