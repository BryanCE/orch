package spawn_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeGroupHome lists a fixed set of groups.
type fakeGroupHome struct {
	types.GroupHomeRole[types.BackendHandle]
	groups []orchd.BackendGroup
}

func (f fakeGroupHome) List(context.Context) ([]orchd.BackendGroup, error) { return f.groups, nil }

// fakeBackend is a backend whose only role is a group home.
type fakeBackend struct {
	types.Backend[types.BackendHandle]
	home *types.GroupHomeRole[types.BackendHandle]
}

func (f fakeBackend) GroupHome() *types.GroupHomeRole[types.BackendHandle] { return f.home }

func TestHomeName(t *testing.T) {
	subject := types.HomeSubject{Kind: types.HomeSubjectPack, ID: "root1"}
	if got := spawn.HomeName("/work/orch", subject); got != "orch" {
		t.Fatalf("spawn.HomeName = %q", got)
	}
	if got := spawn.HomeName("", subject); got != "root1" {
		t.Fatalf("empty directory = %q", got)
	}
	if got := spawn.HomeName("/", subject); got != "root1" {
		t.Fatalf("root directory = %q", got)
	}
}

func TestSpawnEnvOrder(t *testing.T) {
	env := spawn.SpawnEnv(types.OrchDir("/o"), "abc", types.AgentAdapter{}, nil, types.LaunchPolicy{Env: map[string]string{"A": "1", "ORCH_DIR": "/over"}})
	if env[orchd.LaunchEnv] != "abc" || env["A"] != "1" {
		t.Fatalf("env = %v", env)
	}
	if env["ORCH_DIR"] != "/over" {
		t.Fatalf("launch env overrides the orch dir, got %q", env["ORCH_DIR"])
	}
}

func TestSpawnNotesPush(t *testing.T) {
	var notes spawn.SpawnNotes
	notes.Push("a")
	notes.Push("b")
	if len(notes) != 2 || notes[1] != "b" {
		t.Fatalf("notes = %v", notes)
	}
}

func TestFindGroupInSpace(t *testing.T) {
	label := "tab-one"
	other := "ws2"
	home := types.GroupHomeRole[types.BackendHandle](fakeGroupHome{groups: []orchd.BackendGroup{
		{Id: "g1", Label: orchd.Some(label)},
		{Id: "g2", Label: orchd.Some(label), Workspace: orchd.Some(other)},
	}})
	backend := fakeBackend{home: &home}
	ctx := context.Background()
	found, err := spawn.FindGroupInSpace(ctx, backend, orchd.Optional[string]{}, "tab-one")
	if err != nil || found == nil || found.Id != "g1" {
		t.Fatalf("found = %+v, err = %v", found, err)
	}
	workspace := "ws2"
	found, err = spawn.FindGroupInSpace(ctx, backend, orchd.Some(workspace), "g2")
	if err != nil || found == nil || found.Id != "g2" {
		t.Fatalf("by id in workspace = %+v, err = %v", found, err)
	}
	other2 := "ws3"
	if found, _ = spawn.FindGroupInSpace(ctx, backend, orchd.Some(other2), "g2"); found != nil {
		t.Fatalf("a group in another workspace matched: %+v", found)
	}
	if found, _ = spawn.FindGroupInSpace(ctx, fakeBackend{}, orchd.Optional[string]{}, "g1"); found != nil {
		t.Fatalf("a backend without groups matched: %+v", found)
	}
}

type fakeWorkspaceTrust struct {
	cwd string
}

func (f *fakeWorkspaceTrust) PreTrustWorkspace(cwd string) error {
	f.cwd = cwd
	return nil
}

func TestPrepareWorkspaceUsesWorkspaceTrustRole(t *testing.T) {
	trust := &fakeWorkspaceTrust{}
	adapter := types.AgentAdapter{WorkspaceTrust: trust}
	workspace, err := spawn.PrepareWorkspace(spawn.Process{}, "/from", nil, "name", adapter)
	if err != nil || workspace.Cwd != "/from" || workspace.Worktree != nil {
		t.Fatalf("workspace = %+v, err = %v", workspace, err)
	}
	if trust.cwd != "/from" {
		t.Fatalf("trusted cwd = %q, want %q", trust.cwd, "/from")
	}
}

func TestPrepareWorkspaceWithoutWorktree(t *testing.T) {
	workspace, err := spawn.PrepareWorkspace(spawn.Process{}, "/from", nil, "name", types.AgentAdapter{})
	if err != nil || workspace.Cwd != "/from" || workspace.Worktree != nil {
		t.Fatalf("workspace = %+v, err = %v", workspace, err)
	}
}

// Roles is each capability this backend has beyond spawning.
func (f fakeBackend) Roles() types.BackendRoles[types.BackendHandle] {
	return types.BackendRoles[types.BackendHandle]{
		GroupHome: f.GroupHome(),
	}
}
