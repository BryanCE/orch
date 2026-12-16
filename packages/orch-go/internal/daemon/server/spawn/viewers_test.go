package spawn

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestNeedsViewer(t *testing.T) {
	tui, acp := types.FormIdTui, types.FormIdAcp
	cases := []struct {
		name string
		plan SpawnAgentPlan
		want bool
	}{
		{"terminal form", SpawnAgentPlan{Form: orchd.Some(tui)}, true},
		{"acp form has no screen", SpawnAgentPlan{Form: orchd.Some(acp)}, false},
		{"far agent asked for a terminal", SpawnAgentPlan{RequestedForm: orchd.Some(tui)}, true},
		{"far agent asked for acp", SpawnAgentPlan{RequestedForm: orchd.Some(acp)}, false},
		{"far agent asked for nothing", SpawnAgentPlan{}, true},
	}
	for _, c := range cases {
		if got := NeedsViewer(c.plan); got != c.want {
			t.Errorf("%s: NeedsViewer = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestViewerHostNamesLinkedHost(t *testing.T) {
	host, err := ViewerHost(SpawnSettings{Host: &types.SpawnHost{Name: "far"}})
	if err != nil || host != "far" {
		t.Fatalf("host = %q, err = %v", host, err)
	}
}

func TestAttachCommand(t *testing.T) {
	restore := util.RunAs(filepath.Join(t.TempDir(), "orch-go"))
	defer restore()
	got, err := AttachCommand("abc")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1] != "attach" || got[2] != "abc" {
		t.Fatalf("command = %v", got)
	}
}

func TestViewerLabel(t *testing.T) {
	if got := viewerLabel("worker", "box"); got != "worker@box" {
		t.Fatalf("label = %q", got)
	}
}

func TestCallerViewerRolesNoPlexer(t *testing.T) {
	roles, err := callerViewerRoles(context.Background(), registry.NewRegistryOf(), orchd.AgentEnvironment{})
	if err != nil || roles != nil {
		t.Fatalf("roles = %+v, err = %v", roles, err)
	}
}
