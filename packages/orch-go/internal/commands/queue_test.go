package commands

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRenderQueueTasks(t *testing.T) {
	out := captureStdout(t)
	RenderQueueTasks(nil)
	if out.String() != "No queue tasks.\n" {
		t.Fatalf("got %q", out.String())
	}
	out.Reset()
	RenderQueueTasks([]types.TaskRec{{Id: "t1", Text: "do it"}})
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "ID") || !strings.Contains(lines[2], "t1") || !strings.Contains(lines[2], "do it") {
		t.Fatalf("got %q", out.String())
	}
}

func TestScopeFromFlags(t *testing.T) {
	scope, err := scopeFromFlags(t.Context(), types.DaemonClient{}, types.QueueScopeFlags{Space: orchd.Some("s1")})
	if err != nil || scope.SpaceId != "s1" {
		t.Fatalf("got %+v, %v", scope, err)
	}
	scope, err = scopeFromFlags(t.Context(), types.DaemonClient{}, types.QueueScopeFlags{})
	if err != nil || scope.AgentId != "" || scope.PackId != "" || scope.SpaceId != "" {
		t.Fatalf("no flag: %+v, %v", scope, err)
	}
	_, err = scopeFromFlags(t.Context(), types.DaemonClient{}, types.QueueScopeFlags{Agent: orchd.Some("a"), Space: orchd.Some("s1")})
	if err == nil || err.Error() != "Choose exactly one of --agent, --pack or --space" {
		t.Fatalf("got %v", err)
	}
}

func TestTakerOptionsAndOnePositional(t *testing.T) {
	options, err := takerOptions(cli.ParsedFlags{Singles: map[string]string{"--model": "m1"}})
	if err != nil || options.Model != "m1" || options.Lane != "" || options.Harness != "" {
		t.Fatalf("got %+v, %v", options, err)
	}
	if _, err := takerOptions(cli.ParsedFlags{Singles: map[string]string{"--harness": "nope"}}); err == nil || !strings.HasPrefix(err.Error(), "--harness nope is not a harness; use one of ") {
		t.Fatalf("got %v", err)
	}
	if _, err := onePositional(cli.Invocation{}); err == nil {
		t.Fatal("no positional must be a usage error")
	}
	if id, err := onePositional(cli.Invocation{Positional: []string{"t1"}}); err != nil || id != "t1" {
		t.Fatalf("got %q, %v", id, err)
	}
}
