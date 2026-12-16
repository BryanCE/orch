// Package commandstest holds what tests share to read a command's output. It imports no command
// package, so a test inside any of them can use it.
package commandstest

import (
	"io"
	"strings"
)

// Capture runs write with stdout redirected and returns what write sent to it. It is how a test reads
// a command's output; pass the package's Stdout.
func Capture(stdout redirectable, write func()) string {
	var out strings.Builder
	saved := stdout.Redirect(&out)
	defer stdout.Redirect(saved)
	write()
	return out.String()
}

// redirectable is an output whose target a test can swap: Redirect sends later writes to to and
// returns the target it had.
type redirectable interface {
	Redirect(to io.Writer) io.Writer
}
