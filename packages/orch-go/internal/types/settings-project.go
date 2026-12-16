// Package types holds types imported from another TypeScript directory.
package types

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// ProjectSettingsState describes what was found at a project's settings file.
type ProjectSettingsState struct {
	Kind    string                 `json:"kind"`
	Message orchd.Optional[string] `json:"message,omitzero"`
}

// ProjectSettings is one project directory's settings, read now.
type ProjectSettings struct {
	File     orchd.Optional[string]     `json:"file"`
	State    ProjectSettingsState       `json:"state"`
	Settings OrchSettings               `json:"settings"`
	Values   map[string]json.RawMessage `json:"values"`
}
