// Package run starts a process and returns what it printed. Code that needs a process takes a
// Runner, so a test passes one that returns recorded output and no test starts a real program.
package run

import (
	"bytes"
	"context"
	"io"
	"os/exec"
)

// Command is one process to run.
type Command struct {
	// Name is the program, found on PATH when it has no directory.
	Name string
	// Args are the program's arguments, without the program name.
	Args []string
	// Input is written to the process's standard input. Empty leaves standard input closed.
	Input string
	// Dir is the working directory. Empty means the caller's.
	Dir string
	// Env is the whole environment as KEY=value entries. Nil means the caller's.
	Env []string
	// Stderr receives the process's standard error as it runs, on success and on failure. Nil
	// captures it instead, into the *exec.ExitError a failed process returns.
	Stderr io.Writer
}

// Runner runs one command to its end and returns its standard output. A process that cannot start
// or exits non-zero is an error; an *exec.ExitError carries what the process wrote to standard error.
type Runner func(ctx context.Context, command Command) ([]byte, error)

// Start starts a process the caller supervises.
func Start(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}

// Exec is the Runner that starts the real process.
func Exec(ctx context.Context, command Command) ([]byte, error) {
	cmd := exec.CommandContext(ctx, command.Name, command.Args...)
	cmd.Dir = command.Dir
	cmd.Env = command.Env
	cmd.Stderr = command.Stderr
	if command.Input != "" {
		cmd.Stdin = bytes.NewBufferString(command.Input)
	}
	return cmd.Output()
}

// Recorded is one call a Recorder saw.
type Recorded struct {
	Name  string   `json:"name"`
	Args  []string `json:"args"`
	Input string   `json:"input,omitempty"`
}

// Recorder is a Runner for tests: it records every command and answers each from Reply.
type Recorder struct {
	// Reply returns the output for a command. Nil answers every command with no output.
	Reply func(command Command) ([]byte, error)
	// Calls holds every command run, in order.
	Calls []Recorded
}

// Run is the Recorder's Runner.
func (r *Recorder) Run(_ context.Context, command Command) ([]byte, error) {
	args := command.Args
	if args == nil {
		args = []string{}
	}
	r.Calls = append(r.Calls, Recorded{Name: command.Name, Args: args, Input: command.Input})
	if r.Reply == nil {
		return nil, nil
	}
	return r.Reply(command)
}
