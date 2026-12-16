package handlers_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestStatusAnywhereParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/status.ts", dir)
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	ctx, state := servertest.IdleState(t, dir)
	version := float64(settings.SETTINGS_SCHEMA)
	runtime := string(orchd.Node)
	textBytes, err := json.Marshal(types.SettingsFile{SchemaVersion: orchd.Some(version), Runtime: orchd.Some(runtime)})
	if err != nil {
		t.Fatal(err)
	}
	text := string(textBytes)
	manager := settings.InMemorySettingsManager(reg, orchd.Some(text), settings.SettingsPath(dir))
	state.Services.Settings = settings.GlobalSettingsView(manager)
	state.Services.SettingsHandler = settings.CreateSettingsHandler(reg, manager, func(string) {})
	state.Services.SettingsFor = state.Services.SettingsHandler.ForProject
	state.Services.Logger = logtest.Discard{}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "statusAnywhere":
				params := parity.Arg[wire.StatusParams](t, call, 0)
				got, err := handlers.StatusAnywhere(ctx, state, params)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
