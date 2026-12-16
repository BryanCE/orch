package doctor

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"net/http"
	"os"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ContextOf is what orchd runs doctor with: its own services, the machine it runs on and the
// transport its server answers on, for the project directory the asking CLI sits in. The manifest of
// the installed orch, the runtime orch runs under and the bundle the extensions build from are the
// caller's to set.
func ContextOf(state *server.DaemonState, project string, socket orchd.Optional[string]) DoctorContext {
	services := state.Services
	var db *store.Store
	if state.Store != nil {
		db = state.Store.Get()
	}
	return DoctorContext{
		OrchDir:          services.OrchDir,
		Logger:           services.Logger,
		settingsRegistry: state.Registry,
		Models:           services.Models,
		SettingsFor:      services.SettingsFor,
		Project:          project,
		Socket:           socket,
		Pipes:            state.Pipes,
		Binding:          newPipesBindingProbe(state.Pipes),
		Client:           http.DefaultClient,
		Store:            db,
		Presence:         state.Presence,
		Backends:         state.Backends,
		Getenv:           os.Getenv,
		HostOS:           string(host.HostOsCurrent()),
		TempDir:          os.TempDir(),
		Home:             shared.HomeDir(os.Getenv),
		Alive:            func(pid int64) bool { return util.PIDAlive(int(pid)) },
		Lookup:           lookupOnPath,
		Runner:           run.Exec,
		PackageRoot:      state.PackageRoot(),
		CommandNames:     state.CommandNames,
		Now:              time.Now,
	}
}

// lookupOnPath finds an executable on this machine's PATH.
func lookupOnPath(name string) *string {
	found, exists := util.BinaryPath(os.Getenv, name, string(host.HostOsCurrent()))
	if !exists {
		return nil
	}
	return &found
}
