package shell

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// repairChoiceOf is what a key chooses on the repair screen, and whether the screen answers to the key.
func repairChoiceOf(key string) (types.RepairChoice, bool) {
	switch key {
	case "r":
		return types.RepairChoiceRename, true
	case "s":
		return types.RepairChoiceSet, true
	case "d":
		return types.RepairChoiceDrop, true
	case "l":
		return types.RepairChoiceLeave, true
	}
	return "", false
}

// repairSession is what one repair pass carries between keys.
type repairSession struct {
	state  types.RepairState
	status orchd.Optional[string]
}

// repairScreenOf is the repair screen the pass shows.
func repairScreenOf(session *repairSession, file string) settings.RepairScreen {
	defects := make([]settings.ViewDefect, len(session.state.Defects))
	for i, defect := range session.state.Defects {
		view := settings.ViewDefectOf(defect)
		defects[i] = view
	}
	status := session.status
	if session.state.Reason != "" {
		status = orchd.Some(session.state.Reason)
	}
	return settings.RepairScreen{
		File:         file,
		Defects:      defects,
		Choices:      session.state.Choices,
		FocusedIndex: session.state.FocusedIndex,
		Status:       status,
	}
}

// repairOnce is one repair pass: choose an action per defect until Enter saves or Escape leaves.
// Nil when the person left.
func repairOnce(ctx context.Context, terminal terminal, state types.RepairState, file string, status orchd.Optional[string]) (*types.RepairState, error) {
	session := &repairSession{state: state, status: status}
	clearScreen(terminal)
	cancelled, err := runObservedPrompt(ctx, terminal, func() string {
		columns, rows := terminalSize(terminal)
		return settings.RepairFrame(repairScreenOf(session, file), columns, rows)
	}, tui.IgnoreKey, func(key keyPress) promptAction {
		if key.Name == "return" {
			return promptSubmit
		}
		session.status = orchd.Optional[string]{}
		if key.Name == "up" || key.Name == "down" {
			next, err := settings.RepairReducer(session.state, types.RepairAction{Type: types.RepairActionMove, Direction: types.MoveDirection(key.Name)})
			if err != nil {
				message := err.Error()
				session.status = orchd.Some(message)
				return promptContinue
			}
			session.state = next
			return promptContinue
		}
		if choice, ok := repairChoiceOf(strings.ToLower(key.Char)); ok {
			next, err := settings.RepairReducer(session.state, types.RepairAction{Type: types.RepairActionChoose, Choice: choice})
			if err != nil {
				message := err.Error()
				session.status = orchd.Some(message)
				return promptContinue
			}
			session.state = next
		}
		return promptContinue
	})
	if err != nil {
		return nil, err
	}
	if cancelled {
		return nil, nil
	}
	return &session.state, nil
}

// repairSettingsFile brings settings.json to a state the schema accepts, or reports that the person
// chose to leave it as it is.
//
// This runs BEFORE the editor because the editor cannot exist without a file it can load, and
// refusing to open is what left a person with a diagnosis and no tool. Nothing is written until
// they save, and a defect they leave alone survives untouched: a key one letter off a real one
// holds a value they typed, and orch is not entitled to decide it was junk.
func repairSettingsFile(ctx context.Context, layers SettingsLayers, terminal terminal) (bool, error) {
	manager := layers.Global
	file := string(manager.File())
	var status orchd.Optional[string]
	for {
		text, err := manager.Text()
		if err != nil {
			return false, err
		}
		defects, err := settings.SettingsDefectsIn(layers.Registry, text)
		if err != nil {
			return false, err
		}
		if len(defects) == 0 {
			return true, nil
		}
		chosen, err := repairOnce(ctx, terminal, settings.CreateRepairState(defects), file, status)
		if err != nil {
			return false, err
		}
		if chosen == nil {
			return false, nil
		}
		repairs, err := settings.PlannedRepairs(*chosen)
		if err != nil {
			return false, err
		}
		if len(repairs) == 0 {
			message := "nothing chosen yet - r/s/d picks a fix for the focused key, esc leaves the file untouched"
			status = orchd.Some(message)
			continue
		}
		if err := layers.Save(ctx, func() error { return settings.ApplySettingsRepairs(ctx, layers.Registry, manager, repairs) }); err != nil {
			message := err.Error()
			status = orchd.Some(message)
			continue
		}
		noun := "repairs"
		if len(repairs) == 1 {
			noun = "repair"
		}
		message := fmt.Sprintf("applied %d %s", len(repairs), noun)
		status = orchd.Some(message)
	}
}
