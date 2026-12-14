package shell

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CommitAndFlush validates an edited value through the reducer, then writes it to this editor's file.
func CommitAndFlush(ctx context.Context, session *Session, editing types.EditingState, value any) error {
	key := editing.Focused.Spec.Key
	committed := commitEditorValue(editing, value)
	if committed.Mode == "editing" {
		status := key + ": invalid value"
		if committed.Reason != nil {
			status = *committed.Reason
		}
		CancelEdit(session, editing, &status)
		return nil
	}
	return WriteCommitted(ctx, session, AsBrowsing(committed), key)
}

// CommitPick saves a picked value, or closes the edit when the pick was cancelled.
func CommitPick(ctx context.Context, session *Session, editing types.EditingState, picked any) error {
	if picked == nil {
		CancelEdit(session, editing, nil)
		return nil
	}
	return CommitAndFlush(ctx, session, editing, picked)
}

func commitEditorValue(editing types.EditingState, value any) types.EditorState {
	return reduceEditing(editing, types.EditorAction{Type: "commit", Value: value})
}

func reduceEditing(editing types.EditingState, action types.EditorAction) types.EditorState {
	focused := editing.Focused
	return settings.EditorReducer(types.EditorState{
		Mode: editing.Mode, Settings: editing.Settings, FocusedIndex: editing.FocusedIndex,
		Focused: &focused, Draft: editing.Draft, PendingWrites: editing.PendingWrites, Reason: editing.Reason,
	}, action)
}
