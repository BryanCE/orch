package settings_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type displayManager struct{ scope types.SettingsScope }

func (m displayManager) File() types.SettingsFilePath              { return "" }
func (m displayManager) Scope() types.SettingsScope                { return m.scope }
func (displayManager) Current() (types.OrchSettings, error)        { return types.OrchSettings{}, nil }
func (displayManager) CurrentOrNull() (*types.OrchSettings, error) { return nil, nil }
func (displayManager) Effective() types.TunedSettings              { return types.TunedSettings{} }
func (displayManager) Text() (orchd.Optional[string], error)       { return orchd.Optional[string]{}, nil }
func (displayManager) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}
func (displayManager) Reload() (*types.OrchSettings, error) { return nil, nil }
func (displayManager) Update(context.Context, func(current orchd.Optional[string]) (string, error)) error {
	return nil
}

// A value of another kind than the setting's cannot be held, so it can only be shown as JSON.
