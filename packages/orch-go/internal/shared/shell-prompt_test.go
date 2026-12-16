package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"
)

func TestAtShellPrompt(t *testing.T) {
	if !shared.AtShellPrompt(shared.ForegroundProcesses{Processes: []string{"-BASH.EXE"}}) {
		t.Fatal("shell prompt rejected")
	}
	if shared.AtShellPrompt(shared.ForegroundProcesses{Processes: []string{"ssh"}}) {
		t.Fatal("non-shell accepted")
	}
}
