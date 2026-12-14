// Package servertest builds the daemon state the handler parity tests share. Only _test.go files
// import it: no non-test code imports this package.
package servertest

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/testprobe"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// IdleState is a daemon state over the store in dir, with default settings and no server, loop or timer.
// The store closes when the test ends. The state has no logger: a settings warning would panic, so a
// test that expects one builds its own state.
func IdleState(t *testing.T, dir string) (context.Context, *server.DaemonState) {
	t.Helper()
	ctx := context.Background()
	handle, err := store.OpenHandle(ctx, dir, time.Second, testprobe.Process{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = handle.Close() })
	orchDir := types.OrchDir(dir)
	book := presence.NewBook(handle, orchDir, func(error) {})
	backends := registry.NewRegistry(ctx, os.Getenv, book.Records(), nil, nil, nil)
	// The text testServices in test/helpers/services.ts gives for `settings: {}`: every default.
	global := clienttest.DefaultSettings(dir)
	client, err := services.CreateServices(services.ServicesOptions{OrchDir: &orchDir, Settings: global})
	if err != nil {
		t.Fatal(err)
	}
	daemon := services.DaemonServicesOf(client, nil)
	return ctx, &server.DaemonState{Services: daemon, Directory: orchDir, Store: handle, Wake: server.CreateWakeSignal(), Events: server.NewEvents(), StatusLog: server.NewStatusLog(), Capacity: server.NewCapacityCache(orchDir, handle.Get(), book), Presence: book, Backends: backends, Control: control.NewPrompts()}
}
