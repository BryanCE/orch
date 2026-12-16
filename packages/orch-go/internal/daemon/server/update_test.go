package server_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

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
