package shell

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
func moveFocus(session *session, direction types.MoveDirection) {
	session.State = stepFocus(session.State, session.Filter, direction)
}

// keyOf is the character a key types, when it types one, and the key's name and modifiers as a prompt reports them.
func keyOf(key keyPress) (*string, keyInfo) {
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
func clearFilter(session *session) {
	session.Filter = ""
	session.Searching = false
	session.filterKeySpent = true
	refocusVisible(session)
}

// searchKey handles a key while searching: Enter keeps matches, Escape clears them, everything else types.
func searchKey(session *session, char *string, info keyInfo) {
	switch info.Name {
	case "return":
		session.Searching = false
		session.filterKeySpent = true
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
		refocusVisible(session)
		return
	}
	if isPrintable(char, info) {
		session.Filter += *char
		refocusVisible(session)
	}
}

// browseKey handles a key while browsing: move, open search, reset, or leave. Enter falls through to prompt submit.
func browseKey(session *session, char *string, info keyInfo) {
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
			session.queued = orchd.Some(queuedWriteReset)
		}
		return
	}
	if char == nil {
		return
	}
	if *char == agentRune {
		session.queued = orchd.Some(queuedWriteAgent)
		return
	}
	if *char == searchRune {
		session.Searching = true
	}
}

// browsingKey applies one key while browsing: ctrl+c quits, and the rest searches or browses.
func browsingKey(session *session, key keyPress) {
	char, info := keyOf(key)
	if info.Name != "return" {
		session.Status = orchd.Optional[string]{}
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
}

// runQueuedWrite takes the queued write off the session and makes it: a reset of the focused
// setting, or a toggle of whether agents may write it.
func runQueuedWrite(ctx context.Context, session *session) error {
	queued := session.queued.Value
	session.queued = orchd.Optional[queuedWrite]{}
	if queued == queuedWriteReset {
		return resetFocused(ctx, session)
	}
	return toggleAgentWritable(ctx, session)
}

// browseOnce runs one browsing prompt: navigate, search, reset — until Enter opens or Escape/ctrl+c leaves.
func browseOnce(ctx context.Context, session *session) (string, error) {
	clearScreen(session.Terminal)
	drawer := &frameDrawer{session: session}
	cancelled, err := runObservedPrompt(ctx, session.Terminal, func() string {
		drawer.keybar = settings.BrowseKeybar
		if session.Searching {
			drawer.keybar = settings.SearchKeybar
		}
		return drawer.frame(nil)
	}, func(key keyPress) { browsingKey(session, key) }, func(key keyPress) promptAction {
		if key.Name == "return" || session.queued.Set {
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
	if session.queued.Set {
		if err := runQueuedWrite(ctx, session); err != nil {
			return "", err
		}
		return string(browseAgain), nil
	}
	if session.filterKeySpent {
		session.filterKeySpent = false
		return string(browseAgain), nil
	}
	if cancelled {
		return string(browseQuit), nil
	}
	if containsIndex(visibleSettingsIndices(session.State.Settings, session.Filter), session.State.FocusedIndex) {
		return string(browseOpen), nil
	}
	session.Status = orchd.Some(fmt.Sprintf("no settings match %q", session.Filter))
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
	indices := settings.VisibleEntryIndices(viewEntries(entries), filter)
	result := make([]int64, len(indices))
	for i, index := range indices {
		result[i] = int64(index)
	}
	return result
}

// pickedChoice is the choice a pick made, or no value when it was cancelled.
func pickedChoice(picked *string) types.SettingValue {
	if picked == nil {
		return types.UnsetValue{}
	}
	return types.ChoiceValue(*picked)
}

// pickedChoices is the choices a pick made, or no value when it was cancelled.
func pickedChoices(picked []string) types.SettingValue {
	if picked == nil {
		return types.UnsetValue{}
	}
	return types.MultiValue(picked)
}

func editChoice(ctx context.Context, session *session, editing types.EditingState, choices []string) error {
	var current *string
	switch draft := editing.Draft.(type) {
	case types.ChoiceValue:
		text := string(draft)
		current = &text
	case types.UnsetValue, types.BooleanValue, types.NumberValue, types.MultiValue, types.TextValue, types.PromptValue, types.SignerValue, types.SinksValue, types.ModelsValue, types.CompactionValue, types.LineupValue, types.ListValue:
	}
	picked, err := askChoice(ctx, session, choices, current, nil)
	if err != nil {
		return err
	}
	return commitPick(ctx, session, editing, pickedChoice(picked))
}

func editMulti(ctx context.Context, session *session, editing types.EditingState, choices []string) error {
	current := []string{}
	switch draft := editing.Draft.(type) {
	case types.MultiValue:
		current = append(current, draft...)
	case types.UnsetValue, types.BooleanValue, types.NumberValue, types.ChoiceValue, types.TextValue, types.PromptValue, types.SignerValue, types.SinksValue, types.ModelsValue, types.CompactionValue, types.LineupValue, types.ListValue:
	}
	picked, err := askMulti(ctx, session, choices, current)
	if err != nil {
		return err
	}
	return commitPick(ctx, session, editing, pickedChoices(picked))
}

func editText(ctx context.Context, session *session, editing types.EditingState) error {
	spec := editing.Focused.Spec
	initial := ""
	switch editing.Draft.(type) {
	case types.UnsetValue:
	case types.BooleanValue, types.NumberValue, types.ChoiceValue, types.MultiValue, types.TextValue, types.PromptValue, types.SignerValue, types.SinksValue, types.ModelsValue, types.CompactionValue, types.LineupValue, types.ListValue:
		initial = settings.DisplaySetting(editing.Draft, spec.Type)
	}
	answer, err := askValue(ctx, session, spec.Key, initial, orchd.Optional[string]{}, func(value string) orchd.Optional[string] {
		parsed := settings.ParseSettingValue(spec, value)
		if parsed.Ok {
			return orchd.Optional[string]{}
		}
		return orchd.Some(parsed.Reason)
	})
	if err != nil {
		return err
	}
	if !answer.Set {
		cancelEdit(session, editing, orchd.Optional[string]{})
		return nil
	}
	parsed := settings.ParseSettingValue(spec, answer.Value)
	if !parsed.Ok {
		cancelEdit(session, editing, orchd.Some(spec.Key+": "+parsed.Reason))
		return nil
	}
	return commitAndFlush(ctx, session, editing, parsed.Value)
}

// openFocused opens the focused row on the value this editor's file gives it, or says why it does not open.
func openFocused(session *session) *types.EditingState {
	state := types.EditorState{
		Mode: session.State.Mode, Settings: session.State.Settings,
		FocusedIndex: session.State.FocusedIndex, PendingWrites: session.State.PendingWrites,
	}
	reduced := settings.EditorReducer(state, types.EditorAction{Type: "open"})
	if reduced.Mode == "browsing" {
		session.Status = reduced.Reason
		session.State = asBrowsing(reduced)
		return nil
	}
	if reduced.Focused == nil {
		return nil
	}
	refusal := localRefusal(session, reduced.Focused.Spec)
	if !refusal.Set {
		current, err := session.Edit.Current()
		if err != nil {
			editing := editingState(reduced)
			cancelEdit(session, editing, orchd.Some(err.Error()))
			return nil
		}
		focused := *reduced.Focused
		draft, err := focused.Spec.Read(current)
		if err != nil {
			cancelEdit(session, editingState(reduced), orchd.Some(err.Error()))
			return nil
		}
		return &types.EditingState{
			Mode: reduced.Mode, Settings: reduced.Settings, FocusedIndex: reduced.FocusedIndex,
			Focused: focused, Draft: draft, PendingWrites: reduced.PendingWrites,
		}
	}
	cancelEdit(session, editingState(reduced), refusal)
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

func editShaped(ctx context.Context, session *session, offers composition.HarnessOffers, opened types.EditingState, kind types.SettingKind) error {
	switch kind.Kind {
	case types.SettingKindSinks:
		return editSinks(ctx, session, opened, kind)
	case types.SettingKindModels:
		return editModels(ctx, session, offers, opened)
	case types.SettingKindCompaction:
		return editCompaction(ctx, session, offers, opened)
	case types.SettingKindLineup:
		return editLineup(ctx, session, offers, opened)
	case types.SettingKindPrompt:
		return editPrompt(ctx, session)
	case types.SettingKindSigner:
		return editSigner(ctx, session)
	case types.SettingKindBoolean, types.SettingKindNumber, types.SettingKindChoice, types.SettingKindMulti, types.SettingKindText, types.SettingKindList:
		return fmt.Errorf("setting kind %q is not shaped", kind.Kind)
	}
	return fmt.Errorf("unknown setting kind %q", kind.Kind)
}

// pickOf is whether a value was picked, since an unset value is a cancelled pick, and the boolean it holds:
// false when it holds none.
func pickOf(value types.SettingValue) (picked bool, boolean types.BooleanValue) {
	switch typed := value.(type) {
	case types.UnsetValue:
		return false, false
	case types.BooleanValue:
		return true, typed
	case types.NumberValue, types.ChoiceValue, types.MultiValue, types.TextValue, types.PromptValue, types.SignerValue, types.SinksValue, types.ModelsValue, types.CompactionValue, types.LineupValue, types.ListValue:
		return true, false
	}
	return true, false
}

// editFocused opens the focused setting and runs the edit interaction its declared kind calls for.
func editFocused(ctx context.Context, session *session, offers composition.HarnessOffers) error {
	opened := openFocused(session)
	if opened == nil {
		return nil
	}
	kind := opened.Focused.Spec.Type
	switch kind.Kind {
	case types.SettingKindBoolean:
		_, checked := pickOf(opened.Draft)
		return commitAndFlush(ctx, session, *opened, !checked)
	case types.SettingKindChoice:
		return editChoice(ctx, session, *opened, kind.Choices)
	case types.SettingKindMulti:
		return editMulti(ctx, session, *opened, kind.Choices)
	case types.SettingKindNumber, types.SettingKindText, types.SettingKindList:
		return editText(ctx, session, *opened)
	case types.SettingKindSinks, types.SettingKindModels, types.SettingKindCompaction, types.SettingKindLineup, types.SettingKindPrompt, types.SettingKindSigner:
		return editShaped(ctx, session, offers, *opened, kind)
	}
	return fmt.Errorf("unknown setting kind %q", kind.Kind)
}
