// Package types holds types imported from another TypeScript directory.
package types

import "encoding/json"

// ProjectSettingsState describes what was found at a project's settings file.
type ProjectSettingsState struct {
	Kind    string  `json:"kind"`
	Message *string `json:"message,omitempty"`
}

// ProjectSettings is one project directory's settings, read now.
type ProjectSettings struct {
	File     *string                    `json:"file"`
	State    ProjectSettingsState       `json:"state"`
	Settings OrchSettings               `json:"settings"`
	Values   map[string]json.RawMessage `json:"values"`
}
