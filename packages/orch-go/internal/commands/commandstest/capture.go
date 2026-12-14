// Package commandstest holds what tests of the command packages share.
package commandstest

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
)

// Capture runs write and returns what it sent to commands.Stdout, the one place a command writes its output.
func Capture(t *testing.T, write func()) string {
	t.Helper()
	var out strings.Builder
	saved := commands.Stdout
	commands.Stdout = &out
	defer func() { commands.Stdout = saved }()
	write()
	return out.String()
}
