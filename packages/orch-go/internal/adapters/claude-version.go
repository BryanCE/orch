// Package adapters ports Claude integration helpers.
package adapters

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// versionCommand runs the binary and gives what it prints.
type versionCommand func(ctx context.Context, file string, timeoutMs int64) (string, error)

var versionCache struct {
	sync.Mutex
	stamp   string
	version orchd.Optional[string]
}

func runClaudeVersion(ctx context.Context, file string, timeoutMs int64) (string, error) {
	ctx, cancel := contextWithTimeout(ctx, timeoutMs)
	defer cancel()
	out, err := run.Exec(ctx, run.Command{Name: file, Args: []string{"--version"}})
	return string(out), err
}

// contextWithTimeout keeps timeout handling behind one duration conversion.
func contextWithTimeout(ctx context.Context, timeoutMs int64) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
}

// installedBinaryVersion returns the version `bin --version` prints, absent when the binary is absent or prints none.
func installedBinaryVersion(ctx context.Context, getenv func(string) string, bin, hostOS string, timeoutMs int64, run versionCommand) orchd.Optional[string] {
	found, exists := util.BinaryPath(getenv, bin, hostOS)
	if !exists {
		return orchd.Optional[string]{}
	}
	resolved, err := filepath.EvalSymlinks(found)
	if err != nil {
		return orchd.Optional[string]{}
	}
	stamp := util.BinaryStamp(getenv, bin, hostOS)
	if stamp == "" {
		return orchd.Optional[string]{}
	}
	versionCache.Lock()
	defer versionCache.Unlock()
	if versionCache.stamp == stamp {
		return versionCache.version
	}
	if run == nil {
		run = runClaudeVersion
	}
	output, err := run(ctx, resolved, timeoutMs)
	var version orchd.Optional[string]
	if err == nil {
		version = shared.ExtractVersion(js.Trim(output))
	}
	versionCache.stamp = stamp
	versionCache.version = version
	return version
}
