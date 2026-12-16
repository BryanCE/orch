package settings_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// A whole number prints as orch prints it, never in Go's exponent form (B3).
func TestDisplaySettingFormatsIntegerNumber(t *testing.T) {
	got := settings.DisplaySetting(types.NumberValue(3600000), types.SettingKind{Kind: types.SettingKindNumber})
	if got != "3600000" {
		t.Fatalf("DisplaySetting() = %q, want %q", got, "3600000")
	}
}
