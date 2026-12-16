package shell

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// rawRoot is a settings file's raw root, read through its manager. A project file that is absent or
// unreadable is empty: fileProblem shows its error, and a write to it is refused. An absent or
// unreadable global file is an error.
func rawRoot(manager types.SettingsManager, absentIsEmpty bool) (*schema.Value, error) {
	root, err := readRoot(manager)
	if err != nil {
		if absentIsEmpty {
			return &schema.Value{Kind: schema.Object}, nil
		}
		return nil, fmt.Errorf("Could not read %s: %s", manager.File(), err.Error())
	}
	return root, nil
}

func readRoot(manager types.SettingsManager) (*schema.Value, error) {
	text, err := manager.Text()
	if err != nil {
		return nil, err
	}
	if !text.Set {
		return nil, errors.New("it is not there")
	}
	root, err := schema.Decode([]byte(text.Value))
	if err != nil {
		return nil, err
	}
	if root.Kind != schema.Object {
		return &schema.Value{Kind: schema.Object}, nil
	}
	return root, nil
}

// holds is whether a settings file's raw root holds key, a dotted path.
func holds(root *schema.Value, key string) bool {
	cursor := root
	for _, step := range strings.Split(key, ".") {
		if cursor = cursor.Get(step); cursor == nil {
			return false
		}
	}
	return true
}

// SettingsLayers are the two files the editor reads and writes: the global file every project
// inherits, and this directory's project file over it. Project is nil in the global file's own
// directory. Signer is the grant signer's row, which orchd holds; nil when orchd did not answer.
type SettingsLayers struct {
	Registry *settings.Registry
	Global   types.SettingsManager
	Project  types.SettingsManager
	Signer   *SignerRow
	// Save makes one write: run it against the files, then have orchd write them. It returns the refusal.
	Save func(ctx context.Context, write func() error) error
	// Prompts lists or changes this editor's level's prompt entries, through orchd.
	Prompts func(ctx context.Context, change orchd.PromptChange) (wire.PromptEntriesResult, error)
}

// shownManager is the manager whose reads give the settings in force here: the project's merge, or
// the global file's.
func shownManager(layers SettingsLayers) types.SettingsManager {
	if layers.Project != nil {
		return layers.Project
	}
	return layers.Global
}

// SaveModeKind is which file every edit writes.
type SaveModeKind string

const (
	SaveModeKindGlobal SaveModeKind = "global"
	SaveModeKindLocal  SaveModeKind = "local"
)

// Valid reports whether the kind is declared.
func (v SaveModeKind) Valid() bool { return v == SaveModeKindGlobal || v == SaveModeKindLocal }

// SaveMode is which file every edit writes: the global file (`orch settings`), or the local file
// (`orch settings --local`).
type SaveMode interface{ Kind() SaveModeKind }

// GlobalSaveMode writes the global file.
type GlobalSaveMode struct{}

// Kind identifies the global save mode.
func (GlobalSaveMode) Kind() SaveModeKind { return SaveModeKindGlobal }

// LocalSaveMode writes the local file Local manages.
type LocalSaveMode struct{ Local types.SettingsManager }

// Kind identifies the local save mode.
func (LocalSaveMode) Kind() SaveModeKind { return SaveModeKindLocal }

// agentSettingsOf is the part of settings the agent-write policy reads.
func agentSettingsOf(current types.OrchSettings) policy.AgentSettingsInput {
	return policy.AgentSettingsInput{Agents: policy.AgentSettings{WritableSettings: current.Agents.WritableSettings}}
}

// loadEntries rebuilds every row from disk: the value in force, the file it comes from, and the
// global value a project value replaces. Both editors show the same rows.
func loadEntries(layers SettingsLayers) ([]types.EditorSetting, error) {
	project := &schema.Value{Kind: schema.Object}
	if layers.Project != nil {
		root, err := rawRoot(layers.Project, true)
		if err != nil {
			return nil, err
		}
		project = root
	}
	global, err := rawRoot(layers.Global, false)
	if err != nil {
		return nil, err
	}
	current, err := shownManager(layers).Current()
	if err != nil {
		return nil, err
	}
	globalSettings, err := layers.Global.Current()
	if err != nil {
		return nil, err
	}
	sourceOf := func(spec types.SettingSpec) (types.RowSource, error) {
		if holds(project, spec.Key) {
			overrides, err := spec.Read(globalSettings)
			return types.RowSource{Kind: "project", Overrides: overrides}, err
		}
		if holds(global, spec.Key) {
			return types.RowSource{Kind: "global"}, nil
		}
		return types.RowSource{Kind: "default"}, nil
	}
	specs := layers.Registry.Specs()
	rows := make([]types.EditorSetting, 0, len(specs))
	for _, spec := range specs {
		value, err := spec.Read(current)
		if err != nil {
			return nil, err
		}
		source, err := sourceOf(spec)
		if err != nil {
			return nil, err
		}
		rows = append(rows, types.EditorSetting{Spec: spec, Value: value, Source: source, AgentWritable: policy.AgentMayWriteSetting(agentSettingsOf(current), spec.Key)})
	}
	if layers.Signer == nil {
		return rows, nil
	}
	return withSignerRow(rows, *layers.Signer), nil
}

// fileProblem is the project file's error when it is there but invalid, or nil. Its rows show the
// global file's values, and a save to it is refused until it is fixed.
func fileProblem(layers SettingsLayers) (orchd.Optional[string], error) {
	project := layers.Project
	if project == nil {
		return orchd.Optional[string]{}, nil
	}
	var scope types.ProjectSettingsScope
	switch held := project.Scope().(type) {
	case types.ProjectSettingsScope:
		scope = held
	case *types.ProjectSettingsScope:
		scope = *held
	case types.GlobalSettingsScope, *types.GlobalSettingsScope, types.ViewSettingsScope, *types.ViewSettingsScope:
		return orchd.Optional[string]{}, nil
	default:
		return orchd.Optional[string]{}, nil
	}
	managed, err := settings.ManagedProjectSettings(layers.Registry, project, scope)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	if managed.State.Kind != "invalid" {
		return orchd.Optional[string]{}, nil
	}
	message := ""
	if managed.State.Message.Set {
		message = managed.State.Message.Value
	}
	return orchd.Some(notify.OneLine(message) + " - fix the file to save to it"), nil
}

// queuedWrite is a write a key asked for while browsing.
type queuedWrite string

const (
	queuedWriteReset queuedWrite = "reset"
	queuedWriteAgent queuedWrite = "agent"
)

// Valid reports whether the write is declared.
func (v queuedWrite) Valid() bool { return v == queuedWriteReset || v == queuedWriteAgent }

// Session is everything one editor run carries between prompts. Key handlers change it mid-render.
type Session struct {
	State  types.BrowsingState
	Filter string
	// Searching is set when `/` opened search: typed characters narrow the list until Enter keeps it
	// or Escape clears it.
	Searching bool
	Status    orchd.Optional[string]
	Quit      bool
	// FilterKeySpent is set when Enter or Escape was spent on the filter, so the submit or cancel it
	// triggered opens nothing and quits nothing.
	FilterKeySpent bool
	// Queued is a write a key asked for while browsing: the browse prompt closes, and the loop runs it.
	Queued orchd.Optional[queuedWrite]
	Layers SettingsLayers
	Save   SaveMode
	// Terminal is the keyboard and the screen the prompts run on.
	Terminal Terminal
}

// openSession is a session over layers: every row as it stands, the first one focused, nothing typed.
func openSession(layers SettingsLayers, save SaveMode, terminal Terminal) (*Session, error) {
	entries, err := loadEntries(layers)
	if err != nil {
		return nil, err
	}
	return &Session{State: settings.CreateEditorState(entries), Layers: layers, Save: save, Terminal: terminal}, nil
}

// editTarget is the file every edit, clear and allow writes, and whose values an edit starts from.
func editTarget(session *Session) types.SettingsManager {
	switch local := session.Save.(type) {
	case LocalSaveMode:
		return local.Local
	default:
		return session.Layers.Global
	}
}

// localRefusal is why the local editor refuses to write spec: a global-only key has no place in a
// local file. Nil when it does not refuse.
func localRefusal(session *Session, spec types.SettingSpec) orchd.Optional[string] {
	if session.Save.Kind() != SaveModeKindLocal || spec.Scope != types.SettingScopeGlobal {
		return orchd.Optional[string]{}
	}
	return orchd.Some(spec.Key + " is global only. Edit it with orch settings, without --local")
}

// toEditorState is a browsing state as the editor's reducer takes it.
func toEditorState(state types.BrowsingState) types.EditorState {
	return types.EditorState{Mode: state.Mode, Settings: state.Settings, FocusedIndex: state.FocusedIndex, PendingWrites: state.PendingWrites, Reason: state.Reason}
}

// asBrowsing is the browsing state an editor state stands for.
func asBrowsing(state types.EditorState) types.BrowsingState {
	if state.Mode == "browsing" {
		return types.BrowsingState{Mode: "browsing", Settings: state.Settings, FocusedIndex: state.FocusedIndex, PendingWrites: state.PendingWrites, Reason: state.Reason}
	}
	return types.BrowsingState{Mode: "browsing", Settings: state.Settings, FocusedIndex: state.FocusedIndex, PendingWrites: state.PendingWrites}
}

// moveTo walks the reducer to an absolute index; movement stays a reducer decision.
func moveTo(state types.BrowsingState, index int) types.BrowsingState {
	current := toEditorState(state)
	for _, direction := range []string{"down", "up"} {
		for current.Mode == "browsing" && ((direction == "down" && current.FocusedIndex < int64(index)) || (direction == "up" && current.FocusedIndex > int64(index))) {
			before := current.FocusedIndex
			current = settings.EditorReducer(current, types.EditorAction{Type: "move", Direction: direction})
			if current.FocusedIndex == before {
				break
			}
		}
	}
	return asBrowsing(current)
}

// viewEntries are the rows as the frame builders draw them.
func viewEntries(entries []types.EditorSetting) []settings.ViewEntry {
	views := make([]settings.ViewEntry, len(entries))
	for i, entry := range entries {
		views[i] = settings.ViewEntry{
			Spec:          settings.ViewSpec{Key: entry.Spec.Key, Group: entry.Spec.Group, Help: entry.Spec.Help, Type: entry.Spec.Type, Write: entry.Spec.Write != nil},
			Value:         entry.Value,
			Source:        settings.ViewSource{Kind: entry.Source.Kind, Overrides: entry.Source.Overrides},
			AgentWritable: entry.AgentWritable,
		}
	}
	return views
}

// stepFocus steps focus to the next or previous row that survives the filter.
func stepFocus(state types.BrowsingState, filter string, direction types.MoveDirection) types.BrowsingState {
	visible := settings.VisibleEntryIndices(viewEntries(state.Settings), filter)
	if len(visible) == 0 {
		return state
	}
	position := -1
	for i, index := range visible {
		if int64(index) == state.FocusedIndex {
			position = i
			break
		}
	}
	if position < 0 {
		return moveTo(state, visible[0])
	}
	step := -1
	if direction == types.MoveDirectionDown {
		step = 1
	}
	target := max(0, min(len(visible)-1, position+step))
	return moveTo(state, visible[target])
}

// refocusVisible snaps focus onto a visible row after the filter changes, if it fell off.
func refocusVisible(session *Session) {
	visible := settings.VisibleEntryIndices(viewEntries(session.State.Settings), session.Filter)
	if len(visible) == 0 {
		return
	}
	for _, index := range visible {
		if int64(index) == session.State.FocusedIndex {
			return
		}
	}
	session.State = moveTo(session.State, visible[0])
}

// screenOf is the settings screen the session shows.
func screenOf(session *Session) (settings.SettingsScreen, error) {
	screen := settings.SettingsScreen{
		Editing:      string(session.Save.Kind()),
		Entries:      viewEntries(session.State.Settings),
		FocusedIndex: int(session.State.FocusedIndex),
		Filter:       session.Filter,
		Searching:    session.Searching,
		Status:       session.Status,
	}
	screen.Files.Global = string(session.Layers.Global.File())
	if session.Layers.Project != nil {
		local := string(session.Layers.Project.File())
		screen.Files.Local = orchd.Some(local)
	}
	if !screen.Status.Set {
		problem, err := fileProblem(session.Layers)
		if err != nil {
			return settings.SettingsScreen{}, err
		}
		screen.Status = problem
	}
	return screen, nil
}

// reloadRows rebuilds rows from disk and restores focus to focusKey.
func reloadRows(session *Session, focusKey string) error {
	entries, err := loadEntries(session.Layers)
	if err != nil {
		return err
	}
	state := settings.CreateEditorState(entries)
	index := -1
	for i, entry := range state.Settings {
		if entry.Spec.Key == focusKey {
			index = i
			break
		}
	}
	if index < 0 {
		session.State = state
		return nil
	}
	session.State = moveTo(state, index)
	return nil
}

// writableFocus is the focused row when this editor may write it. Otherwise the status says why,
// and it gives nil.
func writableFocus(session *Session, readOnly string) *types.EditorSetting {
	index := session.State.FocusedIndex
	if index < 0 || index >= int64(len(session.State.Settings)) {
		return nil
	}
	entry := session.State.Settings[index]
	if entry.Spec.Type.Kind == types.SettingKindSigner {
		status := signerFixed
		session.Status = orchd.Some(status)
		return nil
	}
	var refusal orchd.Optional[string]
	if entry.Spec.Write == nil {
		refusal = orchd.Some(entry.Spec.Key + " " + readOnly)
	} else {
		refusal = localRefusal(session, entry.Spec)
	}
	if !refusal.Set {
		return &entry
	}
	session.Status = refusal
	return nil
}

// resetFocused clears the focused setting from this editor's file: a local value gives way to the
// global one, a global value to the default.
func resetFocused(ctx context.Context, session *Session) error {
	entry := writableFocus(session, "is read-only")
	if entry == nil {
		return nil
	}
	target := editTarget(session)
	cleared := "global value cleared, the default applies"
	if target.Scope().Kind() == types.SettingsScopeKindProject {
		cleared = "local value cleared, the global value applies"
	}
	key := entry.Spec.Key
	return applyWrite(ctx, session, key, func() error { return session.Layers.Registry.ClearRegisteredSetting(target, key) }, key+": "+cleared+shadowNote(session))
}

// shadowNote is what a global write to the focused row leaves in force: a local value still wins in
// this project.
func shadowNote(session *Session) string {
	index := session.State.FocusedIndex
	if index < 0 || index >= int64(len(session.State.Settings)) {
		return ""
	}
	if session.Save.Kind() == SaveModeKindGlobal && session.State.Settings[index].Source.Kind == "project" {
		return ". The local value still applies here: orch settings --local, then ctrl+d, clears it"
	}
	return ""
}

// applyWrite runs one write, shows status or the write's error, and re-reads the files with focus on key.
func applyWrite(ctx context.Context, session *Session, key string, write func() error, status string) error {
	if err := session.Layers.Save(ctx, write); err != nil {
		message := err.Error()
		session.Status = orchd.Some(message)
	} else {
		session.Status = orchd.Some(status)
	}
	return reloadRows(session, key)
}

// applyPrompts runs one prompt change, shows status or its refusal, and re-reads the rows.
func applyPrompts(ctx context.Context, session *Session, change orchd.PromptChange, status func(listed wire.PromptEntriesResult) string) error {
	listed, err := session.Layers.Prompts(ctx, change)
	var message string
	if err != nil {
		message = err.Error()
	} else {
		message = status(listed)
	}
	session.Status = orchd.Some(message)
	return reloadRows(session, settings.APPEND_SYSTEM_KEY)
}

// toggleAgentWritable flips whether an agent may write the focused setting, in the file the allow
// list comes from, or says why that is refused.
func toggleAgentWritable(ctx context.Context, session *Session) error {
	entry := writableFocus(session, "is read-only; nobody writes it")
	if entry == nil {
		return nil
	}
	key := entry.Spec.Key
	if refusal := policy.GuardSettingRefusal(key); refusal.Set {
		session.Status = refusal
		return nil
	}
	holder := editTarget(session)
	held, err := holder.Current()
	if err != nil {
		return err
	}
	var keys []string
	if entry.AgentWritable {
		keys = policy.DisallowAgentSetting(agentSettingsOf(held), key)
	} else {
		keys = policy.AllowAgentSetting(agentSettingsOf(held), key)
	}
	where := fmt.Sprintf("(%s %s)", settings.LayerLabel(holder), holder.File())
	status := key + ": an agent may write it " + where
	if entry.AgentWritable {
		status = key + ": the human alone writes it " + where
	}
	return applyWrite(ctx, session, key, func() error {
		return session.Layers.Registry.WriteRegisteredSetting(holder, policy.WritableSettingsKey, types.TextListValue(keys))
	}, status)
}

// cancelEdit closes the edit with the value unchanged; status says why, when there is a reason to show.
func cancelEdit(session *Session, editing types.EditingState, status orchd.Optional[string]) {
	if status.Set {
		session.Status = status
	}
	session.State = asBrowsing(reduceEditing(editing, types.EditorAction{Type: "cancel"}))
}

// writeCommitted writes a committed edit's values to this editor's file, says which file took
// them, and re-reads the files.
func writeCommitted(ctx context.Context, session *Session, committed types.BrowsingState, key string) error {
	target := editTarget(session)
	write := func() error {
		for _, pending := range committed.PendingWrites {
			if err := session.Layers.Registry.WriteRegisteredSetting(target, pending.Key, pending.Value); err != nil {
				return err
			}
		}
		return nil
	}
	return applyWrite(ctx, session, key, write, fmt.Sprintf("%s saved to %s %s%s", key, settings.LayerLabel(target), target.File(), shadowNote(session)))
}
