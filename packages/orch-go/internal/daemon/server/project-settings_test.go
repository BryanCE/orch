package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProjectSettingsWithoutAgentRow(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	handle := storetest.Handle(t, directory)
	var requested []orchd.Optional[string]
	state := &server.DaemonState{
		Directory: types.OrchDir(filepath.Clean(directory)),
		Store:     handle,
		Services: types.DaemonServices{SettingsFor: func(project orchd.Optional[string]) (types.ProjectSettings, error) {
			requested = append(requested, project)
			return types.ProjectSettings{}, nil
		}},
	}

	projectDirectory, err := server.AgentProjectDirectory(ctx, state, "missing-agent")
	if err != nil {
		t.Fatal(err)
	}
	if projectDirectory.Set {
		t.Fatalf("project directory = %q, want none", projectDirectory.Value)
	}
	if _, err := server.AgentSettings(ctx, state, "missing-agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := state.Services.GlobalSettings(); err != nil {
		t.Fatal(err)
	}
	cwd := "/asked/from"
	if _, err := server.LockRulingSettings(ctx, state, orchd.Optional[string]{}, cwd); err != nil {
		t.Fatal(err)
	}
	if len(requested) != 3 || requested[0].Set || requested[1].Set || requested[2] != orchd.Some(cwd) {
		t.Fatalf("settings project arguments = %#v", requested)
	}
}
