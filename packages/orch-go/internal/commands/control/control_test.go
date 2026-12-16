package control_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/control"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestPipedText(t *testing.T) {
	if got := control.PipedText("alpha", "", "done"); got != "[piped from alpha] done" {
		t.Errorf("no instruction = %q", got)
	}
	if got := control.PipedText("alpha", "review this", "done"); got != "[piped from alpha] review this\ndone" {
		t.Errorf("with instruction = %q", got)
	}
}

func TestDispatchFlags(t *testing.T) {
	invocation := cli.Invocation{
		Flags:      cli.ParsedFlags{Switches: map[string]bool{"--raw": true, "--json": true, "--keep-context": true}, Singles: map[string]string{"--file": "prompt.md", "--rename": "beta"}, Lists: map[string][]string{"--with": {"a", "b"}}},
		Positional: []string{"target", "do", "it"},
	}
	flags := control.DispatchFlags(invocation)
	checkDispatchSwitches(t, flags)
	checkDispatchValues(t, flags)
	checkDispatchWithPaths(t, flags)
	if len(flags.Positional) != 3 {
		t.Errorf("Positional = %v", flags.Positional)
	}
	checkBareDispatchFlags(t, control.DispatchFlags(cli.Invocation{Flags: cli.ParsedFlags{}}))
}

// checkDispatchSwitches asserts the boolean dispatch flags were read.
func checkDispatchSwitches(t *testing.T, flags control.DispatchFlagSet) {
	t.Helper()
	if !flags.Raw || !flags.JSON || !flags.KeepContext {
		t.Errorf("booleans = %+v", flags)
	}
}

// checkDispatchValues asserts the --file and --rename values were read.
func checkDispatchValues(t *testing.T, flags control.DispatchFlagSet) {
	t.Helper()
	if !flags.PromptFile.Set || flags.PromptFile.Value != "prompt.md" || !flags.Rename.Set || flags.Rename.Value != "beta" {
		t.Errorf("values = %+v", flags)
	}
}

// checkDispatchWithPaths asserts the --with paths were read in order.
func checkDispatchWithPaths(t *testing.T, flags control.DispatchFlagSet) {
	t.Helper()
	if len(flags.WithPaths) != 2 || flags.WithPaths[0] != "a" || flags.WithPaths[1] != "b" {
		t.Errorf("WithPaths = %v", flags.WithPaths)
	}
}

// checkBareDispatchFlags asserts that no dispatch flag is set when none was given.
func checkBareDispatchFlags(t *testing.T, bare control.DispatchFlagSet) {
	t.Helper()
	if bare.Raw || bare.JSON || bare.KeepContext || bare.PromptFile.Set || bare.Rename.Set || len(bare.WithPaths) != 0 {
		t.Errorf("bare flags = %+v", bare)
	}
}

func TestPromptBody(t *testing.T) {
	typed, err := control.PromptBody(control.DispatchFlagSet{Positional: []string{"target", "do", "the", "thing"}})
	if err != nil || typed != "do the thing" {
		t.Errorf("typed = %q, %v", typed, err)
	}
	empty, err := control.PromptBody(control.DispatchFlagSet{Positional: []string{"target"}})
	if err != nil || empty != "" {
		t.Errorf("empty = %q, %v", empty, err)
	}
	file := filepath.Join(t.TempDir(), "prompt.md")
	if err := os.WriteFile(file, []byte("from a file"), 0o600); err != nil {
		t.Fatal(err)
	}
	fromFile, err := control.PromptBody(control.DispatchFlagSet{Positional: []string{"target"}, PromptFile: orchd.Some(file)})
	if err != nil || fromFile != "from a file" {
		t.Errorf("fromFile = %q, %v", fromFile, err)
	}
	if _, err := control.PromptBody(control.DispatchFlagSet{Positional: []string{"target", "typed"}, PromptFile: orchd.Some(file)}); err == nil || err.Error() != "Give the prompt as arguments or as --file, not both." {
		t.Errorf("both = %v", err)
	}
}

func TestModelReportJSON(t *testing.T) {
	report := orchd.ModelOutput{Target: "p1", Name: "alpha", Requested: "y", Now: "pi/y"}
	data, err := json.Marshal(report)
	want := `{"target":"p1","name":"alpha","requested":"y","old":null,"now":"pi/y","unchanged":false}`
	if err != nil || string(data) != want {
		t.Errorf("report = %s, %v", data, err)
	}
}
