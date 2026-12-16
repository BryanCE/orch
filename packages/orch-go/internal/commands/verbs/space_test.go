package verbs_test

import (
	"bytes"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
)

func captureOut(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buffer bytes.Buffer
	previous := commands.Stdout
	previousCode := commands.ExitCode
	commands.Stdout = outputpkg.New(&buffer)
	commands.ExitCode = 0
	t.Cleanup(func() { commands.Stdout = previous; commands.ExitCode = previousCode })
	return &buffer
}

func TestEmit(t *testing.T) {
	out := captureOut(t)
	verbs.Emit(map[string]string{"a": "b"}, "text", false)
	verbs.Emit(map[string]string{"a": "b"}, "text", true)
	if out.String() != "text\n{\"a\":\"b\"}\n" {
		t.Fatalf("got %q", out.String())
	}
}
