// Package adapters ports Claude integration helpers.
package adapters

import (
	"context"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// versionCommand runs the binary and gives what it prints.
type versionCommand func(file string, timeoutMs int64) (string, error)

// versionCache is the version last read, by the stamp of the binary it was read from. The zero value holds none.
type versionCache struct {
	sync.Mutex
	stamp   string
	version orchd.Optional[string]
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

// installedBinaryVersion returns the version `bin --version` prints, absent when the binary is absent or prints none.
// cache answers again while the binary's stamp is the same.
func installedBinaryVersion(cache *versionCache, getenv func(string) string, bin, hostOS string, timeoutMs int64, run versionCommand) orchd.Optional[string] {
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
	cache.Lock()
	defer cache.Unlock()
	if cache.stamp == stamp {
		return cache.version
	}
	if run == nil {
		run = runClaudeVersion
	}
	output, err := run(resolved, timeoutMs)
	var version orchd.Optional[string]
	if err == nil {
		version = shared.ExtractVersion(js.Trim(output))
	}
	cache.stamp = stamp
	cache.version = version
	return version
}
