package shell_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCommitEditorValueReducesValidAndInvalidDrafts(t *testing.T) {
	focused := types.EditorSetting{
		Spec:  types.SettingSpec{Key: "monitor.enabled", Type: types.SettingKind{Kind: types.SettingKindBoolean}},
		Value: types.BooleanValue(false),
	}
	editing := types.EditingState{Mode: "editing", Settings: []types.EditorSetting{focused}, FocusedIndex: 0, Focused: focused, Draft: types.BooleanValue(false)}

	committed, err := shell.XCommitEditorValue(editing, types.BooleanValue(true))
	if err != nil {
		t.Fatal(err)
	}
	if committed.Mode != "browsing" || len(committed.PendingWrites) != 1 || committed.PendingWrites[0].Key != focused.Spec.Key || committed.PendingWrites[0].Value != types.BooleanValue(true) {
		t.Fatalf("valid commit = %+v", committed)
	}

	refused, err := shell.XCommitEditorValue(editing, types.TextValue("not a boolean"))
	if err != nil {
		t.Fatal(err)
	}
	if refused.Mode != "editing" || !refused.Reason.Set {
		t.Fatalf("invalid commit = %+v, want editing state with reason", refused)
	}
}
