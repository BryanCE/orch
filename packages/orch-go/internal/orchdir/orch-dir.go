// Package orchdir resolves orch's working directory.
package orchdir

import (
	"errors"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// OrchDirAt is path as an orch dir, or an error: an orch dir is a non-empty path. It is the one place a path
// becomes an orch dir, called where a path crosses in from outside the type system.
func OrchDirAt(path string) (types.OrchDir, error) {
	if path == "" {
		return "", errors.New("An orch dir is a non-empty path.")
	}
	return types.OrchDir(path), nil
}

// EnvOrchDir reads ORCH_DIR or returns .orch under the user's home directory.
func EnvOrchDir(getenv func(string) string) (types.OrchDir, error) {
	return EnvOrchDirLookup(getenv, func(key string) (string, bool) {
		value := getenv(key)
		return value, value != ""
	})
}

// EnvOrchDirLookup is EnvOrchDir for a lookup that tells a set variable from an unset one:
// a set ORCH_DIR wins even when it is empty, as the TypeScript `??` read does.
func EnvOrchDirLookup(getenv func(string) string, lookup func(string) (string, bool)) (types.OrchDir, error) {
	if value, ok := lookup("ORCH_DIR"); ok {
		return OrchDirAt(value)
	}
	return OrchDirAt(filepath.Join(shared.HomeDir(getenv), ".orch"))
}
