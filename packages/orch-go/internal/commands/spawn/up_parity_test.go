package spawn_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type upParitySettings struct{ settings types.OrchSettings }

func (s upParitySettings) File() types.SettingsFilePath                { return "" }
func (s upParitySettings) Scope() types.SettingsScope                  { return types.GlobalSettingsScope{} }
func (s upParitySettings) Current() (types.OrchSettings, error)        { return s.settings, nil }
func (s upParitySettings) CurrentOrNull() (*types.OrchSettings, error) { return &s.settings, nil }
func (s upParitySettings) Effective() types.TunedSettings              { return types.TunedSettings{} }
func (s upParitySettings) Text() (orchd.Optional[string], error) {
	return orchd.Optional[string]{}, nil
}
func (s upParitySettings) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}
func (s upParitySettings) Reload() (*types.OrchSettings, error) { return &s.settings, nil }
func (s upParitySettings) Update(context.Context, func(orchd.Optional[string]) (string, error)) error {
	return nil
}
