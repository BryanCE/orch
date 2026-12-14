// Package cli parses and renders the command-line interface.
package cli

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// ParsedFlags stores flag values by their canonical declared name.
type ParsedFlags struct {
	Store map[string]any `json:"-"`
}

// Has reports whether a no-value flag was given.
func (f ParsedFlags) Has(name string) bool { value, ok := f.Store[name]; return ok && value == true }

// Value returns a one-value flag, or nil when it was not given.
func (f ParsedFlags) Value(name string) *string {
	value, ok := f.Store[name].(string)
	if !ok {
		return nil
	}
	return &value
}

// Values returns every many-value flag in argv order.
func (f ParsedFlags) Values(name string) []string {
	value, ok := f.Store[name].([]string)
	if !ok {
		return []string{}
	}
	return value
}

// Invocation is a command invocation matched against a command spec.
type Invocation struct {
	Command    orchd.CommandSpec `json:"command"`
	Path       []string          `json:"path"`
	Flags      ParsedFlags       `json:"flags"`
	Positional []string          `json:"positional"`
	Undeclared map[string]any    `json:"undeclared"`
}

// UsageError is an argv refusal with a user-facing usage message.
type UsageError struct{ Message string }

func (e UsageError) Error() string { return e.Message }

// CommandAt is a command reached by its words: the spec and its command path.
type CommandAt struct {
	Command orchd.CommandSpec
	Path    []string
}

// NoPositionals returns the parsed flags when an invocation has no positional arguments.
func NoPositionals(invocation Invocation) (ParsedFlags, error) {
	if len(invocation.Positional) > 0 {
		return ParsedFlags{}, UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	return invocation.Flags, nil
}
