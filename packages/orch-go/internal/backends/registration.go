package backends

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// LaunchedAgent is what one launch started: its handle as recorded, and its process on this host.
type LaunchedAgent struct {
	Handle  string              `json:"handle"`
	Process orchd.HostedProcess `json:"process"`
}

// UnplacedRegistration records an agent launched on this host without a plexer placement.
func UnplacedRegistration(cwd string, now float64, backend types.BackendId, harnessID types.AdapterId, key string, opts types.BackendSpawnOpts, launched LaunchedAgent) types.SpawnRegistration {
	workingDir := cwd
	if opts.Cwd != "" {
		workingDir = opts.Cwd
	}
	name := key
	if opts.Name.Set {
		name = opts.Name.Value
	}
	model := ""
	if opts.Model.Set {
		model = opts.Model.Value
	}
	readOnly := (*types.ReadOnly)(nil)
	if opts.Workers != nil {
		readOnly = opts.Workers.ReadOnly
	}
	return types.SpawnRegistration{
		Form: opts.Form, Extension: opts.Extension, Key: key, HarnessID: harnessID,
		BackendID: orchd.Some(string(backend)), Placed: false, Handle: orchd.Some(launched.Handle),
		Cwd: workingDir, Project: orchd.Some(opts.Project), Name: name, Model: model,
		Thinking: opts.Thinking, ReadOnly: readOnly, Worker: opts.Worker.Set && opts.Worker.Value,
		Lane: opts.Lane, Spawner: opts.Spawner, Origin: opts.Origin, Worktree: opts.Worktree,
		Process: launched.Process, Now: orchd.Some(now),
	}
}
