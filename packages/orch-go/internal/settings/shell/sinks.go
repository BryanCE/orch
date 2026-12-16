package shell

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	settingsroot "github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// sinksKind is the settings kind for the sink picker.
type sinksKind = types.SettingKind

// sinkPick is which sinks are on, what each carrying sink holds, which states each fires on, and where the cursor is.
// Checked order is the order the sinks are recorded in. A sink absent from States fires on the kind's default states.
type sinkPick struct {
	Checked []types.NotifySinkId
	Values  map[types.NotifySinkId]string
	States  map[types.NotifySinkId][]string
	Cursor  int
}

// pickOutcome is one pass of the sink picker: save, cancel, edit a value, or edit its states.
type pickOutcome struct {
	done string
	ID   types.NotifySinkId
}

func initialPick(kind sinksKind, draft types.SettingValue) sinkPick {
	pick := sinkPick{Checked: []types.NotifySinkId{}, Values: map[types.NotifySinkId]string{}, States: map[types.NotifySinkId][]string{}, Cursor: 0}
	var entries []*schema.Value
	switch held := draft.(type) {
	case types.SinksValue:
		if held.Tree.Kind == schema.Array {
			entries = held.Tree.Items
		}
	case types.UnsetValue, types.BooleanValue, types.NumberValue, types.ChoiceValue, types.MultiValue, types.TextValue, types.PromptValue, types.SignerValue, types.ModelsValue, types.CompactionValue, types.LineupValue, types.ListValue:
	}
	for _, row := range entries {
		name := row.Get("id")
		if name == nil || name.Kind != schema.String || !slices.Contains(kind.Choices, name.Str) {
			continue
		}
		id := types.NotifySinkId(name.Str)
		pick.Checked = append(pick.Checked, id)
		field, exists := kind.Fields[string(id)]
		if carried := row.Get(field.Name); exists && carried != nil {
			pick.Values[id] = settingsroot.DisplayTree(carried)
		}
		if on := row.Get("on"); on != nil && on.Kind == schema.Array {
			pick.States[id] = stringItems(on)
		}
	}
	return pick
}

// stringItems are the text items of an array, skipping any other kind.
func stringItems(array *schema.Value) []string {
	texts := make([]string, 0, len(array.Items))
	for _, item := range array.Items {
		if item.Kind == schema.String {
			texts = append(texts, item.Str)
		}
	}
	return texts
}

func firesOn(kind sinksKind, pick sinkPick, id types.NotifySinkId) []string {
	if states, ok := pick.States[id]; ok {
		return states
	}
	return kind.DefaultStates
}

func carriedValue(pick sinkPick, id types.NotifySinkId) string {
	return js.Trim(pick.Values[id])
}

func checkSink(pick *sinkPick, id types.NotifySinkId) {
	if !contains(pick.Checked, id) {
		pick.Checked = append(pick.Checked, id)
	}
}

func uncheckSink(pick *sinkPick, id types.NotifySinkId) {
	checked := make([]types.NotifySinkId, 0, len(pick.Checked))
	for _, value := range pick.Checked {
		if value != id {
			checked = append(checked, value)
		}
	}
	pick.Checked = checked
}

// Toggling keeps the value, so turning a sink off and on does not retype its command.
func toggleSink(pick *sinkPick, id types.NotifySinkId) {
	if contains(pick.Checked, id) {
		uncheckSink(pick, id)
	} else {
		checkSink(pick, id)
	}
}

// PickedSinks returns the picked sinks as the entries settings.json holds.
func pickedSinks(kind sinksKind, pick sinkPick) types.SinksValue {
	picked := &schema.Value{Kind: schema.Array}
	for _, id := range pick.Checked {
		entry := &schema.Value{Kind: schema.Object}
		entry.Set("id", &schema.Value{Kind: schema.String, Str: string(id)})
		if field, ok := kind.Fields[string(id)]; ok {
			entry.Set(field.Name, &schema.Value{Kind: schema.String, Str: carriedValue(pick, id)})
		}
		if _, ok := pick.States[id]; ok {
			entry.Set("on", types.TextListValue(firesOn(kind, pick, id)).Tree)
		}
		picked.Items = append(picked.Items, entry)
	}
	return types.SinksValue{Tree: picked}
}

// SinkNotes returns what each sink carries and when it fires, shown beside its checkbox.
func sinkNotes(kind sinksKind, pick sinkPick) map[string]string {
	notes := make(map[string]string, len(kind.Choices))
	for _, choice := range kind.Choices {
		id := types.NotifySinkId(choice)
		field, exists := kind.Fields[string(id)]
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
		notes[string(id)] = carried + spacing + "on " + strings.Join(firesOn(kind, pick, id), ",")
	}
	return notes
}

// sinkKey applies one key to the sink pick: move, toggle, or choose a sink to edit its value or its
// states, which sets outcome and submits.
func sinkKey(kind sinksKind, pick *sinkPick, key keyPress, outcome *pickOutcome) promptAction {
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
	id := types.NotifySinkId(kind.Choices[pick.Cursor])
	if key.Char == " " || key.Name == "space" {
		toggleSink(pick, id)
		return promptContinue
	}
	switch strings.ToLower(key.Char) {
	case "e":
		*outcome = pickOutcome{done: "edit", ID: id}
		return promptSubmit
	case "w":
		*outcome = pickOutcome{done: "when", ID: id}
		return promptSubmit
	}
	return promptContinue
}

func pickSinks(ctx context.Context, session *session, kind sinksKind, pick *sinkPick) (pickOutcome, error) {
	clearScreen(session.Terminal)
	outcome := pickOutcome{done: "save"}
	drawer := &frameDrawer{session: session, keybar: settingsroot.SinksKeybar}
	checked := make([]string, len(pick.Checked))
	for i, id := range pick.Checked {
		checked[i] = string(id)
	}
	cancelled, err := runObservedPrompt(ctx, session.Terminal, func() string {
		return drawer.frame(settingsroot.MultiOverlay(kind.Choices, pick.Cursor, checked, sinkNotes(kind, *pick)))
	}, tui.IgnoreKey, func(key keyPress) promptAction {
		if key.Name == "return" {
			return promptSubmit
		}
		session.Status = orchd.Optional[string]{}
		return sinkKey(kind, pick, key, &outcome)
	})
	if err != nil {
		return pickOutcome{}, err
	}
	if drawer.err != nil {
		return pickOutcome{}, drawer.err
	}
	if cancelled {
		return pickOutcome{done: "cancel"}, nil
	}
	return outcome, nil
}

// EditSinkValue asks for one sink's value and records it, checking the sink. False when the ask was cancelled.
func editSinkValue(ctx context.Context, session *session, kind sinksKind, pick *sinkPick, id types.NotifySinkId) (bool, error) {
	field, exists := kind.Fields[string(id)]
	if !exists {
		session.Status = orchd.Some(fmt.Sprintf("%s carries no value - space turns it on", id))
		return true, nil
	}
	label := string(id)
	if field.Name != string(id) {
		label += " " + field.Name
	}
	value, err := askValue(ctx, session, label, pick.Values[id], field.Suggestion, blankRefusal(label))
	if err != nil {
		return false, err
	}
	if !value.Set {
		return false, nil
	}
	pick.Values[id] = value.Value
	checkSink(pick, id)
	return true, nil
}

// EditSinkStates chooses which states one sink fires on, checking the sink. A sink that fires on nothing is refused.
func editSinkStates(ctx context.Context, session *session, kind sinksKind, pick *sinkPick, id types.NotifySinkId) error {
	chosen, err := askMulti(ctx, session, kind.States, firesOn(kind, *pick, id))
	if err != nil {
		return err
	}
	if chosen == nil {
		return nil
	}
	if len(chosen) == 0 {
		session.Status = orchd.Some(fmt.Sprintf("%s must fire on at least one state", id))
		return nil
	}
	pick.States[id] = chosen
	checkSink(pick, id)
	return nil
}

// FillCheckedSinks asks for every checked sink still missing its value. A sink left unanswered is unchecked.
func fillCheckedSinks(ctx context.Context, session *session, kind sinksKind, pick *sinkPick) (bool, error) {
	missing := make([]types.NotifySinkId, 0)
	for _, id := range pick.Checked {
		if _, exists := kind.Fields[string(id)]; exists && carriedValue(*pick, id) == "" {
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
		field := kind.Fields[string(id)]
		session.Status = orchd.Some(fmt.Sprintf("%s left off - it needs a %s", id, field.Name))
		complete = false
	}
	return complete, nil
}

// editSinks checks the sinks to deliver through, sets what each one carries, and chooses when each fires.
// Nothing is written until enter; a nested value prompt ends the current raw-mode prompt.
func editSinks(ctx context.Context, session *session, editing types.EditingState, kind sinksKind) error {
	pick := initialPick(kind, editing.Draft)
	for {
		outcome, err := pickSinks(ctx, session, kind, &pick)
		if err != nil {
			return err
		}
		switch outcome.done {
		case "cancel":
			cancelEdit(session, editing, orchd.Optional[string]{})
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
			return commitAndFlush(ctx, session, editing, pickedSinks(kind, pick))
		}
	}
}

func contains(values []types.NotifySinkId, target types.NotifySinkId) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
