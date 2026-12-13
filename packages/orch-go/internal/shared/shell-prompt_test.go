package shared

import "testing"

func TestAtShellPrompt(t *testing.T) {
	if !AtShellPrompt(ForegroundProcesses{Processes: []string{"-BASH.EXE"}}) {
		t.Fatal("shell prompt rejected")
	}
	if AtShellPrompt(ForegroundProcesses{Processes: []string{"ssh"}}) {
		t.Fatal("non-shell accepted")
	}
}
