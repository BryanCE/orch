package shared

import (
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// LaunchCompaction builds a compaction role that sets one point per launch.
func LaunchCompaction(launchAt func(float64) types.CompactionLaunch, envNames []string) Compaction {
	return Compaction{launchAt: launchAt, envNames: envNames}
}

// Compaction sets one compaction point per launch, through the env names it holds.
type Compaction struct {
	launchAt func(float64) types.CompactionLaunch
	envNames []string
}

func (r Compaction) EnvNames() []string { return r.envNames }
func (r Compaction) Launch(points map[string]float64, model orchd.Optional[string]) types.CompactionLaunch {
	tokens, ok := points[model.Value]
	if !model.Set || !ok {
		return types.CompactionLaunch{Env: map[string]string{}, Args: []string{}}
	}
	return r.launchAt(tokens)
}

// BuildInteractiveArgv builds an interactive harness command.
func BuildInteractiveArgv(command string, opts types.SpawnOpts) []string {
	out := []string{command}
	if opts.Model.Set && opts.Model.Value != "" {
		out = append(out, "--model", opts.Model.Value)
	}
	return out
}

// BuildHeadlessArgv builds a headless harness command.
func BuildHeadlessArgv(command string, mode []string, opts types.SpawnOpts, prompt string) []string {
	out := append([]string{command}, mode...)
	if opts.Model.Set && opts.Model.Value != "" {
		out = append(out, "--model", opts.Model.Value)
	}
	return append(out, prompt)
}

// ExitedState is how a process's exit reads as a state: a signal or a failing code is error, code 0
// is done. ok is false while the process has not exited.
func ExitedState(exitCode orchd.Optional[int], signal orchd.Optional[string]) (state orchd.AgentState, ok bool) {
	if (signal.Set && signal.Value != "") || (exitCode.Set && exitCode.Value != 0) {
		return orchd.AgentStateError, true
	}
	if exitCode.Set && exitCode.Value == 0 {
		return orchd.AgentStateDone, true
	}
	return "", false
}

// TakesModel reports whether a running session of this harness, on this extension, can change its model.
func TakesModel(adapter types.AgentAdapter, extension types.ExtensionRole) bool {
	if adapter.ModelControl != nil {
		return true
	}
	return extension.Bridge != nil && contains(extension.Bridge.Takes, "model")
}

// EchoesPrompts reports whether the session reports each prompt it takes.
func EchoesPrompts(extension types.ExtensionRole) bool {
	return extension.Hooks != nil && contains(extension.Hooks.Reports, types.HookReportPrompt)
}

// offeredExtension returns the extension the harness offers under id, if it offers one.
func offeredExtension(adapter types.AgentAdapter, id string) *types.ExtensionRole {
	for i := range adapter.Extensions {
		if adapter.Extensions[i].Id == id {
			return &adapter.Extensions[i]
		}
	}
	return nil
}

// SpawnExtension selects the extension a launch runs, or returns its refusal.
func SpawnExtension(adapter types.AgentAdapter, chosen orchd.Optional[string], commandMs int64, refuse func(string) error) (types.ExtensionRole, error) {
	var installed orchd.Optional[string]
	if adapter.Version != nil {
		installed = adapter.Version.Installed(commandMs)
	}
	tooOld := func(extension types.ExtensionRole) error {
		return refuse(fmt.Sprintf("%s %s is too old for orch's %s extension, which needs %s; update %s", adapter.Id, installed.Value, extension.Id, extension.Supported.Value, adapter.Id))
	}
	if !chosen.Set {
		for _, extension := range adapter.Extensions {
			if runsOnGo(extension, installed) {
				return extension, nil
			}
		}
		if len(adapter.Extensions) == 0 {
			return types.ExtensionRole{}, tooOld(types.ExtensionRole{})
		}
		return types.ExtensionRole{}, tooOld(adapter.Extensions[len(adapter.Extensions)-1])
	}
	extension := offeredExtension(adapter, chosen.Value)
	if extension == nil {
		offered := make([]string, len(adapter.Extensions))
		for i, item := range adapter.Extensions {
			offered[i] = item.Id
		}
		return types.ExtensionRole{}, refuse(fmt.Sprintf("harness %s has no %s extension; it offers %s", adapter.Id, chosen.Value, strings.Join(offered, ", ")))
	}
	if !runsOnGo(*extension, installed) {
		return types.ExtensionRole{}, tooOld(*extension)
	}
	return *extension, nil
}

func runsOnGo(extension types.ExtensionRole, installed orchd.Optional[string]) bool {
	return !extension.Supported.Set || !installed.Set || VersionInRange(installed.Value, extension.Supported.Value)
}

// IsAdapterId reports whether value names a supported harness adapter.
func IsAdapterId(value string) bool { return types.AdapterId(value).Valid() }

// IsLifecycleVerb reports whether value names a declared session-lifecycle verb.
func IsLifecycleVerb(value string) bool { return types.LifecycleVerb(value).Valid() }

func contains[T comparable](items []T, item T) bool {
	for _, candidate := range items {
		if candidate == item {
			return true
		}
	}
	return false
}
