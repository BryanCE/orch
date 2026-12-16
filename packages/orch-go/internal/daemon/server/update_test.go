package server_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestCheckReleaseParity(t *testing.T) {
	type input struct {
		Tags     map[string]string    `json:"tags"`
		Settings types.UpdateSettings `json:"settings"`
	}
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/update.ts") {
		arg := parity.Arg[input](t, call, 0)
		registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("accept") != "application/vnd.npm.install-v1+json" {
				t.Errorf("unexpected accept header: %s", r.Header.Get("accept"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"dist-tags": arg.Tags})
		}))
		settings := arg.Settings
		settings.RegistryURL = registry.URL
		got, err := server.CheckRelease(context.Background(), settings, util.PackageManifest{Name: "@example/orch", Version: "1.0.0"}, registry.Client())
		registry.Close()
		if err != nil {
			parity.SameError(t, call, err)
		} else {
			parity.Same(t, call, got)
		}
	}
}

func TestCommandInstallerRecordsCommand(t *testing.T) {
	recorder := &run.Recorder{}
	settings := types.UpdateSettings{InstallCommand: []string{"npm", "install", "-g"}}
	if err := server.CommandInstaller(context.Background(), settings, "orch@1.2.3", recorder.Run); err != nil {
		t.Fatal(err)
	}
	if len(recorder.Calls) != 1 || recorder.Calls[0].Name != "npm" || len(recorder.Calls[0].Args) != 3 || recorder.Calls[0].Args[2] != "orch@1.2.3" {
		t.Fatalf("unexpected installer command: %#v", recorder.Calls)
	}
}
