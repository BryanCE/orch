package handlers_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGovernWriteParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/write.ts", dir)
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
	state.Services.Logger = logtest.Discard{}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "governWrite":
				target := parity.Arg[string](t, call, 0)
				params := parity.Arg[orchd.Governance](t, call, 1)
				err := handlers.GovernWrite(ctx, state, target, params, state.Services.Logger)
				parity.SameError(t, call, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
