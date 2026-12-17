package spawn_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestNeedsViewer(t *testing.T) {
	tui, acp := types.FormIdTui, types.FormIdAcp
	cases := []struct {
		name string
		plan spawn.SpawnAgentPlan
		want bool
	}{
		{"terminal form", spawn.SpawnAgentPlan{Form: orchd.Some(tui)}, true},
		{"acp form has no screen", spawn.SpawnAgentPlan{Form: orchd.Some(acp)}, false},
		{"far agent asked for a terminal", spawn.SpawnAgentPlan{RequestedForm: orchd.Some(tui)}, true},
		{"far agent asked for acp", spawn.SpawnAgentPlan{RequestedForm: orchd.Some(acp)}, false},
		{"far agent asked for nothing", spawn.SpawnAgentPlan{}, true},
	}
	for _, c := range cases {
		if got := spawn.NeedsViewer(c.plan); got != c.want {
			t.Errorf("%s: spawn.NeedsViewer = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestViewerHostNamesLinkedHost(t *testing.T) {
	host, err := spawn.ViewerHost(hoststest.Here(t), spawn.SpawnSettings{Host: &types.SpawnHost{Name: "far"}})
	if err != nil || host != "far" {
		t.Fatalf("host = %q, err = %v", host, err)
	}
}

func TestAttachCommand(t *testing.T) {
	restore := util.RunAs(filepath.Join(t.TempDir(), "orch-go"))
	defer restore()
	got, err := spawn.AttachCommand("abc")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1] != "attach" || got[2] != "abc" {
		t.Fatalf("command = %v", got)
	}
}

func TestViewerLabel(t *testing.T) {
	if got := spawn.ViewerLabel("worker", "box"); got != "worker@box" {
		t.Fatalf("label = %q", got)
	}
}

func TestCallerViewerRolesNoPlexer(t *testing.T) {
	roles, err := spawn.CallerViewerRoles(context.Background(), registry.NewRegistryOf(), orchd.AgentEnvironment{})
	if err != nil || roles != nil {
		t.Fatalf("roles = %+v, err = %v", roles, err)
	}
}
