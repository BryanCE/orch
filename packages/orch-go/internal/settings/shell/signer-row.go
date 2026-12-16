// Package shell contains settings-editor rows for shell-backed settings.
package shell

import (
	"context"
	"errors"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// grantSignerKey is the settings key for the grant signer.
const grantSignerKey = orchd.SettingsKeysSigner

// orch is orch's own grant signer.
const orch = "orch"

// Unchosen is what the row shows before the human chooses.
const Unchosen = "not chosen"

// signerFixed explains why the signer setting cannot be reset or agent-written.
const signerFixed = "grants.signer changes only with enter, and only with your signature: no agent ever sets it"

// SignerChoice is a grant signer choice.
type SignerChoice = types.SigningChoice

// SignerRow is the grant signer as the editor shows and sets it.
type SignerRow struct {
	Shown SignerChoice
	Set   func(SignerChoice) (string, error)
}

// isSignerChoice reports whether value names a supported signer.
func isSignerChoice(value string) bool {
	return value == orch || value == "tpm" || value == "pin" || value == "hello"
}

// withSignerRow returns rows with the signer's row first among the grants rows.
func withSignerRow(rows []types.EditorSetting, signer SignerRow) []types.EditorSetting {
	row := types.EditorSetting{
		Spec: types.SettingSpec{Key: grantSignerKey, Group: "grants", Help: "How you approve a grant. Until you choose, no grant is approved. orch is level 1: orch's own grants, approved by your answer in your own terminal. tpm, pin and hello are level 2, recommended: garm, a separate program, holds every grant and your key, and only your signature approves. Enter picks one and asks for its PIN here. Once a garm signer is set, changing it or going back to orch's own grants takes its signature first.", Type: types.SettingKind{Kind: types.SettingKindSigner}, Scope: types.SettingScopeGlobal,
			// The row opens on enter and is set by the signer's picker: no value is ever written to it.
			Read:  func(types.OrchSettings) (types.SettingValue, error) { return types.UnsetValue{}, nil },
			Write: func(context.Context, types.SettingsManager, types.SettingValue) error { return errors.New(signerFixed) },
		},
		Value: types.SignerValue(signer.Shown), Source: types.RowSource{Kind: "default"}, AgentWritable: false,
	}
	if signer.Shown != Unchosen {
		row.Source.Kind = "orchd"
	}
	at := len(rows)
	for i, entry := range rows {
		if strings.HasPrefix(entry.Spec.Key, "grants.") {
			at = i
			break
		}
	}
	result := make([]types.EditorSetting, 0, len(rows)+1)
	result = append(result, rows[:at]...)
	result = append(result, row)
	result = append(result, rows[at:]...)
	return result
}
