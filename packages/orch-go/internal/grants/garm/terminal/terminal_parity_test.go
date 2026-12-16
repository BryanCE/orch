package terminal_test

import (
	"fmt"
)

type terminalParityExit struct{ code int }

func (e terminalParityExit) Error() string { return fmt.Sprintf("exit status %d", e.code) }
func (e terminalParityExit) ExitCode() int { return e.code }
