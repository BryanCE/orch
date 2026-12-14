// Package servertest builds the daemon state the handler parity tests share. Only _test.go files
// import it: no non-test code imports this package.
package servertest

import (
	"fmt"
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// IdleState is a daemon state over the store in dir, with default settings and no server, loop or timer.
// The store closes when the test ends. The state has no logger: a settings warning would panic, so a
// test that expects one builds its own state.
func IdleState(t *testing.T, dir string) (context.Context, *server.DaemonState) {
	t.Helper()
	ctx := context.Background()
	handle, err := store.OpenHandle(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = handle.Close() })
	orchDir := types.OrchDir(dir)
	// The text testServices in test/helpers/services.ts gives for `settings: {}`: every default.
	text := fmt.Sprintf("{\n  \"schemaVersion\": %d,\n  \"runtime\": \"node\"\n}\n", settings.SETTINGS_SCHEMA)
	global := settings.InMemorySettingsManager(&text, settings.SettingsPath(dir))
	daemon := services.DaemonServicesOf(types.Services{OrchDir: orchDir, Settings: global}, nil)
	return ctx, &server.DaemonState{Services: daemon, Directory: orchDir, Store: handle, Wake: server.CreateWakeSignal()}
}
