package policy

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// workerEnv is set on a launch that may not spawn.
const workerEnv = orchd.EnvWorker

// isWorkerLaunch reports whether this process was launched as a worker.
func isWorkerLaunch(env map[string]string) bool { return env[workerEnv] == "1" }

// RoleEnv returns the env that tells a launched process its role.
func RoleEnv(leads bool) map[string]string {
	if leads {
		return map[string]string{}
	}
	return map[string]string{workerEnv: "1"}
}

// orchToolNames are every tool orch itself registers in a worker.
var orchToolNames = []string{"orch_ask", "orch_agents", "orch_send", "orch_read"}

func orchTools(settings types.OrchSettings) []string {
	tools := []string{"orch_ask"}
	if settings.Fleet.WorkerPeerTools {
		return append(tools, "orch_agents", "orch_send", "orch_read")
	}
	return tools
}

// PolicyTools returns the tool allowlist a policy launches under, or nil for no restriction.
func PolicyTools(policy workerPolicy) orchd.Optional[string] {
	return orchd.NonEmpty(strings.Join(policy.AllowTools, ","))
}

// WorkerPolicyFrom resolves the worker policy from loaded settings.
func WorkerPolicyFrom(settings types.OrchSettings) workerPolicy {
	workers := settings.Workers
	allow := []string{}
	if len(workers.AllowTools) > 0 {
		seen := map[string]bool{}
		for _, tool := range append(append([]string{}, workers.AllowTools...), orchTools(settings)...) {
			if !seen[tool] {
				seen[tool] = true
				allow = append(allow, tool)
			}
		}
	}
	return workerPolicy{InheritMcp: workers.InheritMCP, InheritSkills: workers.InheritSkills, BuiltinTools: workers.BuiltinTools, AllowTools: allow, CompactAtTokens: workers.CompactAtTokens, ReadOnly: nil}
}

// ReadOnlyPolicy returns the policy of a read-only worker.
func ReadOnlyPolicy(settings types.OrchSettings, readOnly ReadOnly, tools types.ToolVocabulary) workerPolicy {
	policy := WorkerPolicyFrom(settings)
	policy.InheritMcp = false
	policy.BuiltinTools = true
	policy.AllowTools = append(ReadOnlyTools(tools, readOnly), orchTools(settings)...)
	policy.ReadOnly = &readOnly
	return policy
}

// ContextArgv returns the flags that keep what a launch's policy does not inherit out of its context.
func ContextArgv(switches types.ContextSwitches, opts types.SpawnOpts) []string {
	if opts.Workers == nil {
		return []string{}
	}
	argv := []string{}
	if !opts.Workers.InheritMcp {
		argv = append(argv, switches.MCP...)
	}
	if !opts.Workers.InheritSkills {
		argv = append(argv, switches.Skills...)
	}
	if opts.Worker.Set && opts.Worker.Value {
		argv = append(argv, switches.Lead...)
	}
	return argv
}

func compactionLaunch(adapter types.AgentAdapter, model orchd.Optional[string], policy *types.WorkerPolicy) types.CompactionLaunch {
	if policy == nil || adapter.Compaction == nil {
		return types.CompactionLaunch{Env: map[string]string{}, Args: []string{}}
	}
	points := policy.CompactAtTokens[string(adapter.Id)]
	if points == nil {
		return types.CompactionLaunch{Env: map[string]string{}, Args: []string{}}
	}
	return adapter.Compaction.Launch(points, model)
}

// PolicyEnv returns the env a launch's policy sets.
func PolicyEnv(adapter types.AgentAdapter, model orchd.Optional[string], policy *workerPolicy) map[string]string {
	launch := compactionLaunch(adapter, model, policy)
	result := map[string]string{}
	for key, value := range launch.Env {
		result[key] = value
	}
	if policy != nil {
		if policy.ReadOnly != nil {
			for key, value := range readOnlyEnv(*policy.ReadOnly) {
				result[key] = value
			}
		}
	}
	return result
}

// PolicyEnvNames returns every env name a launch policy can set for an adapter.
func PolicyEnvNames(adapter types.AgentAdapter) []string {
	names := []string{ReadOnlyEnvName, OutDirEnv, workerEnv}
	if adapter.Compaction != nil {
		names = append(adapter.Compaction.EnvNames, names...)
	}
	return names
}

// CompactionArgs returns launch arguments that set a launch's compaction point.
func CompactionArgs(adapter types.AgentAdapter, opts types.SpawnOpts) []string {
	return compactionLaunch(adapter, opts.Model, opts.Workers).Args
}
