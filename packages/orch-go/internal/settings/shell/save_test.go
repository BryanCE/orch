package shell

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCommitEditorValueReducesValidAndInvalidDrafts(t *testing.T) {
	focused := types.EditorSetting{
		Spec:  types.SettingSpec{Key: "monitor.enabled", Type: types.SettingKind{Kind: types.SettingKindBoolean}},
		Value: false,
	}
	editing := types.EditingState{Mode: "editing", Settings: []types.EditorSetting{focused}, FocusedIndex: 0, Focused: focused, Draft: false}

	committed := commitEditorValue(editing, true)
	if committed.Mode != "browsing" || len(committed.PendingWrites) != 1 || committed.PendingWrites[0].Key != focused.Spec.Key || committed.PendingWrites[0].Value != true {
		t.Fatalf("valid commit = %+v", committed)
	}

	refused := commitEditorValue(editing, "not a boolean")
	if refused.Mode != "editing" || refused.Reason == nil {
		t.Fatalf("invalid commit = %+v, want editing state with reason", refused)
	}
}
