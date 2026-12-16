// Package cli parses and renders the command-line interface.
package cli

import (
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// ParsedFlags stores flag values by their canonical declared name, one map per arity.
type ParsedFlags struct {
	Switches map[string]bool     `json:"-"`
	Singles  map[string]string   `json:"-"`
	Lists    map[string][]string `json:"-"`
}

// Has reports whether a no-value flag was given.
func (f ParsedFlags) Has(name string) bool { return f.Switches[name] }

// Value returns a one-value flag and whether it was given: `--x=` gives the empty text.
func (f ParsedFlags) Value(name string) (string, bool) {
	value, given := f.Singles[name]
	return value, given
}

// Values returns every many-value flag in argv order.
func (f ParsedFlags) Values(name string) []string {
	if values, ok := f.Lists[name]; ok {
		return values
	}
	return []string{}
}

// UnmarshalJSON reads a flag object whose values are true, a string, or an array of strings; any other value is not a given flag.
func (f *ParsedFlags) UnmarshalJSON(body []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return err
	}
	*f = ParsedFlags{Switches: map[string]bool{}, Singles: map[string]string{}, Lists: map[string][]string{}}
	for name, encoded := range raw {
		var on bool
		var single string
		var list []string
		switch {
		case json.Unmarshal(encoded, &on) == nil:
			f.Switches[name] = on
		case json.Unmarshal(encoded, &single) == nil:
			f.Singles[name] = single
		case json.Unmarshal(encoded, &list) == nil && list != nil:
			f.Lists[name] = list
		}
	}
	return nil
}

// Invocation is a command invocation matched against a command spec.
type Invocation struct {
	Command    orchd.CommandSpec         `json:"command"`
	Path       []string                  `json:"path"`
	Flags      ParsedFlags               `json:"flags"`
	Positional []string                  `json:"positional"`
	Undeclared map[string]UndeclaredFlag `json:"undeclared"`
}

// UndeclaredFlag is a flag an open command took without declaring it: given text, or bare when Text is absent.
type UndeclaredFlag struct{ Text orchd.Optional[string] }

// MarshalJSON writes the text, or true for a bare flag.
func (f UndeclaredFlag) MarshalJSON() ([]byte, error) {
	if !f.Text.Set {
		return []byte("true"), nil
	}
	return json.Marshal(f.Text.Value)
}

// UnmarshalJSON reads a string as text and true as a bare flag.
func (f *UndeclaredFlag) UnmarshalJSON(body []byte) error {
	var text string
	if json.Unmarshal(body, &text) == nil {
		*f = UndeclaredFlag{Text: orchd.Some(text)}
		return nil
	}
	var bare bool
	if err := json.Unmarshal(body, &bare); err != nil || !bare {
		return fmt.Errorf("an undeclared flag is text or true, not %s", body)
	}
	*f = UndeclaredFlag{}
	return nil
}

// usageError is an argv refusal with a user-facing usage message.
type usageError struct{ Message string }

func (e usageError) Error() string { return e.Message }

// CommandAt is a command reached by its words: the spec and its command path.
type CommandAt struct {
	Command orchd.CommandSpec
	Path    []string
}

// NoPositionals returns the parsed flags when an invocation has no positional arguments.
func NoPositionals(invocation Invocation) (ParsedFlags, error) {
	if len(invocation.Positional) > 0 {
		return ParsedFlags{}, UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return invocation.Flags, nil
}
