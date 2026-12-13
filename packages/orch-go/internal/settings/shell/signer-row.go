// Package shell contains settings-editor rows for shell-backed settings.
package shell

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// GrantSignerKey is the settings key for the grant signer.
const GrantSignerKey = "grants.signer"

// Orch is orch's own grant signer.
const Orch = "orch"

// Unchosen is what the row shows before the human chooses.
const Unchosen = "not chosen"

// SignerFixed explains why the signer setting cannot be reset or agent-written.
const SignerFixed = "grants.signer changes only with enter, and only with your signature: no agent ever sets it"

// SignerChoice is a grant signer choice.
type SignerChoice = types.SigningChoice

// SignerRow is the grant signer as the editor shows and sets it.
type SignerRow struct {
	Shown SignerChoice
	Set   func(SignerChoice) (string, error)
}

// IsSignerChoice reports whether value names a supported signer.
func IsSignerChoice(value string) bool {
	return value == Orch || value == "tpm" || value == "pin" || value == "hello"
}

// WithSignerRow returns rows with the signer's row first among the grants rows.
func WithSignerRow(rows []settings.EditorSetting, signer SignerRow) []settings.EditorSetting {
	row := settings.EditorSetting{
		Spec:  types.SettingSpec{Key: GrantSignerKey, Group: "grants", Help: "How you approve a grant. Until you choose, no grant is approved. orch is level 1: orch's own grants, approved by your answer in your own terminal. tpm, pin and hello are level 2, recommended: garm, a separate program, holds every grant and your key, and only your signature approves. Enter picks one and asks for its PIN here. Once a garm signer is set, changing it or going back to orch's own grants takes its signature first.", Type: types.SettingKind{Kind: types.SettingKindSigner}, Scope: "install"},
		Value: signer.Shown, Source: types.RowSource{Kind: "default"}, AgentWritable: false,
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
	result := make([]settings.EditorSetting, 0, len(rows)+1)
	result = append(result, rows[:at]...)
	result = append(result, row)
	result = append(result, rows[at:]...)
	return result
}
