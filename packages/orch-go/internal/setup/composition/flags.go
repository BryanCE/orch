// Package composition contains setup selection and composition helpers.
package composition

import (
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
)

// setupFlagError is an invalid setup option error.
type setupFlagError struct{ Message string }

func (e setupFlagError) Error() string { return e.Message }

// newSetupFlagError builds an invalid setup option error.
func newSetupFlagError(message string) error { return setupFlagError{Message: message} }

// ValidateSetupFlag narrows a flag to the supported provider set.
func ValidateSetupFlag[Id ~string](kind, value string, supported []Id) (Id, error) {
	names := make([]string, 0, len(supported))
	for _, id := range supported {
		if string(id) == value {
			return id, nil
		}
		names = append(names, string(id))
	}
	var none Id
	return none, fmt.Errorf("Unknown %s %q. Supported %ss: %s.", kind, value, kind, strings.Join(names, ", "))
}

// SetupOptions contains the setup flags after parsing.
type SetupOptions struct {
	Copy        bool     `json:"copy"`
	Install     *bool    `json:"install"`
	Interactive bool     `json:"interactive"`
	RuntimeFlag *string  `json:"runtimeFlag"`
	AdapterFlag *string  `json:"adapterFlag"`
	BackendFlag *string  `json:"backendFlag"`
	ModelFlags  []string `json:"modelFlags"`
	Refresh     bool     `json:"refresh"`
	Skills      *bool    `json:"skills"`
	Smoke       bool     `json:"smoke"`
}

// ParseSetupOptions parses setup flags; stdinIsTTY supplies the terminal state.
func ParseSetupOptions(flags cli.ParsedFlags, stdinIsTTY bool) SetupOptions {
	var install *bool
	if flags.Has("--install") {
		value := true
		install = &value
	} else if flags.Has("--no-install") {
		value := false
		install = &value
	}
	var skills *bool
	if flags.Has("--skills") {
		value := true
		skills = &value
	} else if flags.Has("--no-skills") {
		value := false
		skills = &value
	}
	return SetupOptions{Copy: flags.Has("--copy"), Install: install, Interactive: stdinIsTTY && !flags.Has("--yes"), RuntimeFlag: flags.Value("--runtime"), AdapterFlag: flags.Value("--harness"), BackendFlag: flags.Value("--plexer"), ModelFlags: flags.Values("--model"), Refresh: flags.Has("--refresh"), Skills: skills, Smoke: flags.Has("--smoke")}
}
