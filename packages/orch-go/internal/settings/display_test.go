package settings_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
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

type displayManagerArg struct {
	Scope struct {
		Kind types.SettingsScopeKind `json:"kind"`
	} `json:"scope"`
}

func TestDisplayParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/display.ts") {
		switch call.Fn {
		case "layerLabel":
			arg := parity.Arg[displayManagerArg](t, call, 0)
			manager := displayManager{}
			if arg.Scope.Kind == types.SettingsScopeKindProject {
				manager.scope = types.ProjectSettingsScope{}
			} else {
				manager.scope = types.GlobalSettingsScope{}
			}
			parity.Same(t, call, settings.LayerLabel(manager))
		case "displayValue":
			parity.Same(t, call, settings.DisplayTree(parity.Arg[*schema.Value](t, call, 0)))
		case "displaySetting":
			kind := parity.Arg[types.SettingKind](t, call, 1)
			value, err := types.DecodeSettingValue(kind.Kind, parity.Arg[json.RawMessage](t, call, 0))
			if err != nil {
				// A value of another kind than the setting's cannot be held, so it can only be shown as JSON.
				parity.Same(t, call, settings.DisplayTree(parity.Arg[*schema.Value](t, call, 0)))
				continue
			}
			parity.Same(t, call, settings.DisplaySetting(value, kind))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}
