// Package commandstest holds what tests share to read a command's output. It imports no command
// package, so a test inside any of them can use it.
package commandstest

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/output"
)

// Capture runs write with stdout redirected and returns what write sent to it. It is how a test reads
// a command's output; pass the package's Stdout.
func Capture(stdout *output.Output, write func()) string {
	var out strings.Builder
	saved := stdout.Redirect(&out)
	defer stdout.Redirect(saved)
	write()
	return out.String()
}
