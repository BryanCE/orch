package server

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/testprobe"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProjectSettingsWithoutAgentRow(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	handle, err := store.OpenHandle(ctx, directory, time.Second, testprobe.Process{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	}()
	var requested []*string
	state := &DaemonState{
		Directory: types.OrchDir(filepath.Clean(directory)),
		Store:     handle,
		Services: types.DaemonServices{SettingsFor: func(project *string) (types.ProjectSettings, error) {
			requested = append(requested, project)
			return types.ProjectSettings{}, nil
		}},
	}

	projectDirectory, err := AgentProjectDirectory(ctx, state, "missing-agent")
	if err != nil {
		t.Fatal(err)
	}
	if projectDirectory != nil {
		t.Fatalf("project directory = %q, want nil", *projectDirectory)
	}
	if _, err := AgentSettings(ctx, state, "missing-agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := state.Services.GlobalSettings(); err != nil {
		t.Fatal(err)
	}
	cwd := "/asked/from"
	if _, err := LockRulingSettings(ctx, state, nil, cwd); err != nil {
		t.Fatal(err)
	}
	if len(requested) != 3 || requested[0] != nil || requested[1] != nil || requested[2] == nil || *requested[2] != cwd {
		t.Fatalf("settings project arguments = %#v", requested)
	}
}
