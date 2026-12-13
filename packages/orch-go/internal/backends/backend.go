// Package backends ports the pure functions in src/backends/backend.ts.
package backends

import (
	"fmt"
	"regexp"
	"strings"
)

// HomeSubject identifies the space or pack for which a home is opened.
type HomeSubject struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// HomeLabel is the label a home is opened with.
func HomeLabel(subject HomeSubject, requested *string) string {
	if requested != nil && *requested != "" {
		return *requested
	}
	id := strings.ToLower(subject.ID)
	id = regexp.MustCompile(`[^a-z0-9_-]+`).ReplaceAllString(id, "-")
	id = strings.Trim(id, "-")
	if id == "" {
		id = subject.Kind
	}
	return "orch-" + subject.Kind + "-" + id
}

// BackendSpawnOpts provides the optional program override for a launch.
type BackendSpawnOpts struct {
	Program []string `json:"program"`
}

// AgentLaunch provides the adapter launch arguments.
type AgentLaunch struct {
	ID              string        `json:"id"`
	WorkerLaunch    *WorkerLaunch `json:"workerLaunch"`
	InteractiveArgv []string      `json:"interactiveArgv"`
	LaunchArgv      []string      `json:"launchArgv"`
}

// WorkerLaunch provides restricted interactive launch arguments.
type WorkerLaunch struct {
	RestrictedInteractiveArgv []string `json:"restrictedArgvData"`
}

// LaunchProgram returns the argv a launch runs.
func LaunchProgram(adapter AgentLaunch, opts BackendSpawnOpts) ([]string, error) {
	argv := opts.Program
	if argv == nil && adapter.WorkerLaunch != nil {
		argv = adapter.WorkerLaunch.RestrictedInteractiveArgv
	}
	if argv == nil {
		argv = adapter.InteractiveArgv
	}
	if len(argv) == 0 {
		return nil, fmt.Errorf("adapter %s returned an empty interactive argv", adapter.ID)
	}
	return argv, nil
}
