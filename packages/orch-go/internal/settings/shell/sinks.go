package shell

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	settingsroot "github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// SinksKind is the settings kind for the sink picker.
type SinksKind = types.SettingKind

// SinkPick is which sinks are on, what each carrying sink holds, which states each fires on, and where the cursor is.
// Checked order is the order the sinks are recorded in. A sink absent from States fires on the kind's default states.
type SinkPick struct {
	Checked []string
	Values  map[string]string
	States  map[string][]string
	Cursor  int
}

// PickOutcome is one pass of the sink picker: save, cancel, edit a value, or edit its states.
type PickOutcome struct {
	Done string
	ID   string
}

func initialPick(kind SinksKind, draft any) SinkPick {
	pick := SinkPick{Checked: []string{}, Values: map[string]string{}, States: map[string][]string{}, Cursor: 0}
	entries, ok := draft.([]any)
	if !ok {
		return pick
	}
	for _, entry := range entries {
		if !util.IsRecord(entry) {
			continue
		}
		row := entry.(map[string]any)
		id, ok := row["id"].(string)
		if !ok || !contains(kind.Choices, id) {
			continue
		}
		pick.Checked = append(pick.Checked, id)
		field, exists := kind.Fields[id]
		carried, hasCarried := row[field.Name]
		if exists && hasCarried {
			pick.Values[id] = settingsroot.DisplayValue(carried)
		}
		if on, exists := row["on"].([]any); exists {
			states := make([]string, 0, len(on))
			for _, state := range on {
				if value, ok := state.(string); ok {
					states = append(states, value)
				}
			}
			pick.States[id] = states
		}
	}
	return pick
}

func firesOn(kind SinksKind, pick SinkPick, id string) []string {
	if states, ok := pick.States[id]; ok {
		return states
	}
	return kind.DefaultStates
}

func carriedValue(pick SinkPick, id string) string {
	return js.Trim(pick.Values[id])
}

func checkSink(pick *SinkPick, id string) {
	if !contains(pick.Checked, id) {
		pick.Checked = append(pick.Checked, id)
	}
}

func uncheckSink(pick *SinkPick, id string) {
	checked := make([]string, 0, len(pick.Checked))
	for _, value := range pick.Checked {
		if value != id {
			checked = append(checked, value)
		}
	}
	pick.Checked = checked
}

// Toggling keeps the value, so turning a sink off and on does not retype its command.
func toggleSink(pick *SinkPick, id string) {
	if contains(pick.Checked, id) {
		uncheckSink(pick, id)
	} else {
		checkSink(pick, id)
	}
}

// PickedSinks returns the picked sinks as the entries settings.json holds.
func pickedSinks(kind SinksKind, pick SinkPick) []map[string]any {
	picked := make([]map[string]any, 0, len(pick.Checked))
	for _, id := range pick.Checked {
		entry := map[string]any{"id": id}
		if field, ok := kind.Fields[id]; ok {
			entry[field.Name] = carriedValue(pick, id)
		}
		if _, ok := pick.States[id]; ok {
			states := append([]string(nil), firesOn(kind, pick, id)...)
			entry["on"] = states
		}
		picked = append(picked, entry)
	}
	return picked
}

// SinkNotes returns what each sink carries and when it fires, shown beside its checkbox.
func sinkNotes(kind SinksKind, pick SinkPick) map[string]string {
	notes := make(map[string]string, len(kind.Choices))
	for _, id := range kind.Choices {
		field, exists := kind.Fields[id]
		carried := ""
		if exists {
			carried = carriedValue(pick, id)
			if carried == "" {
				carried = fmt.Sprintf("(no %s yet - press e)", field.Name)
			}
		}
		spacing := ""
		if carried != "" {
			spacing = "  "
		}
		notes[id] = carried + spacing + "on " + strings.Join(firesOn(kind, pick, id), ",")
	}
	return notes
}

func pickSinks(ctx context.Context, session *Session, kind SinksKind, pick *SinkPick) (PickOutcome, error) {
	clearScreen(session.Terminal)
	outcome := PickOutcome{Done: "save"}
	drawer := &frameDrawer{session: session, keybar: settingsroot.SinksKeybar}
	cancelled, err := runPrompt(ctx, session.Terminal, func() string {
		return drawer.frame(settingsroot.MultiOverlay(kind.Choices, pick.Cursor, pick.Checked, sinkNotes(kind, *pick)))
	}, func(key Key) promptAction {
		if key.Name == "return" {
			return promptSubmit
		}
		session.Status = nil
		if key.Name == "up" || key.Name == "down" {
			step := -1
			if key.Name == "down" {
				step = 1
			}
			pick.Cursor = max(0, min(len(kind.Choices)-1, pick.Cursor+step))
			return promptContinue
		}
		if pick.Cursor < 0 || pick.Cursor >= len(kind.Choices) {
			return promptContinue
		}
		id := kind.Choices[pick.Cursor]
		if key.Char == " " || key.Name == "space" {
			toggleSink(pick, id)
			return promptContinue
		}
		letter := strings.ToLower(key.Char)
		if letter == "e" || letter == "w" {
			outcome = PickOutcome{Done: "edit", ID: id}
			if letter == "w" {
				outcome.Done = "when"
			}
			return promptSubmit
		}
		return promptContinue
	})
	if err != nil {
		return PickOutcome{}, err
	}
	if drawer.err != nil {
		return PickOutcome{}, drawer.err
	}
	if cancelled {
		return PickOutcome{Done: "cancel"}, nil
	}
	return outcome, nil
}

// EditSinkValue asks for one sink's value and records it, checking the sink. False when the ask was cancelled.
func editSinkValue(ctx context.Context, session *Session, kind SinksKind, pick *SinkPick, id string) (bool, error) {
	field, exists := kind.Fields[id]
	if !exists {
		session.Status = stringPointer(fmt.Sprintf("%s carries no value - space turns it on", id))
		return true, nil
	}
	label := id
	if field.Name != id {
		label += " " + field.Name
	}
	value, err := AskValue(ctx, session, label, pick.Values[id], field.Suggestion, nil)
	if err != nil {
		return false, err
	}
	if value == nil {
		return false, nil
	}
	pick.Values[id] = *value
	checkSink(pick, id)
	return true, nil
}

// EditSinkStates chooses which states one sink fires on, checking the sink. A sink that fires on nothing is refused.
func editSinkStates(ctx context.Context, session *Session, kind SinksKind, pick *SinkPick, id string) error {
	chosen, err := AskMulti(ctx, session, kind.States, firesOn(kind, *pick, id))
	if err != nil {
		return err
	}
	if chosen == nil {
		return nil
	}
	if len(chosen) == 0 {
		session.Status = stringPointer(fmt.Sprintf("%s must fire on at least one state", id))
		return nil
	}
	pick.States[id] = chosen
	checkSink(pick, id)
	return nil
}

// FillCheckedSinks asks for every checked sink still missing its value. A sink left unanswered is unchecked.
func fillCheckedSinks(ctx context.Context, session *Session, kind SinksKind, pick *SinkPick) (bool, error) {
	missing := make([]string, 0)
	for _, id := range pick.Checked {
		if _, exists := kind.Fields[id]; exists && carriedValue(*pick, id) == "" {
			missing = append(missing, id)
		}
	}
	complete := true
	for _, id := range missing {
		filled, err := editSinkValue(ctx, session, kind, pick, id)
		if err != nil {
			return false, err
		}
		if filled {
			continue
		}
		uncheckSink(pick, id)
		field := kind.Fields[id]
		session.Status = stringPointer(fmt.Sprintf("%s left off - it needs a %s", id, field.Name))
		complete = false
	}
	return complete, nil
}

// EditSinks checks the sinks to deliver through, sets what each one carries, and chooses when each fires.
// Nothing is written until enter; a nested value prompt ends the current raw-mode prompt.
func EditSinks(ctx context.Context, session *Session, editing types.EditingState, kind SinksKind) error {
	pick := initialPick(kind, editing.Draft)
	for {
		outcome, err := pickSinks(ctx, session, kind, &pick)
		if err != nil {
			return err
		}
		switch outcome.Done {
		case "cancel":
			CancelEdit(session, editing, nil)
			return nil
		case "edit":
			if _, err := editSinkValue(ctx, session, kind, &pick, outcome.ID); err != nil {
				return err
			}
			continue
		case "when":
			if err := editSinkStates(ctx, session, kind, &pick, outcome.ID); err != nil {
				return err
			}
			continue
		default:
			complete, err := fillCheckedSinks(ctx, session, kind, &pick)
			if err != nil {
				return err
			}
			if !complete {
				continue
			}
			picked := pickedSinks(kind, pick)
			entries := make([]any, len(picked))
			for i, entry := range picked {
				entries[i] = entry
			}
			return CommitAndFlush(ctx, session, editing, entries)
		}
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
