package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type parityCatalogue struct{}

func (parityCatalogue) Read(bin string, argv []string, stdin orchd.Optional[string]) string {
	value := "null"
	if stdin.Set {
		value = stdin.Value
	}
	return `{"bin":"` + bin + `","argv":["` + argv[0] + `"],"stdin":"` + value + `"}`
}
func (parityCatalogue) Warm(context.Context, string, []string, orchd.Optional[string]) error {
	return nil
}
func (parityCatalogue) Forget() error { return nil }

func TestDaemonServicesOfParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/services.ts")
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	orchDir := types.OrchDir("/work/project")
	manager := settings.FileSettingsManager(reg, orchDir)
	logger := log.CreateLogger(types.LoggerOptions{File: "/work/project/orch.log", Level: types.LogLevelInfo, Proc: orchd.Cli, Now: time.Now})
	host := types.Host{Os: types.HostOsLinux, Wsl: false}
	client := types.Services{OrchDir: orchDir, Settings: manager, Logger: logger, Host: host}
	daemon := services.DaemonServicesOf(reg, client, parityCatalogue{})
	modelInput := "fixed"
	for _, call := range calls {
		switch call.Fn {
		case "daemonServicesOf":
			got := struct {
				OrchDir       types.OrchDir `json:"orchDir"`
				Host          types.Host    `json:"host"`
				SettingsFile  string        `json:"settingsFile"`
				SettingsScope string        `json:"settingsScope"`
				Model         string        `json:"model"`
			}{daemon.OrchDir, daemon.Host, string(daemon.Settings.File()), string(daemon.Settings.Scope().Kind()), daemon.Models.Read("agent", []string{"models"}, orchd.Some(modelInput))}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
