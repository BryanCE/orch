package shell

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type browseOutcome string

const (
	browseOpen  browseOutcome = "open"
	browseAgain browseOutcome = "again"
	browseQuit  browseOutcome = "quit"
	searchRune                = "/"
	agentRune                 = "a"
)

type keyInfo struct {
	Name string
	Ctrl bool
	Meta bool
}

// isPrintable reports whether char is one printable, non-modified character.
func isPrintable(char *string, info keyInfo) bool {
	return char != nil && len(utf16.Encode([]rune(*char))) == 1 && *char >= " " && !info.Ctrl && !info.Meta
}

// moveFocus moves focus one row in the requested direction.
func moveFocus(session *Session, direction types.MoveDirection) {
	session.State = StepFocus(session.State, session.Filter, direction)
}

// keyOf is the character a key types, when it types one, and the key's name and modifiers as a prompt reports them.
func keyOf(key Key) (*string, keyInfo) {
	info := keyInfo{Name: key.Name}
	if name, modified := strings.CutPrefix(key.Name, "ctrl+"); modified {
		info = keyInfo{Name: name, Ctrl: true}
	}
	if key.Char == "" || info.Ctrl {
		return nil, info
	}
	char := key.Char
	return &char, info
}

// clearFilter clears the search filter and refocuses the visible rows.
func clearFilter(session *Session) {
	session.Filter = ""
	session.Searching = false
	session.FilterKeySpent = true
	RefocusVisible(session)
}

// searchKey handles a key while searching: Enter keeps matches, Escape clears them, everything else types.
func searchKey(session *Session, char *string, info keyInfo) {
	switch info.Name {
	case "return":
		session.Searching = false
		session.FilterKeySpent = true
		return
	case "escape":
		clearFilter(session)
		return
	case "up", "down":
		moveFocus(session, types.MoveDirection(info.Name))
		return
	case "backspace":
		units := utf16.Encode([]rune(session.Filter))
		if len(units) > 0 {
			session.Filter = string(utf16.Decode(units[:len(units)-1]))
		}
		RefocusVisible(session)
		return
	}
	if isPrintable(char, info) {
		session.Filter += *char
		RefocusVisible(session)
	}
}

// browseKey handles a key while browsing: move, open search, reset, or leave. Enter falls through to prompt submit.
func browseKey(session *Session, char *string, info keyInfo) {
	switch info.Name {
	case "return":
		return
	case "escape":
		if session.Filter == "" {
			session.Quit = true
		} else {
			clearFilter(session)
		}
		return
	case "up", "down":
		moveFocus(session, types.MoveDirection(info.Name))
		return
	case "d":
		if info.Ctrl {
			session.Queued = queuedWrite(QueuedWriteReset)
		}
		return
	}
	if char == nil {
		return
	}
	if *char == agentRune {
		session.Queued = queuedWrite(QueuedWriteAgent)
		return
	}
	if *char == searchRune {
		session.Searching = true
	}
}

// BrowseOnce runs one browsing prompt: navigate, search, reset — until Enter opens or Escape/ctrl+c leaves.
func BrowseOnce(ctx context.Context, session *Session) (string, error) {
	clearScreen()
	drawer := &frameDrawer{session: session}
	cancelled, err := runObservedPrompt(ctx, func() string {
		drawer.keybar = settings.BrowseKeybar
		if session.Searching {
			drawer.keybar = settings.SearchKeybar
		}
		return drawer.frame(nil)
	}, func(key Key) {
		char, info := keyOf(key)
		if info.Name != "return" {
			session.Status = nil
		}
		if key.Name == "ctrl+c" {
			session.Quit = true
			return
		}
		if session.Searching {
			searchKey(session, char, info)
		} else {
			browseKey(session, char, info)
		}
	}, func(key Key) promptAction {
		if key.Name == "return" || session.Queued != nil {
			return promptSubmit
		}
		return promptContinue
	})
	if err != nil {
		return "", err
	}
	if drawer.err != nil {
		return "", drawer.err
	}
	if session.Quit {
		return string(browseQuit), nil
	}
	if session.Queued != nil {
		queued := *session.Queued
		session.Queued = nil
		if queued == QueuedWriteReset {
			if err := ResetFocused(ctx, session); err != nil {
				return "", err
			}
		} else if err := ToggleAgentWritable(ctx, session); err != nil {
			return "", err
		}
		return string(browseAgain), nil
	}
	if session.FilterKeySpent {
		session.FilterKeySpent = false
		return string(browseAgain), nil
	}
	if cancelled {
		return string(browseQuit), nil
	}
	if containsIndex(visibleSettingsIndices(session.State.Settings, session.Filter), session.State.FocusedIndex) {
		return string(browseOpen), nil
	}
	session.Status = stringPointer(fmt.Sprintf("no settings match %q", session.Filter))
	return string(browseAgain), nil
}

func containsIndex(indices []int64, wanted int64) bool {
	for _, index := range indices {
		if index == wanted {
			return true
		}
	}
	return false
}

func visibleSettingsIndices(entries []types.EditorSetting, filter string) []int64 {
	views := make([]settings.ViewEntry, len(entries))
	for i, entry := range entries {
		views[i] = settings.ViewEntry{
			Spec: settings.ViewSpec{
				Key: entry.Spec.Key, Group: entry.Spec.Group, Help: entry.Spec.Help,
				Type: entry.Spec.Type, Write: entry.Spec.Write != nil,
			},
			Value:         entry.Value,
			Source:        settings.ViewSource{Kind: entry.Source.Kind, Overrides: entry.Source.Overrides},
			AgentWritable: entry.AgentWritable,
		}
	}
	indices := settings.VisibleEntryIndices(views, filter)
	result := make([]int64, len(indices))
	for i, index := range indices {
		result[i] = int64(index)
	}
	return result
}

func stringPointer(value string) *string { return &value }

func queuedWrite(write QueuedWrite) *QueuedWrite { return &write }

func editChoice(ctx context.Context, session *Session, editing types.EditingState, choices []string) error {
	var current *string
	if value, ok := editing.Draft.(string); ok {
		current = &value
	}
	picked, err := AskChoice(ctx, session, choices, current, nil)
	if err != nil {
		return err
	}
	if picked == nil {
		return CommitPick(ctx, session, editing, nil)
	}
	return CommitPick(ctx, session, editing, *picked)
}

func editMulti(ctx context.Context, session *Session, editing types.EditingState, choices []string) error {
	current := []string{}
	if values, ok := editing.Draft.([]any); ok {
		for _, value := range values {
			if text, ok := value.(string); ok {
				current = append(current, text)
			}
		}
	}
	picked, err := AskMulti(ctx, session, choices, current)
	if err != nil {
		return err
	}
	if picked == nil {
		return CommitPick(ctx, session, editing, nil)
	}
	values := make([]any, len(picked))
	for i, choice := range picked {
		values[i] = choice
	}
	return CommitPick(ctx, session, editing, values)
}

func editText(ctx context.Context, session *Session, editing types.EditingState) error {
	spec := editing.Focused.Spec
	initial := ""
	if editing.Draft != nil {
		initial = settings.DisplayValue(editing.Draft)
	}
	answer, err := AskValue(ctx, session, spec.Key, initial, nil, func(value string) *string {
		parsed := settings.ParseSettingValue(spec, value)
		if parsed.Ok {
			return nil
		}
		return stringPointer(parsed.Reason)
	})
	if err != nil {
		return err
	}
	if answer == nil {
		CancelEdit(session, editing, nil)
		return nil
	}
	parsed := settings.ParseSettingValue(spec, *answer)
	if !parsed.Ok {
		CancelEdit(session, editing, stringPointer(spec.Key+": "+parsed.Reason))
		return nil
	}
	return CommitAndFlush(ctx, session, editing, parsed.Value)
}

// openFocused opens the focused row on the value this editor's file gives it, or says why it does not open.
func openFocused(session *Session) *types.EditingState {
	state := types.EditorState{
		Mode: session.State.Mode, Settings: session.State.Settings,
		FocusedIndex: session.State.FocusedIndex, PendingWrites: session.State.PendingWrites,
	}
	reduced := settings.EditorReducer(state, types.EditorAction{Type: "open"})
	if reduced.Mode == "browsing" {
		session.Status = reduced.Reason
		session.State = AsBrowsing(reduced)
		return nil
	}
	if reduced.Focused == nil {
		return nil
	}
	refusal := LocalRefusal(session, reduced.Focused.Spec)
	if refusal == nil {
		current, err := EditTarget(session).Current()
		if err != nil {
			editing := editingState(reduced)
			CancelEdit(session, editing, stringPointer(err.Error()))
			return nil
		}
		focused := *reduced.Focused
		return &types.EditingState{
			Mode: reduced.Mode, Settings: reduced.Settings, FocusedIndex: reduced.FocusedIndex,
			Focused: focused, Draft: focused.Spec.Read(current), PendingWrites: reduced.PendingWrites,
		}
	}
	CancelEdit(session, editingState(reduced), refusal)
	return nil
}

func editingState(state types.EditorState) types.EditingState {
	focused := types.EditorSetting{}
	if state.Focused != nil {
		focused = *state.Focused
	}
	return types.EditingState{
		Mode: state.Mode, Settings: state.Settings, FocusedIndex: state.FocusedIndex,
		Focused: focused, Draft: state.Draft, PendingWrites: state.PendingWrites, Reason: state.Reason,
	}
}

func editShaped(ctx context.Context, session *Session, offers composition.HarnessOffers, opened types.EditingState, kind types.SettingKind) error {
	switch kind.Kind {
	case types.SettingKindSinks:
		return EditSinks(ctx, session, opened, kind)
	case types.SettingKindModels:
		return EditModels(ctx, session, offers, opened)
	case types.SettingKindCompaction:
		return EditCompaction(ctx, session, offers, opened)
	case types.SettingKindLineup:
		return EditLineup(ctx, session, offers, opened)
	case types.SettingKindPrompt:
		return EditPrompt(ctx, session)
	case types.SettingKindSigner:
		return EditSigner(ctx, session)
	default:
		return fmt.Errorf("unknown shaped setting kind %q", kind.Kind)
	}
}

// EditFocused opens the focused setting and runs the edit interaction its declared kind calls for.
func EditFocused(ctx context.Context, session *Session, offers composition.HarnessOffers) error {
	opened := openFocused(session)
	if opened == nil {
		return nil
	}
	kind := opened.Focused.Spec.Type
	switch kind.Kind {
	case types.SettingKindBoolean:
		value, isTrue := opened.Draft.(bool)
		return CommitAndFlush(ctx, session, *opened, !(isTrue && value))
	case types.SettingKindChoice:
		return editChoice(ctx, session, *opened, kind.Choices)
	case types.SettingKindMulti:
		return editMulti(ctx, session, *opened, kind.Choices)
	case types.SettingKindNumber, types.SettingKindText, types.SettingKindList:
		return editText(ctx, session, *opened)
	default:
		return editShaped(ctx, session, offers, *opened, kind)
	}
}
