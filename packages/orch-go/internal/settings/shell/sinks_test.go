package shell_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestInitialPickFiltersAndDisplaysDraftEntries(t *testing.T) {
	kind := types.SettingKind{
		Kind:          types.SettingKindSinks,
		Choices:       []string{"mail", "hook"},
		Fields:        map[string]types.SettingField{"mail": {Name: "address"}},
		DefaultStates: []string{"done", "error"},
	}
	entries, err := schema.Decode([]byte(`[{"id":"mail","address":"  a@example.test  ","on":["done",4,"error"]},{"id":"unknown","value":"ignored"},{"id":7},"not an entry"]`))
	if err != nil {
		t.Fatal(err)
	}
	pick := shell.XInitialPick(kind, types.SinksValue{Tree: entries})
	if !reflect.DeepEqual(pick.Checked, []string{"mail"}) {
		t.Fatalf("checked = %#v", pick.Checked)
	}
	if pick.Values["mail"] != "  a@example.test  " {
		t.Fatalf("carried value = %q", pick.Values["mail"])
	}
	if !reflect.DeepEqual(pick.States["mail"], []string{"done", "error"}) {
		t.Fatalf("states = %#v", pick.States["mail"])
	}
	if !reflect.DeepEqual(shell.XFiresOn(kind, pick, "hook"), kind.DefaultStates) {
		t.Fatalf("default states = %#v", shell.XFiresOn(kind, pick, "hook"))
	}
}

func TestPickedSinksAndSinkNotesPreserveOrderAndOverrides(t *testing.T) {
	kind := types.SettingKind{
		Choices: []string{"mail", "hook"},
		Fields: map[string]types.SettingField{
			"mail": {Name: "address"},
			"hook": {Name: "command"},
		},
		DefaultStates: []string{"done"},
	}
	pick := shell.XSinkPick{
		Checked: []string{"hook", "mail"},
		Values:  map[string]string{"hook": "  run-hook  ", "mail": "  a@example.test  "},
		States:  map[string][]string{"mail": {"error", "done"}},
	}
	got := shell.XPickedSinks(kind, pick)
	want := `[{"id":"hook","command":"run-hook"},{"id":"mail","address":"a@example.test","on":["error","done"]}]`
	if text := string(schema.Encode(got.Tree)); text != want {
		t.Fatalf("picked = %s, want %s", text, want)
	}
	wantNotes := map[string]string{
		"mail": "a@example.test  on error,done",
		"hook": "run-hook  on done",
	}
	if notes := shell.XSinkNotes(kind, pick); !reflect.DeepEqual(notes, wantNotes) {
		t.Fatalf("notes = %#v, want %#v", notes, wantNotes)
	}
}

func TestToggleSinkKeepsValueAndRechecksAtEnd(t *testing.T) {
	pick := shell.XSinkPick{Checked: []string{"mail", "hook"}, Values: map[string]string{"mail": "stored"}}
	shell.XToggleSink(&pick, "mail")
	if !reflect.DeepEqual(pick.Checked, []string{"hook"}) || pick.Values["mail"] != "stored" {
		t.Fatalf("unchecked pick = %#v", pick)
	}
	shell.XToggleSink(&pick, "mail")
	if !reflect.DeepEqual(pick.Checked, []string{"hook", "mail"}) || pick.Values["mail"] != "stored" {
		t.Fatalf("rechecked pick = %#v", pick)
	}
}
