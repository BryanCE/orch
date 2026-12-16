package settings

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestViewDefectForRepair(t *testing.T) {
	expected := json.RawMessage(`"current"`)
	suggestion := "current"
	got := ViewDefectOf(types.SettingsDefect{
		Path:       "defaults.model",
		Value:      textValue("old"),
		Problem:    "invalid value",
		Suggestion: orchd.Some(suggestion),
		Expected:   expected,
	})
	if got.Path != "defaults.model" || got.Value.Str != "old" || got.Problem != "invalid value" || !got.Suggestion.Set || got.Suggestion.Value != suggestion || got.Expected.Str != suggestion {
		t.Fatalf("viewDefectForRepair = %#v", got)
	}
}
