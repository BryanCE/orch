package commands

import "fmt"

// ExitStatus is a command that failed after it printed its own message: the command line exits with it
// and prints nothing more.
type ExitStatus int

func (s ExitStatus) Error() string { return fmt.Sprintf("exit status %d", int(s)) }
