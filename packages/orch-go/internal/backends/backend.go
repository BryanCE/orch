// Package backends ports the pure functions in src/backends/backend.ts.
package backends

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HomeSubject identifies the space or pack for which a home is opened.
type HomeSubject struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// HomeLabel is the label a home is opened with.
func HomeLabel(subject HomeSubject, requested orchd.Optional[string]) string {
	if requested.Value != "" {
		return requested.Value
	}
	id := strings.ToLower(subject.ID)
	id = regexp.MustCompile(`[^a-z0-9_-]+`).ReplaceAllString(id, "-")
	id = strings.Trim(id, "-")
	if id == "" {
		id = subject.Kind
	}
	return "orch-" + subject.Kind + "-" + id
}

// LaunchProgram is the argv a launch runs: a given program, else the harness's worker launch, else
// its plain interactive launch.
func LaunchProgram(adapter types.AgentAdapter, opts types.BackendSpawnOpts) ([]string, error) {
	argv := opts.Program
	if argv == nil && adapter.WorkerLaunch != nil {
		var err error
		if argv, err = adapter.WorkerLaunch.RestrictedInteractiveArgv(opts.SpawnOpts()); err != nil {
			return nil, err
		}
	}
	if argv == nil {
		var err error
		if argv, err = adapter.Harness.InteractiveArgv(opts.SpawnOpts()); err != nil {
			return nil, err
		}
	}
	if len(argv) == 0 {
		return nil, fmt.Errorf("adapter %s returned an empty interactive argv", adapter.Id)
	}
	return argv, nil
}

// launchCommand is the adapter's launch argv as one POSIX shell command line.
func launchCommand(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (string, error) {
	argv, err := LaunchProgram(adapter, opts)
	if err != nil {
		return "", err
	}
	return session.ShellCommand(types.ShellDialectPosix, argv), nil
}

// LabelArgs returns the requested plexer label flag and value, when present.
func LabelArgs(flag string, label orchd.Optional[string]) []string {
	if label.Value == "" {
		return nil
	}
	return []string{flag, label.Value}
}
