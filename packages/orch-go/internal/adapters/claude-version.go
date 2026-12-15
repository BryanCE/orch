// Package adapters ports Claude integration helpers.
package adapters

import (
	"context"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// versionCommand runs the binary and gives what it prints.
type versionCommand func(file string, timeoutMs int64) (string, error)

var versionCache struct {
	sync.Mutex
	stamp   string
	version types.Null[string]
}

func runClaudeVersion(file string, timeoutMs int64) (string, error) {
	ctx, cancel := contextWithTimeout(timeoutMs)
	defer cancel()
	out, err := exec.CommandContext(ctx, file, "--version").Output()
	return string(out), err
}

// contextWithTimeout keeps timeout handling behind one duration conversion.
func contextWithTimeout(timeoutMs int64) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)
}

// installedBinaryVersion returns the version `bin --version` prints, or nil when the binary is absent or prints none.
func installedBinaryVersion(getenv func(string) string, bin, hostOS string, timeoutMs int64, run versionCommand) *string {
	found, exists := util.BinaryPath(getenv, bin, hostOS)
	if !exists {
		return nil
	}
	resolved, err := filepath.EvalSymlinks(found)
	if err != nil {
		return nil
	}
	stamp := util.BinaryStamp(getenv, bin, hostOS)
	if stamp == "" {
		return nil
	}
	versionCache.Lock()
	defer versionCache.Unlock()
	if versionCache.stamp == stamp {
		if versionCache.version.Set {
			return &versionCache.version.Value
		}
		return nil
	}
	if run == nil {
		run = runClaudeVersion
	}
	output, err := run(resolved, timeoutMs)
	var version *string
	if err == nil {
		version = shared.ExtractVersion(js.Trim(output))
	}
	versionCache.stamp = stamp
	if version == nil {
		versionCache.version = types.Null[string]{}
	} else {
		versionCache.version = types.Null[string]{Set: true, Value: *version}
	}
	return version
}
