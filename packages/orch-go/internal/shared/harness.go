package shared

import (
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NoCompaction is a launch that adds nothing, so the harness keeps its own compaction default.
var NoCompaction = types.CompactionLaunch{Env: map[string]string{}, Args: []string{}}

// NoExtension is the role of a session orch did not launch: it promises no link and reports nothing of orch's.
var NoExtension = types.ExtensionRole{Id: "none"}

// LaunchCompaction builds a compaction role that sets one point per launch.
func LaunchCompaction(launchAt func(float64) types.CompactionLaunch, envNames []string) types.CompactionRole {
	return compactionRole{launchAt: launchAt, envNames: envNames}
}

type compactionRole struct {
	launchAt func(float64) types.CompactionLaunch
	envNames []string
}

func (r compactionRole) EnvNames() []string { return r.envNames }
func (r compactionRole) Launch(points map[string]float64, model *string) types.CompactionLaunch {
	if model == nil {
		return NoCompaction
	}
	tokens, ok := points[*model]
	if !ok {
		return NoCompaction
	}
	return r.launchAt(tokens)
}

// BuildInteractiveArgv builds an interactive harness command.
func BuildInteractiveArgv(command string, opts types.SpawnOpts) []string {
	out := []string{command}
	if opts.Model != nil && *opts.Model != "" {
		out = append(out, "--model", *opts.Model)
	}
	return out
}

// BuildHeadlessArgv builds a headless harness command.
func BuildHeadlessArgv(command string, mode []string, opts types.SpawnOpts, prompt string) []string {
	out := append([]string{command}, mode...)
	if opts.Model != nil && *opts.Model != "" {
		out = append(out, "--model", *opts.Model)
	}
	return append(out, prompt)
}

// ExitedState is how a process's exit reads as a state: a signal or a failing code is error, code 0
// is done. ok is false while the process has not exited.
func ExitedState(exitCode *int, signal *string) (state orchd.AgentState, ok bool) {
	if (signal != nil && *signal != "") || (exitCode != nil && *exitCode != 0) {
		return orchd.AgentStateError, true
	}
	if exitCode != nil && *exitCode == 0 {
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
func SpawnExtension(adapter types.AgentAdapter, chosen *string, commandMs int64, refuse func(string) error) (types.ExtensionRole, error) {
	var installed *string
	if adapter.Version != nil {
		installed = adapter.Version.Installed(commandMs)
	}
	tooOld := func(extension types.ExtensionRole) error {
		version, required := "", ""
		if installed != nil {
			version = *installed
		}
		if extension.Supported != nil {
			required = *extension.Supported
		}
		return refuse(fmt.Sprintf("%s %s is too old for orch's %s extension, which needs %s; update %s", adapter.Id, version, extension.Id, required, adapter.Id))
	}
	if chosen == nil {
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
	extension := offeredExtension(adapter, *chosen)
	if extension == nil {
		offered := make([]string, len(adapter.Extensions))
		for i, item := range adapter.Extensions {
			offered[i] = item.Id
		}
		return types.ExtensionRole{}, refuse(fmt.Sprintf("harness %s has no %s extension; it offers %s", adapter.Id, *chosen, strings.Join(offered, ", ")))
	}
	if !runsOnGo(*extension, installed) {
		return types.ExtensionRole{}, tooOld(*extension)
	}
	return *extension, nil
}

func runsOnGo(extension types.ExtensionRole, installed *string) bool {
	return extension.Supported == nil || installed == nil || VersionInRange(*installed, *extension.Supported)
}

// shimRole returns the shim role bound to the adapter that installs and diagnoses it.
func shimRole(adapter types.ShimRole) types.ShimRole { return adapter }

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
