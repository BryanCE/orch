package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// repairKeys are the keys the repair screen answers to, and what each one chooses.
var repairKeys = map[string]types.RepairChoice{
	"r": types.RepairChoiceRename,
	"s": types.RepairChoiceSet,
	"d": types.RepairChoiceDrop,
	"l": types.RepairChoiceLeave,
}

// repairSession is what one repair pass carries between keys.
type repairSession struct {
	state  types.RepairState
	status *string
}

// repairScreenOf is the repair screen the pass shows.
func repairScreenOf(session *repairSession, file string) settings.RepairScreen {
	defects := make([]settings.ViewDefect, len(session.state.Defects))
	for i, defect := range session.state.Defects {
		view := settings.ViewDefect{Path: defect.Path, Value: defect.Value, Problem: defect.Problem, Suggestion: defect.Suggestion}
		if len(defect.Expected) > 0 {
			var expected any
			if json.Unmarshal(defect.Expected, &expected) == nil {
				view.Expected = expected
			}
		}
		defects[i] = view
	}
	status := session.status
	if session.state.Reason != "" {
		reason := session.state.Reason
		status = &reason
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
func repairOnce(ctx context.Context, terminal Terminal, state types.RepairState, file string, status *string) (*types.RepairState, error) {
	session := &repairSession{state: state, status: status}
	clearScreen(terminal)
	cancelled, err := runPrompt(ctx, terminal, func() string {
		columns, rows := terminalSize(terminal)
		return settings.RepairFrame(repairScreenOf(session, file), columns, rows)
	}, func(key Key) promptAction {
		if key.Name == "return" {
			return promptSubmit
		}
		session.status = nil
		if key.Name == "up" || key.Name == "down" {
			session.state = settings.RepairReducer(session.state, types.RepairAction{Type: types.RepairActionMove, Direction: types.MoveDirection(key.Name)})
			return promptContinue
		}
		if choice, ok := repairKeys[strings.ToLower(key.Char)]; ok {
			session.state = settings.RepairReducer(session.state, types.RepairAction{Type: types.RepairActionChoose, Choice: choice})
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

// RepairSettingsFile brings settings.json to a state the schema accepts, or reports that the person
// chose to leave it as it is.
//
// This runs BEFORE the editor because the editor cannot exist without a file it can load, and
// refusing to open is what left a person with a diagnosis and no tool. Nothing is written until
// they save, and a defect they leave alone survives untouched: a key one letter off a real one
// holds a value they typed, and orch is not entitled to decide it was junk.
func RepairSettingsFile(ctx context.Context, layers SettingsLayers, terminal Terminal) (bool, error) {
	manager := layers.Global
	file := string(manager.File())
	var status *string
	for {
		defects := settings.SettingsDefectsIn(manager.Text())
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
		repairs := settings.PlannedRepairs(*chosen)
		if len(repairs) == 0 {
			message := "nothing chosen yet - r/s/d picks a fix for the focused key, esc leaves the file untouched"
			status = &message
			continue
		}
		if err := layers.Save(ctx, func() error { return settings.ApplySettingsRepairs(ctx, manager, repairs) }); err != nil {
			message := util.ErrorMessage(err)
			status = &message
			continue
		}
		noun := "repairs"
		if len(repairs) == 1 {
			noun = "repair"
		}
		message := fmt.Sprintf("applied %d %s", len(repairs), noun)
		status = &message
	}
}
