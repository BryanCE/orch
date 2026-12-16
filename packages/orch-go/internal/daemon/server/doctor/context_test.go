package doctor

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestContextOfCarriesThisOrchdsServices(t *testing.T) {
	socket := "/run/orchd.sock"
	state := &server.DaemonState{Services: types.DaemonServices{OrchDir: types.OrchDir(t.TempDir())}, Root: t.TempDir()}
	services := ContextOf(state, "/work/project", orchd.Some(socket))
	if services.OrchDir != state.Services.OrchDir || services.Project != "/work/project" || services.Socket != orchd.Some(socket) || services.PackageRoot != state.Root {
		t.Fatalf("services = %+v", services)
	}
	if services.Binding == nil || services.Client == nil || services.Getenv == nil || services.Alive == nil || services.Lookup == nil || services.Runner == nil || services.Now == nil {
		t.Fatalf("a machine value is missing: %+v", services)
	}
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
