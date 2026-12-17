// Package servertest builds the daemon state the handler parity tests share. Only _test.go files
// import it: no non-test code imports this package.
package servertest

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine/machinetest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var _ processidentity.InstanceProbe = processtest.Process{}

// IdleState is a daemon state over the store in dir, with default settings, a recording logger and no
// server, loop or timer. The store closes when the test ends.
func IdleState(ctx context.Context, t *testing.T, dir string) (context.Context, *server.DaemonState) {
	t.Helper()
	handle := storetest.Handle(t, dir)
	orchDir := types.OrchDir(dir)
	thisHost := hosts.Remember(ctx, os.Getenv, os.Hostname, run.Exec)
	liveness := processplace.NewLiveness(thisHost, processidentity.OSProbe{}, handle)
	book := presence.NewBook(handle, orchDir, liveness, func(error) {})
	backends := registry.NewRegistry(ctx, thisHost, os.Getenv, os.Environ, run.Start, time.Now, func() float64 { return 0.5 }, book.Records(), nil, func() {}, func(types.ToolExecRecord) {}, logtest.Discard{})
	// The text testServices in test/helpers/services.ts gives for `settings: {}`: every default.
	global := clienttest.DefaultSettings(t, dir)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	client, err := services.CreateServices(reg, machinetest.OS(t), services.ServicesOptions{OrchDir: orchd.Some(orchDir), Settings: global, Logger: logtest.NewRecorder()})
	if err != nil {
		t.Fatal(err)
	}
	daemon := services.DaemonServicesOf(reg, client, nil)
	census := entities.NewCensus(backends)
	state := &server.DaemonState{Start: run.Start, Services: daemon, Registry: reg, Clock: time.Now, Getenv: os.Getenv, Environ: os.Environ, Hostname: os.Hostname, Here: thisHost, Work: ctx, Directory: orchDir, Store: handle, Wake: server.CreateWakeSignal(), Events: server.NewEvents(), StatusLog: server.NewStatusLog(), StatusCache: server.NewStatusCache(), Capacity: server.NewCapacityCache(orchDir, handle.Get(), book), Presence: book, Probe: processidentity.OSProbe{}, Liveness: liveness, Backends: backends, Census: census, Control: control.NewPrompts(), Held: server.NewPtyHold(pty.NodePtyProvider{Logger: daemon.Logger}, pty.HeldScreens, func() types.HeldPtySettings { return types.HeldPtySettings{} }, func(string, types.PtyExit, string) {}, func() {}, daemon.Logger)}
	state.Fleet = server.NewFleet(&state.Links, handle, book, liveness, census, daemon.GlobalSettings, "", daemon.Logger, time.Now)
	return ctx, state
}
