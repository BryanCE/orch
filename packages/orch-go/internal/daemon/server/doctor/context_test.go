package doctor_test

import (
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestContextOfCarriesThisOrchdsServices(t *testing.T) {
	socket := "/run/orchd.sock"
	state := &server.DaemonState{Services: types.DaemonServices{OrchDir: types.OrchDir(t.TempDir())}, Root: t.TempDir(), Getenv: func(string) string { return "" }, Environ: func() []string { return nil }, Clock: time.Now}
	services := doctor.ContextOf(state, "/work/project", orchd.Some(socket))
	if services.OrchDir != state.Services.OrchDir || services.Project != "/work/project" || services.Socket != orchd.Some(socket) || services.PackageRoot != state.Root {
		t.Fatalf("services = %+v", services)
	}
	machine := map[string]bool{
		"Binding": services.Binding != nil,
		"Client":  services.Client != nil,
		"Getenv":  services.Getenv != nil,
		"Alive":   services.Alive != nil,
		"Lookup":  services.Lookup != nil,
		"Runner":  services.Runner != nil,
		"Now":     services.Now != nil,
	}
	for name, present := range machine {
		if !present {
			t.Fatalf("machine value %s is missing: %+v", name, services)
		}
	}
}

func TestContextOfReadsThisMachine(t *testing.T) {
	state := &server.DaemonState{Services: types.DaemonServices{OrchDir: types.OrchDir(t.TempDir())}, Root: t.TempDir(), Getenv: os.Getenv, Environ: os.Environ, Clock: time.Now}
	services := doctor.ContextOf(state, "/work/project", orchd.Some("/run/orchd.sock"))
	names, err := services.CommandNames()
	if err != nil {
		t.Fatal(err)
	}
	if services.TempDir != os.TempDir() || services.HostOS == "" || len(names) == 0 {
		t.Fatalf("machine = %q %q %v", services.TempDir, services.HostOS, names)
	}
	if !services.Alive(int64(os.Getpid())) {
		t.Fatal("this process was not alive")
	}
	if services.Lookup("an-executable-no-path-holds") != nil {
		t.Fatal("a missing executable was found")
	}
}
