package shell_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// promptsResult is what orchd answers a prompt-entries request with.
type promptsResult = wire.PromptEntriesResult

func promptChangeForTest() orchd.PromptChange { return orchd.PromptChange{} }

// failingPrompts is the prompts call of a session: it answers err, or an empty list when err is nil.
func failingPrompts(err error) func(ctx context.Context, change orchd.PromptChange) (wire.PromptEntriesResult, error) {
	return func(context.Context, orchd.PromptChange) (wire.PromptEntriesResult, error) {
		return wire.PromptEntriesResult{}, err
	}
}

// stubManager is a settings manager over a file's text held in memory.
type stubManager struct {
	file    types.SettingsFilePath
	scope   types.SettingsScope
	text    orchd.Optional[string]
	current types.OrchSettings
}

func (m *stubManager) File() types.SettingsFilePath { return m.file }
func (m *stubManager) Scope() types.SettingsScope   { return m.scope }
func (m *stubManager) Current() (types.OrchSettings, error) {
	return m.current, nil
}
func (m *stubManager) CurrentOrNull() (*types.OrchSettings, error) {
	current := m.current
	return &current, nil
}
func (m *stubManager) Effective() types.TunedSettings        { return types.TunedSettings{} }
func (m *stubManager) Text() (orchd.Optional[string], error) { return m.text, nil }
func (m *stubManager) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}
func (m *stubManager) Reload() (*types.OrchSettings, error) {
	current := m.current
	return &current, nil
}
func (m *stubManager) Update(_ context.Context, mutate func(current orchd.Optional[string]) (string, error)) error {
	next, err := mutate(m.text)
	if err != nil {
		return err
	}
	m.text = orchd.Some(next)
	return nil
}

func globalManager(text string) *stubManager {
	return &stubManager{file: "/orch/settings.json", scope: types.GlobalSettingsScope{}, text: orchd.Some(text)}
}

// editorRow is one row of the editor, writable unless it is read-only.
func editorRow(key, group string, writable bool) types.EditorSetting {
	spec := types.SettingSpec{Key: key, Group: group, Help: "help for " + key, Type: types.SettingKind{Kind: types.SettingKindText}, Scope: types.SettingScopeGlobal}
	if writable {
		spec.Write = func(context.Context, types.SettingsManager, types.SettingValue) error { return nil }
	}
	return types.EditorSetting{Spec: spec, Value: types.TextValue("value of " + key), Source: types.RowSource{Kind: "default"}}
}

// savedWrites counts the writes a session's Save was asked for, without running them.
type savedWrites struct {
	count int
	err   error
}

func (s *savedWrites) save(_ context.Context, _ func() error) error {
	s.count++
	return s.err
}

func stubSession(reg *settings.Registry, mode shell.SaveMode, saved *savedWrites, rows ...types.EditorSetting) *shell.Session {
	layers := shell.SettingsLayers{Registry: reg, Global: globalManager("{}"), Save: saved.save}
	return &shell.Session{State: settings.CreateEditorState(rows), Layers: layers, Save: mode, Edit: shell.XEditFile(layers, mode)}
}

func TestRawRoot(t *testing.T) {
	absent := &stubManager{file: "/orch/settings.json", scope: types.GlobalSettingsScope{}}
	root, err := shell.XRawRoot(absent, true)
	if err != nil || len(root.Keys) != 0 {
		t.Fatalf("an absent project file = %v, %v", root, err)
	}
	if _, err := shell.XRawRoot(absent, false); err == nil || err.Error() != "Could not read /orch/settings.json: it is not there" {
		t.Fatalf("an absent global file error = %v", err)
	}
	root, err = shell.XRawRoot(globalManager(`{"fleet":{"cross_space":true}}`), false)
	if err != nil || root.Get("fleet") == nil {
		t.Fatalf("a settings object = %v, %v", root, err)
	}
	root, err = shell.XRawRoot(globalManager(`[1,2]`), false)
	if err != nil || len(root.Keys) != 0 {
		t.Fatalf("a root that is not an object = %v, %v", root, err)
	}
	if _, err := shell.XRawRoot(globalManager(`{broken`), false); err == nil {
		t.Fatal("broken JSON was read")
	}
	if root, err := shell.XRawRoot(globalManager(`{broken`), true); err != nil || len(root.Keys) != 0 {
		t.Fatalf("broken project JSON = %v, %v", root, err)
	}
}

func TestHolds(t *testing.T) {
	root, err := schema.Decode([]byte(`{"fleet":{"cross_space":null},"mail":"text"}`))
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]bool{"fleet": true, "fleet.cross_space": true, "fleet.depth": false, "mail.to_worker": false, "nothing": false} {
		if got := shell.XHolds(root, key); got != want {
			t.Errorf("holds(%q) = %v, want %v", key, got, want)
		}
	}
}

func TestLoadEntriesReadsEveryRegisteredSetting(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	layers := shell.SettingsLayers{Registry: reg, Global: globalManager(`{}`)}
	rows, err := shell.XLoadEntries(layers)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(reg.Specs()) {
		t.Fatalf("rows = %d, registry = %d", len(rows), len(reg.Specs()))
	}
	for _, row := range rows {
		if row.Source.Kind != "default" {
			t.Fatalf("%s comes from %s in an empty file", row.Spec.Key, row.Source.Kind)
		}
	}
	layers.Signer = &shell.SignerRow{Shown: shell.Unchosen}
	withSigner, err := shell.XLoadEntries(layers)
	if err != nil {
		t.Fatal(err)
	}
	if len(withSigner) != len(rows)+1 {
		t.Fatalf("with the signer row, rows = %d, want %d", len(withSigner), len(rows)+1)
	}
}

func TestLoadEntriesRefusesAnUnreadableInstallFile(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	layers := shell.SettingsLayers{Registry: reg, Global: &stubManager{file: "/orch/settings.json", scope: types.GlobalSettingsScope{}}}
	if _, err := shell.XLoadEntries(layers); err == nil {
		t.Fatal("an absent global file was read")
	}
}

func TestAsBrowsing(t *testing.T) {
	reason := "No settings available"
	browsing := shell.XAsBrowsing(types.EditorState{Mode: "browsing", FocusedIndex: 2, Reason: orchd.Some(reason)})
	if browsing.Mode != "browsing" || browsing.FocusedIndex != 2 || !browsing.Reason.Set {
		t.Fatalf("a browsing state changed: %+v", browsing)
	}
	editing := shell.XAsBrowsing(types.EditorState{Mode: "editing", FocusedIndex: 1, Reason: orchd.Some(reason)})
	if editing.Mode != "browsing" || editing.FocusedIndex != 1 || editing.Reason.Set {
		t.Fatalf("an editing state = %+v", editing)
	}
}

func TestStepFocus(t *testing.T) {
	state := settings.CreateEditorState([]types.EditorSetting{editorRow("a.one", "a", true), editorRow("a.two", "a", true), editorRow("b.one", "b", true)})
	down := shell.XStepFocus(state, "", types.MoveDirectionDown)
	if down.FocusedIndex != 1 {
		t.Fatalf("down from 0 = %d", down.FocusedIndex)
	}
	if up := shell.XStepFocus(down, "", types.MoveDirectionUp); up.FocusedIndex != 0 {
		t.Fatalf("up from 1 = %d", up.FocusedIndex)
	}
	if top := shell.XStepFocus(state, "", types.MoveDirectionUp); top.FocusedIndex != 0 {
		t.Fatalf("up from the top = %d", top.FocusedIndex)
	}
	last := shell.XStepFocus(shell.XStepFocus(down, "", types.MoveDirectionDown), "", types.MoveDirectionDown)
	if last.FocusedIndex != 2 {
		t.Fatalf("down past the end = %d", last.FocusedIndex)
	}
	if got := shell.XStepFocus(state, "no row says this", types.MoveDirectionDown); got.FocusedIndex != 0 {
		t.Fatalf("with no visible row, focus moved to %d", got.FocusedIndex)
	}
	if got := shell.XStepFocus(state, "b.one", types.MoveDirectionDown); got.FocusedIndex != 2 {
		t.Fatalf("with focus off the filtered rows, focus = %d, want the first visible row 2", got.FocusedIndex)
	}
}

func TestRefocusVisible(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, editorRow("a.one", "a", true), editorRow("b.one", "b", true))
	session.Filter = "b.one"
	shell.RefocusVisible(session)
	if session.State.FocusedIndex != 1 {
		t.Fatalf("focus = %d, want 1", session.State.FocusedIndex)
	}
	session.Filter = "b.one"
	shell.RefocusVisible(session)
	if session.State.FocusedIndex != 1 {
		t.Fatalf("a visible focus moved to %d", session.State.FocusedIndex)
	}
	session.Filter = "matches nothing"
	shell.RefocusVisible(session)
	if session.State.FocusedIndex != 1 {
		t.Fatalf("with no visible row, focus moved to %d", session.State.FocusedIndex)
	}
}

func TestEditTargetAndLocalRefusal(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	local := globalManager("{}")
	global := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{})
	if global.Edit != global.Layers.Global {
		t.Fatal("the global editor does not write the global file")
	}
	scoped := stubSession(reg, shell.LocalSaveMode{Local: local}, &savedWrites{})
	if scoped.Edit != types.SettingsManager(local) {
		t.Fatal("the local editor does not write the local file")
	}
	spec := editorRow("fleet.cross_space", "fleet", true).Spec
	if refusal := shell.XLocalRefusal(global, spec); refusal.Set {
		t.Fatalf("the global editor refused: %s", refusal.Value)
	}
	refusal := shell.XLocalRefusal(scoped, spec)
	if !refusal.Set || refusal.Value != "fleet.cross_space is global only. Edit it with orch settings, without --local" {
		t.Fatalf("refusal = %v", refusal)
	}
	spec.Scope = types.SettingScopeProject
	if refusal := shell.XLocalRefusal(scoped, spec); refusal.Set {
		t.Fatalf("a project key was refused: %s", refusal.Value)
	}
}

func TestScreenOf(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, editorRow("a.one", "a", true))
	screen, err := shell.XScreenOf(session)
	if err != nil {
		t.Fatal(err)
	}
	if screen.Files.Global != "/orch/settings.json" || screen.Files.Local.Set || screen.Editing != "global" || len(screen.Entries) != 1 || screen.Status.Set {
		t.Fatalf("screen = %+v", screen)
	}
	status := "saved"
	session.Status = orchd.Some(status)
	session.Layers.Project = &stubManager{file: "/project/settings.json", scope: types.GlobalSettingsScope{}, text: orchd.Some("{}")}
	session.Save = shell.LocalSaveMode{Local: session.Layers.Project}
	screen, err = shell.XScreenOf(session)
	if err != nil {
		t.Fatal(err)
	}
	if screen.Files.Local != orchd.Some("/project/settings.json") || screen.Editing != "local" || screen.Status != orchd.Some("saved") {
		t.Fatalf("screen = %+v", screen)
	}
}

func TestScreenOfShowsAnInvalidProjectFile(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	global := globalManager("{}")
	project := &stubManager{
		file:  types.SettingsFilePath(t.TempDir() + "/settings.json"),
		scope: types.ProjectSettingsScope{Directory: t.TempDir(), Global: global},
		text:  orchd.Some("{not json"),
	}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{})
	session.Layers.Project = project
	screen, err := shell.XScreenOf(session)
	if err != nil {
		t.Fatal(err)
	}
	if !screen.Status.Set || !strings.HasSuffix(screen.Status.Value, " - fix the file to save to it") {
		t.Fatalf("status = %v", screen.Status)
	}
}

func TestReloadRowsRestoresFocus(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{})
	specs := reg.Specs()
	if err := shell.ReloadRows(session, specs[len(specs)-1].Key); err != nil {
		t.Fatal(err)
	}
	if len(session.State.Settings) != len(specs) {
		t.Fatalf("rows = %d", len(session.State.Settings))
	}
	if err := shell.ReloadRows(session, "no.such.key"); err != nil || session.State.FocusedIndex != 0 {
		t.Fatalf("an unknown key left focus at %d, err %v", session.State.FocusedIndex, err)
	}
}

func TestWritableFocusSaysWhyItRefuses(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	signer := editorRow(shell.XGrantSignerKey, "grants", true)
	signer.Spec.Type = types.SettingKind{Kind: types.SettingKindSigner}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, signer)
	if entry := shell.XWritableFocus(session, "is read-only"); entry != nil || session.Status != orchd.Some(shell.XSignerFixed) {
		t.Fatalf("signer row: entry %v status %v", entry, session.Status)
	}
	readOnly := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, editorRow("a.one", "a", false))
	if entry := shell.XWritableFocus(readOnly, "is read-only"); entry != nil || readOnly.Status != orchd.Some("a.one is read-only") {
		t.Fatalf("read-only row: entry %v status %v", entry, readOnly.Status)
	}
	scoped := stubSession(reg, shell.LocalSaveMode{Local: globalManager("{}")}, &savedWrites{}, editorRow("a.one", "a", true))
	if entry := shell.XWritableFocus(scoped, "is read-only"); entry != nil || !scoped.Status.Set || !strings.Contains(scoped.Status.Value, "is global only") {
		t.Fatalf("local editor: entry %v status %v", entry, scoped.Status)
	}
	open := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, editorRow("a.one", "a", true))
	if entry := shell.XWritableFocus(open, "is read-only"); entry == nil || entry.Spec.Key != "a.one" {
		t.Fatalf("a writable row = %v", entry)
	}
	empty := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{})
	if entry := shell.XWritableFocus(empty, "is read-only"); entry != nil {
		t.Fatalf("no rows gave %v", entry)
	}
}

func TestResetFocusedSavesAndSaysWhatApplies(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	saved := &savedWrites{}
	session := stubSession(reg, shell.GlobalSaveMode{}, saved, editorRow("a.one", "a", true))
	if err := shell.XResetFocused(context.Background(), session); err != nil {
		t.Fatal(err)
	}
	if saved.count != 1 || !session.Status.Set || session.Status.Value != "a.one: global value cleared, the default applies" {
		t.Fatalf("saved %d, status %v", saved.count, session.Status)
	}
	refused := &savedWrites{}
	readOnly := stubSession(reg, shell.GlobalSaveMode{}, refused, editorRow("a.one", "a", false))
	if err := shell.XResetFocused(context.Background(), readOnly); err != nil || refused.count != 0 {
		t.Fatalf("a read-only reset saved %d, err %v", refused.count, err)
	}
}

func TestApplyWriteShowsTheStatusOrTheRefusal(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	saved := &savedWrites{}
	session := stubSession(reg, shell.GlobalSaveMode{}, saved)
	if err := shell.XApplyWrite(context.Background(), session, "a.one", func() error { return nil }, "done"); err != nil {
		t.Fatal(err)
	}
	if !session.Status.Set || session.Status.Value != "done" {
		t.Fatalf("status = %v", session.Status)
	}
	saved.err = errors.New("orchd refused it")
	if err := shell.XApplyWrite(context.Background(), session, "a.one", func() error { return nil }, "done"); err != nil {
		t.Fatal(err)
	}
	if !session.Status.Set || session.Status.Value != "orchd refused it" {
		t.Fatalf("status = %v", session.Status)
	}
}

func TestToggleAgentWritable(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	saved := &savedWrites{}
	session := stubSession(reg, shell.GlobalSaveMode{}, saved, editorRow("a.one", "a", true))
	if err := shell.XToggleAgentWritable(context.Background(), session); err != nil {
		t.Fatal(err)
	}
	if saved.count != 1 || !session.Status.Set || session.Status.Value != "a.one: an agent may write it (global /orch/settings.json)" {
		t.Fatalf("saved %d, status %v", saved.count, session.Status)
	}
	writable := editorRow("a.one", "a", true)
	writable.AgentWritable = true
	allowed := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, writable)
	if err := shell.XToggleAgentWritable(context.Background(), allowed); err != nil {
		t.Fatal(err)
	}
	if !allowed.Status.Set || allowed.Status.Value != "a.one: the human alone writes it (global /orch/settings.json)" {
		t.Fatalf("status = %v", allowed.Status)
	}
	guarded := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, editorRow("grants.key_name", "grants", true))
	if err := shell.XToggleAgentWritable(context.Background(), guarded); err != nil {
		t.Fatal(err)
	}
	if !guarded.Status.Set || !strings.Contains(guarded.Status.Value, "guards what agents may do") {
		t.Fatalf("status = %v", guarded.Status)
	}
}

func TestCancelEditClosesTheEdit(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, editorRow("a.one", "a", true))
	editing := types.EditingState{Mode: "editing", Settings: session.State.Settings, FocusedIndex: 0, Focused: session.State.Settings[0], Draft: types.TextValue("typed")}
	status := orchd.Some("left it")
	shell.CancelEdit(session, editing, status)
	if session.State.Mode != "browsing" || !session.Status.Set || session.Status.Value != "left it" {
		t.Fatalf("state %+v status %v", session.State, session.Status)
	}
	session.Status = orchd.Optional[string]{}
	shell.CancelEdit(session, editing, orchd.Optional[string]{})
	if session.State.Mode != "browsing" || session.Status.Set {
		t.Fatalf("state %+v status %v", session.State, session.Status)
	}
}

func TestWriteCommittedSaysWhichFileTookTheValues(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	saved := &savedWrites{}
	session := stubSession(reg, shell.GlobalSaveMode{}, saved, editorRow("a.one", "a", true))
	committed := types.BrowsingState{Mode: "browsing", Settings: session.State.Settings, PendingWrites: []types.PendingWrite{{Key: "a.one", Value: types.TextValue("new")}}}
	if err := shell.XWriteCommitted(context.Background(), session, committed, "a.one"); err != nil {
		t.Fatal(err)
	}
	if saved.count != 1 || !session.Status.Set || session.Status.Value != "a.one saved to global /orch/settings.json" {
		t.Fatalf("saved %d, status %v", saved.count, session.Status)
	}
}

func TestApplyPromptsShowsTheStatusOrTheRefusal(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{})
	session.Layers.Prompts = failingPrompts(errors.New("no such entry"))
	if err := shell.XApplyPrompts(context.Background(), session, promptChangeForTest(), func(listed promptsResult) string { return "listed" }); err != nil {
		t.Fatal(err)
	}
	if !session.Status.Set || session.Status.Value != "no such entry" {
		t.Fatalf("status = %v", session.Status)
	}
	session.Layers.Prompts = failingPrompts(nil)
	if err := shell.XApplyPrompts(context.Background(), session, promptChangeForTest(), func(listed promptsResult) string { return "listed" }); err != nil {
		t.Fatal(err)
	}
	if !session.Status.Set || session.Status.Value != "listed" {
		t.Fatalf("status = %v", session.Status)
	}
}

func TestShadowNote(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	row := editorRow("a.one", "a", true)
	row.Source = types.RowSource{Kind: "project"}
	global := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, row)
	if !strings.HasPrefix(shell.XShadowNote(global), ". The local value still applies here") {
		t.Fatalf("shadowNote = %q", shell.XShadowNote(global))
	}
	local := stubSession(reg, shell.LocalSaveMode{Local: globalManager("{}")}, &savedWrites{}, row)
	if shell.XShadowNote(local) != "" {
		t.Fatalf("the local editor shadowed: %q", shell.XShadowNote(local))
	}
	if shell.XShadowNote(stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{})) != "" {
		t.Fatal("an empty editor shadowed")
	}
}
