package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"reflect"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func editLines(edits []settings.SettingsEdit) []string {
	lines := []string{}
	for _, edit := range edits {
		line := string(edit.Kind) + " " + edit.Path.Value
		if edit.Kind == types.SettingsRepairSet {
			line += " " + string(edit.Value)
		}
		lines = append(lines, line)
	}
	return lines
}

func TestSettingsEditsOfAFileThatIsNotThereSetsEveryLeaf(t *testing.T) {
	edits, err := settings.SettingsEdits("settings.json", orchd.Optional[string]{}, `{"a":{"b":1,"c":[1,2]},"d":"x"}`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"set a.b 1", "set a.c [1,2]", "set d \"x\""}
	if got := editLines(edits); !reflect.DeepEqual(got, want) {
		t.Fatalf("edits = %v, want %v", got, want)
	}
}

func TestSettingsEditsDropsWhatIsGoneAndSetsWhatChanged(t *testing.T) {
	base := `{"a":{"b":1,"c":2},"d":3,"e":null}`
	edits, err := settings.SettingsEdits("settings.json", orchd.Some(base), `{"a":{"b":1,"c":5},"e":null,"f":true}`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"set a.c 5", "drop d", "set f true"}
	if got := editLines(edits); !reflect.DeepEqual(got, want) {
		t.Fatalf("edits = %v, want %v", got, want)
	}
}

func TestSettingsEditsOfAnUnchangedFileIsEmpty(t *testing.T) {
	text := `{"a":{"b":[1,{"x":2}]}}`
	edits, err := settings.SettingsEdits("settings.json", orchd.Some(text), text)
	if err != nil {
		t.Fatal(err)
	}
	if len(edits) != 0 {
		t.Fatalf("edits = %v", editLines(edits))
	}
}

func TestSettingsEditsReplacesALeafWithASection(t *testing.T) {
	base := `{"a":1}`
	edits, err := settings.SettingsEdits("settings.json", orchd.Some(base), `{"a":{"b":2}}`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"drop a", "set a.b 2"}
	if got := editLines(edits); !reflect.DeepEqual(got, want) {
		t.Fatalf("edits = %v, want %v", got, want)
	}
}

func TestSettingsEditsNeverEditsTheSchemaVersion(t *testing.T) {
	base := `{"schemaVersion":1}`
	edits, err := settings.SettingsEdits("settings.json", orchd.Some(base), `{"schemaVersion":2,"a":1}`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"set a 1"}
	if got := editLines(edits); !reflect.DeepEqual(got, want) {
		t.Fatalf("edits = %v, want %v", got, want)
	}
}

func TestSettingsEditsNamesTheFileThatIsNotJSON(t *testing.T) {
	_, err := settings.SettingsEdits("/tmp/settings.json", orchd.Optional[string]{}, `{"a":`)
	if err == nil || !strings.HasPrefix(err.Error(), "/tmp/settings.json is not JSON, so orch cannot tell what changed in it: ") {
		t.Fatalf("error = %v", err)
	}
}

func TestEditedKeyOfALeafNoRegisteredKeyHoldsIsTheLeaf(t *testing.T) {
	if got := settings.EditedKey(settings.TestRegistry(t), "zzz_no_such_key.deeper"); got != "zzz_no_such_key.deeper" {
		t.Fatalf("EditedKey = %q", got)
	}
}

func TestEditedKeysNamesEachKeyOnceInOrder(t *testing.T) {
	edits := []settings.SettingsEdit{
		{Kind: types.SettingsRepairDrop, Path: orchd.Some("zzz_b.one")},
		{Kind: types.SettingsRepairDrop, Path: orchd.Some("zzz_a")},
		{Kind: types.SettingsRepairDrop, Path: orchd.Some("zzz_b.one")},
	}
	want := []string{"zzz_b.one", "zzz_a"}
	if got := settings.EditedKeys(settings.TestRegistry(t), edits); !reflect.DeepEqual(got, want) {
		t.Fatalf("EditedKeys = %v, want %v", got, want)
	}
}
