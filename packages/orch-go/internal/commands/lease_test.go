package commands

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
)

func captureStdout(t *testing.T) *strings.Builder {
	t.Helper()
	var out strings.Builder
	saved := Stdout
	Stdout = outputpkg.New(&out)
	t.Cleanup(func() { Stdout = saved })
	return &out
}

func TestOneTarget(t *testing.T) {
	got, err := oneTarget(cli.Invocation{Positional: []string{"a"}})
	if err != nil || got != "a" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := oneTarget(cli.Invocation{Positional: []string{"a", "b"}}); err == nil {
		t.Fatal("two targets must be a usage error")
	}
	if _, err := oneTarget(cli.Invocation{}); err == nil {
		t.Fatal("no target must be a usage error")
	}
}

func TestPrintOrphans(t *testing.T) {
	out := captureStdout(t)
	if err := printOrphans(nil, false); err != nil {
		t.Fatal(err)
	}
	if out.String() != "No orphan agents.\n" {
		t.Fatalf("got %q", out.String())
	}
	out.Reset()
	if err := printOrphans([]orchd.Orphan{{Id: "k1", Name: "ann"}}, false); err != nil {
		t.Fatal(err)
	}
	want := "Orphan agents, held by no live agent:\n  ann (k1)\nAdopt them by name: orch adopt <name>...\n"
	if out.String() != want {
		t.Fatalf("got %q", out.String())
	}
	out.Reset()
	if err := printOrphans([]orchd.Orphan{{Id: "k1", Name: "ann"}}, true); err != nil {
		t.Fatal(err)
	}
	if out.String() != `{"orphans":[{"target":"k1","name":"ann"}]}`+"\n" {
		t.Fatalf("got %q", out.String())
	}
}

func TestPrintReaped(t *testing.T) {
	out := captureStdout(t)
	printReaped(nil)
	printReaped([]orchd.LeaseResult{{Name: "ann"}})
	if out.String() != "Nothing reaped.\nReaped ann.\n" {
		t.Fatalf("got %q", out.String())
	}
}
