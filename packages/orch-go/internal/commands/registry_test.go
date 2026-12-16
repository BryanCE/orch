package commands_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestCommandSpecByNameAndAlias(t *testing.T) {
	if spec := specOf(t, "status"); spec == nil || spec.Name != "status" {
		t.Fatalf("status = %v", spec)
	}
	if spec := specOf(t, "kill"); spec == nil || spec.Name != "close" {
		t.Fatalf("kill = %v", spec)
	}
	if spec := specOf(t, "--version"); spec == nil || spec.Name != "version" {
		t.Fatalf("--version = %v", spec)
	}
	if specOf(t, "nope") != nil {
		t.Fatal("nope should name no command")
	}
}

func TestCommandsAreEverySection(t *testing.T) {
	for _, name := range []string{"status", "dispatch", "result", "queue", "review", "spawn", "tab", "daemon", "help"} {
		spec := specOf(t, name)
		if spec == nil {
			t.Fatalf("%s missing", name)
		}
		if spec.Section == "" || spec.Flags == nil {
			t.Fatalf("%s has no section or flags", name)
		}
	}
}

func TestGlobalFlags(t *testing.T) {
	catalogue, err := orchd.CLI()
	if err != nil {
		t.Fatal(err)
	}
	if flags := catalogue.GlobalFlags; len(flags) != 3 || flags[0].Name != "--help" || flags[2].Name != "--stale-ok" {
		t.Fatalf("global flags = %v", catalogue.GlobalFlags)
	}
}

func TestParseCommand(t *testing.T) {
	invocation, err := commands.ParseCommand("logs", []string{"--level", "info", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if value, given := invocation.Flags.Value("--level"); !given || value != "info" || !invocation.Flags.Has("--json") {
		t.Fatalf("flags = %v", invocation.Flags)
	}
	grant, err := commands.ParseCommand("grant", []string{"test"})
	if err != nil || strings.Join(grant.Path, " ") != "grant test" {
		t.Fatalf("grant = %v, %v", grant.Path, err)
	}
	if _, err := commands.ParseCommand("nope", nil); err == nil || err.Error() != "no command spec named nope" {
		t.Fatalf("err = %v", err)
	}
	if _, err := commands.ParseCommand("logs", []string{"--bogus"}); err == nil {
		t.Fatal("unknown flag should fail")
	}
}

// specOf is CommandSpec(word), failing the test when the catalogue does not decode.
func specOf(t *testing.T, word string) *orchd.CommandSpec {
	t.Helper()
	spec, err := commands.CommandSpec(word)
	if err != nil {
		t.Fatal(err)
	}
	return spec
}
