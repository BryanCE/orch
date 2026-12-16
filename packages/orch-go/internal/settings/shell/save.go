package shell

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// commitAndFlush validates an edited value through the reducer, then writes it to this editor's file.
func commitAndFlush(ctx context.Context, session *Session, editing types.EditingState, value types.SettingValue) error {
	key := editing.Focused.Spec.Key
	committed, err := commitEditorValue(editing, value)
	if err != nil {
		return err
	}
	if committed.Mode == "editing" {
		status := key + ": invalid value"
		if committed.Reason.Set {
			status = committed.Reason.Value
		}
		cancelEdit(session, editing, orchd.Some(status))
		return nil
	}
	return writeCommitted(ctx, session, asBrowsing(committed), key)
}

// commitPick saves a picked value, or closes the edit when the pick was cancelled: a pick of no value.
func commitPick(ctx context.Context, session *Session, editing types.EditingState, picked types.SettingValue) error {
	switch picked.(type) {
	case types.UnsetValue:
		cancelEdit(session, editing, orchd.Optional[string]{})
		return nil
	case types.BooleanValue, types.NumberValue, types.ChoiceValue, types.MultiValue, types.TextValue, types.PromptValue, types.SignerValue, types.SinksValue, types.ModelsValue, types.CompactionValue, types.LineupValue, types.ListValue:
	}
	return commitAndFlush(ctx, session, editing, picked)
}

func commitEditorValue(editing types.EditingState, value types.SettingValue) (types.EditorState, error) {
	action, err := types.CommitAction(value)
	if err != nil {
		return types.EditorState{}, err
	}
	return reduceEditing(editing, action), nil
}

func reduceEditing(editing types.EditingState, action types.EditorAction) types.EditorState {
	focused := editing.Focused
	return settings.EditorReducer(types.EditorState{
		Mode: editing.Mode, Settings: editing.Settings, FocusedIndex: editing.FocusedIndex,
		Focused: &focused, Draft: editing.Draft, PendingWrites: editing.PendingWrites, Reason: editing.Reason,
	}, action)
}
