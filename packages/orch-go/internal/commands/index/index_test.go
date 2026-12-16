package index_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func word(text string) *string { return &text }

func TestHelpTopicUnknownWord(t *testing.T) {
	if topicOf(t, fstest.MapFS{}, "no-such-command") != nil {
		t.Fatal("a word no command owns has no topic")
	}
}

func TestNeedsFirstRunSetupExempt(t *testing.T) {
	read := func() (*types.OrchSettings, error) { return nil, errors.New("must not be read") }
	for _, cmd := range []string{"setup", "doctor", "settings", "status", "help", "host", "--version"} {
		if got, err := index.NeedsFirstRunSetup(read, word(cmd), true); got || err != nil {
			t.Fatalf("%s: %v %v", cmd, got, err)
		}
	}
	if got, err := index.NeedsFirstRunSetup(read, word("spawn"), false); got || err != nil {
		t.Fatalf("no tty: %v %v", got, err)
	}
	if _, err := index.NeedsFirstRunSetup(read, word("spawn"), true); err == nil {
		t.Fatal("a gated command reads the settings")
	}
}

func TestExemptFromSetupGate(t *testing.T) {
	if index.ExemptFromSetupGate(nil) || index.ExemptFromSetupGate(word("spawn")) || !index.ExemptFromSetupGate(word("host")) {
		t.Fatal("exemptFromSetupGate")
	}
}

func TestPreflightSkew(t *testing.T) {
	got, err := index.PreflightSkew("/orch", []string{"queue", "list", "--stale-ok"})
	if err != nil || len(got) != 2 || got[0] != "queue" || got[1] != "list" {
		t.Fatalf("got %v %v", got, err)
	}
	got, err = index.PreflightSkew("/orch", []string{"status"})
	if err != nil || len(got) != 1 {
		t.Fatalf("a read is never guarded: %v %v", got, err)
	}
}

func TestRequestedHelpTopic(t *testing.T) {
	if topic, err := index.RequestedHelpTopic(fstest.MapFS{}, nil, nil); err != nil || topic != nil {
		t.Fatal("no command, no topic")
	}
	if topic, err := index.RequestedHelpTopic(fstest.MapFS{}, word("zzz"), []string{"--help"}); err != nil || topic != nil {
		t.Fatal("an unknown command, no topic")
	}
}

func TestCommandHandlersNames(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	handlers := index.CommandHandlers(reg, "9.9.9", setup.TerminalPrompter(commands.Stdout), false)
	for _, name := range []string{"status", "events", "kill", "new", "--version", "help"} {
		if handlers[name] == nil {
			t.Fatalf("no handler for %s", name)
		}
	}
	var buffer = new(captured)
	previous := commands.Stdout
	commands.Stdout = outputpkg.New(buffer)
	defer func() { commands.Stdout = previous }()
	if err := handlers["version"](context.Background(), types.Services{}, nil); err != nil || buffer.text != "orch 9.9.9\n" {
		t.Fatalf("version: %q %v", buffer.text, err)
	}
}

type captured struct{ text string }

func (c *captured) Write(data []byte) (int, error) {
	c.text += string(data)
	return len(data), nil
}

// topicOf is HelpTopic(files, word), failing the test when the catalogue does not decode.
func topicOf(t *testing.T, files fs.FS, word string) *string {
	t.Helper()
	topic, err := index.HelpTopic(files, word)
	if err != nil {
		t.Fatal(err)
	}
	return topic
}
