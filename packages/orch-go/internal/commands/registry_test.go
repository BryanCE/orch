package commands

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestCommandSpecByNameAndAlias(t *testing.T) {
	if spec := CommandSpec("status"); spec == nil || spec.Name != "status" {
		t.Fatalf("status = %v", spec)
	}
	if spec := CommandSpec("kill"); spec == nil || spec.Name != "close" {
		t.Fatalf("kill = %v", spec)
	}
	if spec := CommandSpec("--version"); spec == nil || spec.Name != "version" {
		t.Fatalf("--version = %v", spec)
	}
	if CommandSpec("nope") != nil {
		t.Fatal("nope should name no command")
	}
}

func TestCommandsAreEverySection(t *testing.T) {
	for _, name := range []string{"status", "dispatch", "result", "queue", "review", "spawn", "tab", "daemon", "help"} {
		spec := CommandSpec(name)
		if spec == nil {
			t.Fatalf("%s missing", name)
		}
		if spec.Section == nil || spec.Flags == nil {
			t.Fatalf("%s has no section or flags", name)
		}
	}
}

func TestGlobalFlags(t *testing.T) {
	if flags := orchd.CLI().GlobalFlags; len(flags) != 3 || flags[0].Name != "--help" || flags[2].Name != "--stale-ok" {
		t.Fatalf("global flags = %v", orchd.CLI().GlobalFlags)
	}
}

func TestParseCommand(t *testing.T) {
	invocation, err := ParseCommand("logs", []string{"--level", "info", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if value := invocation.Flags.Value("--level"); value == nil || *value != "info" || !invocation.Flags.Has("--json") {
		t.Fatalf("flags = %v", invocation.Flags)
	}
	grant, err := ParseCommand("grant", []string{"test"})
	if err != nil || strings.Join(grant.Path, " ") != "grant test" {
		t.Fatalf("grant = %v, %v", grant.Path, err)
	}
	if _, err := ParseCommand("nope", nil); err == nil || err.Error() != "no command spec named nope" {
		t.Fatalf("err = %v", err)
	}
	if _, err := ParseCommand("logs", []string{"--bogus"}); err == nil {
		t.Fatal("unknown flag should fail")
	}
}
