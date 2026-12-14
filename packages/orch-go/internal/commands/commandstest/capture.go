// Package commandstest holds what tests share to read a command's output. It imports no command
// package, so a test inside any of them can use it.
package commandstest

import (
	"io"
	"strings"
)

// Capture runs write with *stdout replaced and returns what write sent to it. It is how a test reads
// a command's output; pass the address of the package's Stdout.
func Capture(stdout *io.Writer, write func()) string {
	var out strings.Builder
	saved := *stdout
	*stdout = &out
	defer func() { *stdout = saved }()
	write()
	return out.String()
}
