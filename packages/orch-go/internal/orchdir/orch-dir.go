// Package orchdir resolves orch's working directory.
package orchdir

import (
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// OrchDirAt makes a path an orch directory.
func OrchDirAt(path string) types.OrchDir { return types.OrchDir(path) }

// EnvOrchDir reads ORCH_DIR or returns .orch under the user's home directory.
func EnvOrchDir(getenv func(string) string) types.OrchDir {
	if value := getenv("ORCH_DIR"); value != "" {
		return OrchDirAt(value)
	}
	return OrchDirAt(filepath.Join(shared.HomeDir(getenv), ".orch"))
}
