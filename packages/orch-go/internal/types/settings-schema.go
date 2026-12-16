package types

import (
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// NotifyEntry is one configured notification sink.
type NotifyEntry struct {
	ID      string                 `json:"id"`
	On      []orchd.AgentState     `json:"on,omitempty"`
	URL     orchd.Optional[string] `json:"url,omitzero"`
	Command *NotifyCommand         `json:"command,omitempty"`
}

// NotifyCommand holds a command sink's executable and arguments, or its shell command line.
type NotifyCommand struct {
	Line string
	Argv []string
}

// MarshalJSON writes the command in the string or argument-array form it holds.
func (c NotifyCommand) MarshalJSON() ([]byte, error) {
	if c.Argv != nil {
		return json.Marshal(c.Argv)
	}
	return json.Marshal(c.Line)
}

// UnmarshalJSON reads a command from its string or argument-array form.
func (c *NotifyCommand) UnmarshalJSON(data []byte) error {
	var line string
	if err := json.Unmarshal(data, &line); err == nil {
		c.Line = line
		c.Argv = nil
		return nil
	}
	var argv []string
	if err := json.Unmarshal(data, &argv); err != nil {
		return fmt.Errorf("command must be a string or array of strings: %w", err)
	}
	if len(argv) == 0 {
		return fmt.Errorf("command array must not be empty")
	}
	c.Line = ""
	c.Argv = argv
	return nil
}

// SettingsFilePath is the path of a settings file, as the settings reader made it.
type SettingsFilePath string

// TunedSettings is every setting that has a default: what a reader holds with or without a settings file.
type TunedSettings = orchd.TunedSettings
