package commands_test

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
)

func TestCurrentDirectory(t *testing.T) {
	want, err := os.Getwd()
	if err != nil {
		t.Skip("no working directory")
	}
	if got := commands.CurrentDirectory(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
