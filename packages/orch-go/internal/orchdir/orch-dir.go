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
	return EnvOrchDirLookup(getenv, func(key string) (string, bool) {
		value := getenv(key)
		return value, value != ""
	})
}

// EnvOrchDirLookup is EnvOrchDir for a lookup that tells a set variable from an unset one:
// a set ORCH_DIR wins even when it is empty, as the TypeScript `??` read does.
func EnvOrchDirLookup(getenv func(string) string, lookup func(string) (string, bool)) types.OrchDir {
	if value, ok := lookup("ORCH_DIR"); ok {
		return OrchDirAt(value)
	}
	return OrchDirAt(filepath.Join(shared.HomeDir(getenv), ".orch"))
}
