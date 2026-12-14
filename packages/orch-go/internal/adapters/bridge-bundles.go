// Package adapters contains metadata for shipped extension bundles.
package adapters

import (
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ExtensionBundlePaths are the prebuilt bundles every shipped extension builds to.
func ExtensionBundlePaths(root string) []string {
	return []string{ExtensionBundlePath(root, piExtension), ExtensionBundlePath(root, ompExtension)}
}

// ExtensionBundlePath resolves a shipped bundle in the package checkout or installed package.
func ExtensionBundlePath(root string, name types.ExtensionName) string {
	return filepath.Join(root, "dist", "extensions", string(name)+".js")
}
