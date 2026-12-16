package settings_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const writeTestBase = `{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude","pi"],"backends":["tmux"]}}`

// writeTestManager holds one settings text and runs the mutation Update is given against it.
type writeTestManager struct {
	file  string
	scope types.SettingsScope
	text  orchd.Optional[string]
}

func newWriteTestManager() *writeTestManager {
	text := writeTestBase
	return &writeTestManager{file: "/tmp/settings.json", scope: types.GlobalSettingsScope{}, text: orchd.Some(text)}
}

// objectOf reads a JSON value as an object, or fails the test.
func objectOf(t *testing.T, value any) map[string]any {
	t.Helper()
	var object map[string]any
	switch held := value.(type) {
	case map[string]any:
		object = held
	default:
		t.Fatalf("value is not an object: %v", value)
	}
	return object
}

func (m *writeTestManager) File() types.SettingsFilePath { return types.SettingsFilePath(m.file) }
func (m *writeTestManager) Scope() types.SettingsScope   { return m.scope }
func (m *writeTestManager) Current() (types.OrchSettings, error) {
	return types.OrchSettings{}, nil
}
func (m *writeTestManager) CurrentOrNull() (*types.OrchSettings, error) { return nil, nil }
func (m *writeTestManager) Effective() types.TunedSettings              { return types.TunedSettings{} }
func (m *writeTestManager) Text() (orchd.Optional[string], error)       { return m.text, nil }
func (m *writeTestManager) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}
func (m *writeTestManager) Reload() (*types.OrchSettings, error) { return nil, nil }
func (m *writeTestManager) Update(_ context.Context, mutate func(current orchd.Optional[string]) (string, error)) error {
	written, err := mutate(m.text)
	if err != nil {
		return err
	}
	m.text = orchd.Some(written)
	return nil
}

// written decodes the text the manager holds.
func (m *writeTestManager) written(t *testing.T) map[string]any {
	t.Helper()
	if !m.text.Set {
		t.Fatal("nothing was written")
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(m.text.Value), &root); err != nil {
		t.Fatalf("written text is not JSON: %v", err)
	}
	return root
}

func TestWriteSettingsAllowedModels(t *testing.T) {
	manager := newWriteTestManager()
	allowed := map[types.AdapterId][]string{orchd.Claude: {"opus*"}, orchd.Codex: {}, orchd.Omp: {}, orchd.Opencode: {}, orchd.Pi: {}}
	if err := settings.WriteSettingsAllowedModels(settings.TestRegistry(t), context.Background(), manager, allowed); err != nil {
		t.Fatal(err)
	}
	got := objectOf(t, manager.written(t)["models"])["allowed"]
	want := map[string]any{"claude": []any{"opus*"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("allowed = %v, want %v", got, want)
	}
}

func TestWriteSettingsPreferredModels(t *testing.T) {
	manager := newWriteTestManager()
	preferred := map[types.AdapterId][]string{orchd.Claude: {"opus"}, orchd.Codex: {}, orchd.Omp: {}, orchd.Opencode: {}, orchd.Pi: {}}
	if err := settings.WriteSettingsPreferredModels(settings.TestRegistry(t), context.Background(), manager, preferred); err != nil {
		t.Fatal(err)
	}
	got := objectOf(t, manager.written(t)["models"])["preferred"]
	if !reflect.DeepEqual(got, map[string]any{"claude": []any{"opus"}}) {
		t.Fatalf("preferred = %v", got)
	}
}

func TestWriteSettingsValueAndClear(t *testing.T) {
	manager := newWriteTestManager()
	if err := settings.WriteSettingsValue(settings.TestRegistry(t), context.Background(), manager, "queue.max_retries", 7); err != nil {
		t.Fatal(err)
	}
	if got := objectOf(t, manager.written(t)["queue"])["max_retries"]; got != float64(7) {
		t.Fatalf("queue.max_retries = %v", got)
	}
	if err := settings.ClearSettingsValue(settings.TestRegistry(t), context.Background(), manager, "queue.max_retries"); err != nil {
		t.Fatal(err)
	}
	if _, present := manager.written(t)["queue"]; present {
		t.Fatal("an emptied queue section stayed")
	}
	if err := settings.ClearSettingsValue(settings.TestRegistry(t), context.Background(), manager, "queue.absent"); err != nil {
		t.Fatalf("clearing an absent key: %v", err)
	}
}

func TestWriteSettingsRuntime(t *testing.T) {
	manager := newWriteTestManager()
	if err := settings.WriteSettingsRuntime(settings.TestRegistry(t), context.Background(), manager, runtime.OrchRuntimeBun); err != nil {
		t.Fatal(err)
	}
	if got := manager.written(t)["runtime"]; got != "bun" {
		t.Fatalf("runtime = %v", got)
	}
}

func TestWriteSettingsDefault(t *testing.T) {
	manager := newWriteTestManager()
	if err := settings.WriteSettingsDefault(settings.TestRegistry(t), context.Background(), manager, "adapter", "claude"); err != nil {
		t.Fatal(err)
	}
	if err := settings.WriteSettingsDefault(settings.TestRegistry(t), context.Background(), manager, "backend", "tmux"); err != nil {
		t.Fatal(err)
	}
	defaults := objectOf(t, manager.written(t)["defaults"])
	if defaults["adapter"] != "claude" || defaults["backend"] != "tmux" {
		t.Fatalf("defaults = %v", defaults)
	}
	if err := settings.WriteSettingsDefault(settings.TestRegistry(t), context.Background(), manager, "form", "tui"); err == nil {
		t.Fatal("a key other than adapter or backend was accepted")
	}
}

func TestWriteSettingsDefaultOutsideEnabledIsRefused(t *testing.T) {
	manager := newWriteTestManager()
	err := settings.WriteSettingsDefault(settings.TestRegistry(t), context.Background(), manager, "adapter", "codex")
	if err == nil {
		t.Fatal("a default outside the enabled adapters was written")
	}
	if manager.text.Value != writeTestBase {
		t.Fatal("a refused write changed the text")
	}
}

func TestWriteSettingsModels(t *testing.T) {
	manager := newWriteTestManager()
	models := make(map[types.AdapterId]string)
	models[orchd.Claude] = "opus"
	if err := settings.WriteSettingsModels(settings.TestRegistry(t), context.Background(), manager, models); err != nil {
		t.Fatal(err)
	}
	got := objectOf(t, manager.written(t)["defaults"])["models"]
	if !reflect.DeepEqual(got, map[string]any{"claude": "opus"}) {
		t.Fatalf("models = %v", got)
	}
}

func TestWriteSettingsThinking(t *testing.T) {
	manager := newWriteTestManager()
	level := types.ThinkingLevel("high")
	byHarness := make(map[types.AdapterId]*types.ThinkingLevel)
	byHarness[orchd.Claude] = &level
	byHarness[orchd.Pi] = &level
	update := settings.ThinkingUpdate{Thinking: orchd.Some(level), ByHarness: byHarness}
	if err := settings.WriteSettingsThinking(settings.TestRegistry(t), context.Background(), manager, update); err != nil {
		t.Fatal(err)
	}
	defaults := objectOf(t, manager.written(t)["defaults"])
	if defaults["thinking"] != "high" {
		t.Fatalf("thinking = %v", defaults["thinking"])
	}
	if !reflect.DeepEqual(defaults["thinking_by_harness"], map[string]any{"claude": "high", "pi": "high"}) {
		t.Fatalf("thinking_by_harness = %v", defaults["thinking_by_harness"])
	}
	clearPi := make(map[types.AdapterId]*types.ThinkingLevel)
	clearPi[orchd.Pi] = nil
	cleared := settings.ThinkingUpdate{ByHarness: clearPi}
	if err := settings.WriteSettingsThinking(settings.TestRegistry(t), context.Background(), manager, cleared); err != nil {
		t.Fatal(err)
	}
	defaults = objectOf(t, manager.written(t)["defaults"])
	if !reflect.DeepEqual(defaults["thinking_by_harness"], map[string]any{"claude": "high"}) {
		t.Fatalf("after clearing pi, thinking_by_harness = %v", defaults["thinking_by_harness"])
	}
}

func TestWriteSettingsSkills(t *testing.T) {
	manager := newWriteTestManager()
	store := "/tmp/skills"
	update := settings.SkillsUpdate{Install: true}
	settings.SetStore(&update, orchd.Some(store))
	settings.SetLink(&update, []string{"claude"})
	if err := settings.WriteSettingsSkills(settings.TestRegistry(t), context.Background(), manager, update); err != nil {
		t.Fatal(err)
	}
	skills := objectOf(t, manager.written(t)["skills"])
	want := map[string]any{"install": true, "store": "/tmp/skills", "link": []any{"claude"}}
	if !reflect.DeepEqual(skills, want) {
		t.Fatalf("skills = %v, want %v", skills, want)
	}
	if err := settings.WriteSettingsSkills(settings.TestRegistry(t), context.Background(), manager, settings.SkillsUpdate{Install: false}); err != nil {
		t.Fatal(err)
	}
	skills = objectOf(t, manager.written(t)["skills"])
	if skills["install"] != false || skills["store"] != "/tmp/skills" {
		t.Fatalf("a skills write that names no store lost the recorded one: %v", skills)
	}
}

func TestWriteSettingsEnabled(t *testing.T) {
	manager := newWriteTestManager()
	enabled := settings.SettingsEnabled{Adapters: []types.AdapterId{types.AdapterId("pi")}, Backends: []types.BackendId{types.BackendId("tmux")}}
	if err := settings.WriteSettingsEnabled(settings.TestRegistry(t), context.Background(), manager, enabled); err != nil {
		t.Fatal(err)
	}
	got := manager.written(t)["enabled"]
	want := map[string]any{"adapters": []any{"pi"}, "backends": []any{"tmux"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("enabled = %v, want %v", got, want)
	}
}

func TestWriteSettingsFullTree(t *testing.T) {
	manager := newWriteTestManager()
	if err := settings.WriteSettingsFullTree(settings.TestRegistry(t), context.Background(), manager); err != nil {
		t.Fatal(err)
	}
	root := manager.written(t)
	for _, key := range []string{"fleet", "queue", "monitor", "daemon", "skills"} {
		if _, present := root[key]; !present {
			t.Fatalf("the full tree has no %s section", key)
		}
	}
	if root["runtime"] != "node" {
		t.Fatalf("runtime = %v", root["runtime"])
	}
}

func TestWriteSettingsNotify(t *testing.T) {
	manager := newWriteTestManager()
	if err := settings.WriteSettingsNotify(settings.TestRegistry(t), context.Background(), manager, []types.NotifyEntry{{ID: "desktop"}}); err != nil {
		t.Fatal(err)
	}
	if err := settings.WriteSettingsNotify(settings.TestRegistry(t), context.Background(), manager, []types.NotifyEntry{{ID: "sound"}, {ID: "desktop"}}); err != nil {
		t.Fatal(err)
	}
	var notify []any
	switch held := manager.written(t)["notify"].(type) {
	case []any:
		notify = held
	default:
		t.Fatal("notify is not a list")
	}
	var ids []string
	for _, entry := range notify {
		var id string
		switch held := objectOf(t, entry)["id"].(type) {
		case string:
			id = held
		default:
			t.Fatalf("notify entry has no string id: %v", entry)
		}
		ids = append(ids, id)
	}
	if !reflect.DeepEqual(ids, []string{"desktop", "sound"}) {
		t.Fatalf("notify ids = %v, want desktop kept in place then sound", ids)
	}
}

func TestApplySettingsRepairs(t *testing.T) {
	manager := newWriteTestManager()
	if err := settings.ApplySettingsRepairs(settings.TestRegistry(t), context.Background(), manager, nil); err != nil {
		t.Fatal(err)
	}
	if manager.text.Value != writeTestBase {
		t.Fatal("no repairs rewrote the file")
	}
	set := `7`
	path := "queue.max_retries"
	from := "queue.max_retries"
	to := "queue.dispatch_concurrency"
	repairs := []types.SettingsRepair{
		{Kind: types.SettingsRepairSet, Path: orchd.Some(path), Value: json.RawMessage(set)},
		{Kind: types.SettingsRepairRename, From: orchd.Some(from), To: orchd.Some(to)},
	}
	if err := settings.ApplySettingsRepairs(settings.TestRegistry(t), context.Background(), manager, repairs); err != nil {
		t.Fatal(err)
	}
	queue := objectOf(t, manager.written(t)["queue"])
	if queue["dispatch_concurrency"] != float64(7) {
		t.Fatalf("queue = %v", queue)
	}
	if _, present := queue["max_retries"]; present {
		t.Fatal("a renamed key stayed at its old name")
	}
	drop := []types.SettingsRepair{{Kind: types.SettingsRepairDrop, Path: orchd.Some(to)}}
	if err := settings.ApplySettingsRepairs(settings.TestRegistry(t), context.Background(), manager, drop); err != nil {
		t.Fatal(err)
	}
	if _, present := manager.written(t)["queue"]; present {
		t.Fatal("a dropped key left its empty section")
	}
}

func TestApplySettingsRepairsRenameOntoValue(t *testing.T) {
	manager := newWriteTestManager()
	from := "runtime"
	to := "enabled"
	err := settings.ApplySettingsRepairs(settings.TestRegistry(t), context.Background(), manager, []types.SettingsRepair{{Kind: types.SettingsRepairRename, From: orchd.Some(from), To: orchd.Some(to)}})
	if err == nil || err.Error() != `cannot rename "runtime" to "enabled": destination already holds a value` {
		t.Fatalf("error = %v", err)
	}
}

func treeText(root *schema.Value) string { return string(schema.Encode(root)) }

func TestSettingsPathHelpers(t *testing.T) {
	root := settings.TreeOf(t, `{"a":{"b":{"c":1}},"keep":2}`)
	set, err := settings.SetSettingsPath(root, []string{"a", "b", "d"}, settings.TextValue("x"))
	if err != nil {
		t.Fatal(err)
	}
	if got := settings.ObjectPathValue(set, []string{"a", "b", "d"}); got == nil || got.Str != "x" {
		t.Fatalf("set path = %v", got)
	}
	if got := settings.ObjectPathValue(root, []string{"a", "b", "d"}); got != nil {
		t.Fatal("setting a path changed the root it copied")
	}
	deleted, err := settings.DeleteSettingsPath(root, []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	if got := treeText(deleted); got != `{"keep":2}` {
		t.Fatalf("deleting the last key left %v", got)
	}
	absent, err := settings.DeleteSettingsPath(root, []string{"zzz", "y"})
	if err != nil || treeText(absent) != treeText(root) {
		t.Fatalf("deleting under an absent section = %v, %v", absent, err)
	}
	if _, err := settings.SetSettingsPath(root, nil, settings.TextValue("x")); err == nil || err.Error() != "settings key must not be empty" {
		t.Fatalf("empty key error = %v", err)
	}
}

func TestWithoutEmptySectionsAndLists(t *testing.T) {
	root := settings.TreeOf(t, `{"a":{},"b":{"c":1},"d":1}`)
	if got := treeText(settings.WithoutEmptySections(root)); got != `{"b":{"c":1},"d":1}` {
		t.Fatalf("withoutEmptySections = %v", got)
	}
	lists := map[types.AdapterId][]string{orchd.Claude: {"x"}, orchd.Codex: {}, orchd.Omp: {}, orchd.Opencode: {}, orchd.Pi: {}}
	want := make(map[types.AdapterId][]string)
	want[orchd.Claude] = []string{"x"}
	if got := settings.WithoutEmptyLists(lists); !reflect.DeepEqual(got, want) {
		t.Fatalf("withoutEmptyLists = %v", got)
	}
}

func TestWriteEmptyListToLocalFileKeepsKey(t *testing.T) {
	global := newWriteTestManager()
	local := &writeTestManager{file: "/tmp/project/.orch/settings.json", scope: types.ProjectSettingsScope{Directory: "/tmp/project", Global: global}}
	if err := settings.WriteSettingsValue(settings.TestRegistry(t), context.Background(), local, "workers.allow_tools", []any{}); err != nil {
		t.Fatal(err)
	}
	var workers map[string]any
	switch held := local.written(t)["workers"].(type) {
	case map[string]any:
		workers = held
	default:
		t.Fatal("the local file has no workers section")
	}
	allowed, present := workers["allow_tools"]
	if !present {
		t.Fatal("writing an empty list to the local file dropped allow_tools")
	}
	if !reflect.DeepEqual(allowed, []any{}) {
		t.Fatalf("allow_tools = %v, want an empty list", allowed)
	}
}

func TestUpdateTextTurnsAbortIntoError(t *testing.T) {
	manager := newWriteTestManager()
	err := manager.Update(context.Background(), func(orchd.Optional[string]) (string, error) {
		return "", context.Canceled
	})
	if err != context.Canceled {
		t.Fatalf("error = %v", err)
	}
	if manager.text.Value != writeTestBase {
		t.Fatal("an aborted write changed the text")
	}
}
