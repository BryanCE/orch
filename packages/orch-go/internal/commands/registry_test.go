package commands

import (
	"strings"
	"testing"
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
	if len(GlobalFlags) != 3 || GlobalFlags[0].Name != "--help" || GlobalFlags[2].Name != "--stale-ok" {
		t.Fatalf("global flags = %v", GlobalFlags)
	}
}

func TestPlexerHelpListsEveryBackend(t *testing.T) {
	spec := CommandSpec("spawn")
	if spec == nil || spec.Flags == nil {
		t.Fatal("spawn has no flags")
	}
	for _, flagSpec := range *spec.Flags {
		if flagSpec.Name != "--plexer" {
			continue
		}
		want := "Plexer id: herdr, tmux, orca, headless, held."
		if flagSpec.Help != want {
			t.Fatalf("--plexer help = %q, want %q", flagSpec.Help, want)
		}
		return
	}
	t.Fatal("spawn has no --plexer flag")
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
