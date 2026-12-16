package services_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCreateServicesUsesProvidedServices(t *testing.T) {
	orchDir := types.OrchDir(t.TempDir())
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	manager := settings.FileSettingsManager(reg, orchDir)
	logger := log.CreateLogger(types.LoggerOptions{File: log.LogFile(orchDir), Level: types.LogLevelInfo, Proc: orchd.Cli, Now: time.Now})
	host := types.Host{Os: types.HostOsLinux, Wsl: true}
	options := services.ServicesOptions{OrchDir: orchd.Some(orchDir), Settings: manager, Logger: logger}
	services.SetHost(&options, &host)
	services, err := services.CreateServices(reg, options)
	if err != nil {
		t.Fatal(err)
	}
	if services.OrchDir != orchDir {
		t.Fatalf("orch dir %q", services.OrchDir)
	}
	if services.Settings.File() != manager.File() {
		t.Fatalf("settings file %q", services.Settings.File())
	}
	if services.Logger != logger {
		t.Fatal("provided logger was replaced")
	}
	if services.Host != host {
		t.Fatalf("host %#v", services.Host)
	}
}

func TestCreateServicesBuildsMissingServices(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	services, err := services.CreateServices(reg)
	if err != nil {
		t.Fatal(err)
	}
	if services.OrchDir == "" || services.Settings == nil || services.Logger == nil || services.Host.Os == "" || services.Now == nil {
		t.Fatalf("incomplete services: %#v", services)
	}
}
