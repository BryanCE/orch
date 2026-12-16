package placement

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// MaySpawnBelow reports whether a child launched by this caller may itself spawn under the depth limit.
func MaySpawnBelow(depth, maxDepth int64) bool { return depth+1 < maxDepth }

// WorkerHeaderContextOf builds the header context a caller sends with work for a worker.
type WorkerPlace struct {
	Environment struct {
		Cwd    string
		Branch orchd.Optional[string]
	}
}

func WorkerHeaderContextOf(self orchd.SelfResult, settings types.OrchSettings, place *WorkerPlace) orchd.WorkerCallerContext {
	repliable := self.Id.Set
	context := orchd.WorkerCallerContext{MaySpawn: MaySpawnBelow(self.Depth, settings.Fleet.MaxDepth), SpawnerRepliable: orchd.Some(repliable)}
	if place != nil {
		context.Cwd = place.Environment.Cwd
		if place.Environment.Branch.Set {
			context.WorktreeBranch = place.Environment.Branch.Value
		}
	}
	return context
}

// AgentLaunchEnv builds the environment every plexer launches an agent into.
func AgentLaunchEnv(opts types.BackendSpawnOpts, extra map[string]*string) map[string]string {
	candidates := map[string]*string{}
	// Every ORCH_* variable carried through a spawn starts unset, so the caller's own values override it.
	for _, name := range []string{orchd.LaunchEnv, "ORCH_ENVIRONMENT", "ORCH_DIR", "ORCH_PROJECT", "ORCH_SPACE", "ORCH_HARNESS"} {
		candidates[name] = nil
	}
	if opts.Key.Set {
		candidates[orchd.LaunchEnv] = stringPointer(opts.Key.Value)
	}
	candidates["ORCH_DIR"] = stringPointer(string(opts.OrchDir))
	candidates["ORCH_PROJECT"] = stringPointer(opts.Project)
	for key, value := range extra {
		candidates[key] = value
	}
	for key, value := range opts.Env {
		candidates[key] = stringPointer(value)
	}
	result := map[string]string{}
	for key, value := range candidates {
		if value != nil && *value != "" {
			result[key] = *value
		}
	}
	return result
}
