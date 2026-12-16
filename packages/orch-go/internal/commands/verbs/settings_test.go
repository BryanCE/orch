package verbs_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestSettingsEditorMode(t *testing.T) {
	cases := []struct {
		args []string
		tty  bool
		mode shell.SaveModeKind
		ok   bool
	}{
		{nil, true, shell.SaveModeKindGlobal, true},
		{[]string{"--local"}, true, shell.SaveModeKindLocal, true},
		{[]string{"--host", "box"}, true, shell.SaveModeKindGlobal, true},
		{[]string{"--host=box", "--local"}, true, shell.SaveModeKindLocal, true},
		{[]string{"--json"}, true, "", false},
		{nil, false, "", false},
	}
	for _, c := range cases {
		mode, ok := verbs.SettingsEditorMode(c.args, c.tty)
		if mode != c.mode || ok != c.ok {
			t.Errorf("SettingsEditorMode(%v, %v) = %q, %v; want %q, %v", c.args, c.tty, mode, ok, c.mode, c.ok)
		}
	}
}

// TestBareSettingsWithoutTerminalTakesPrintPath gives stdin a pipe, which is not a terminal on any OS.
func TestBareSettingsWithoutTerminalTakesPrintPath(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := errors.Join(reader.Close(), writer.Close()); err != nil {
			t.Error(err)
		}
	})
	saved := os.Stdin
	os.Stdin = reader
	defer func() { os.Stdin = saved }()
	if util.IsTerminal(os.Stdin) {
		t.Fatal("stdin pipe was reported as a terminal")
	}
	if mode, ok := verbs.SettingsEditorMode(nil, util.IsTerminal(os.Stdin)); ok {
		t.Fatalf("a bare call without a terminal opens the editor in mode %q", mode)
	}
}

func TestWithoutHost(t *testing.T) {
	got := verbs.WithoutHost([]string{"--host", "box", "--local", "--host=other", "key"})
	if want := []string{"--local", "key"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("withoutHost = %v, want %v", got, want)
	}
}

func TestPaddingCountsUTF16Units(t *testing.T) {
	if got := verbs.PadUTF16("é", 3); got != "é  " {
		t.Fatalf("padUTF16 = %q", got)
	}
	if got := verbs.PadUTF16("long", 2); got != "long" {
		t.Fatalf("padUTF16 = %q", got)
	}
	if got := verbs.UnitsOf("😀"); got != 2 {
		t.Fatalf("unitsOf = %d", got)
	}
}

func TestQuotedAndIndentJSON(t *testing.T) {
	if got := verbs.Quoted("a<b\"c"); got != `"a<b\"c"` {
		t.Fatalf("quoted = %s", got)
	}
	got := orchjson.TextIndent(struct {
		A []int `json:"a"`
	}{A: []int{1}}, "  ")
	if want := "{\n    \"a\": [\n      1\n    ]\n  }"; got != want {
		t.Fatalf("indentJSON = %q, want %q", got, want)
	}
}

func TestModelListRow(t *testing.T) {
	if got := verbs.ModelListRow("picker", "pi", []string{"a", "b"}, "(none)"); got != "  picker (pi)         2: a, b\n" {
		t.Fatalf("modelListRow = %q", got)
	}
	if got := verbs.ModelListRow("allowed", "pi", nil, "(all offered)"); got != "  allowed (pi)        (all offered)\n" {
		t.Fatalf("modelListRow = %q", got)
	}
}

func TestReadEntryNumber(t *testing.T) {
	var invocation cli.Invocation
	if got, err := verbs.ReadEntryNumber(invocation, " 2 "); err != nil || got != 2 {
		t.Fatalf("readEntryNumber = %d, %v", got, err)
	}
	for _, bad := range []string{"", "0", "-1", "1.5", "two"} {
		if _, err := verbs.ReadEntryNumber(invocation, bad); err == nil {
			t.Errorf("readEntryNumber(%q) accepted", bad)
		}
	}
}

func TestReadNotifyStates(t *testing.T) {
	if states, err := verbs.ReadNotifyStates("", false); states != nil || err != nil {
		t.Fatalf("an absent flag read %v, %v", states, err)
	}
	if _, err := verbs.ReadNotifyStates("nope", true); err == nil {
		t.Fatal("an unknown state was accepted")
	}
	if _, err := verbs.ReadNotifyStates(" , ", true); err == nil {
		t.Fatal("an empty list was accepted")
	}
}

func TestRejectUndeclaredFlags(t *testing.T) {
	x := "x"
	given := map[string]cli.UndeclaredFlag{"--url": {Text: orchd.Some(x)}, "--zzz": {}, "--aaa": {}}
	err := verbs.RejectUndeclaredFlags(given, []string{"url"})
	want := "Unknown flag --aaa, --zzz. This sink takes: --only --url."
	if err == nil || err.Error() != want {
		t.Fatalf("rejectUndeclaredFlags = %v, want %q", err, want)
	}
	if err := verbs.RejectUndeclaredFlags(map[string]cli.UndeclaredFlag{"--url": {Text: orchd.Some(x)}}, []string{"url"}); err != nil {
		t.Fatal(err)
	}
}

func TestSinkFieldsAreReadFromDeclaredFlags(t *testing.T) {
	url := "https://x"
	given := map[string]cli.UndeclaredFlag{"--url": {Text: orchd.Some(url)}, "--bare": {}}
	if value, ok := verbs.SinkFieldValue(given, "url"); !ok || value != "https://x" {
		t.Fatalf("sinkFieldValue = %v, %v", value, ok)
	}
	if _, ok := verbs.SinkFieldValue(given, "bare"); ok {
		t.Fatal("a bare flag was read as a value")
	}
	if names := verbs.FieldNames([]orchd.NotifierField{{Name: "url"}}); !reflect.DeepEqual(names, []string{"url"}) {
		t.Fatalf("fieldNames = %v", names)
	}
}

func TestPrintInstalledSkills(t *testing.T) {
	got := commandstest.Capture(commands.Stdout, func() {
		verbs.PrintInstalledSkills(true, verbs.SkillRoots{store: "/s", link: []string{"/a", "/b"}}, []string{"placed one"})
	})
	want := "skills.install = true\nskills.store   = /s\nskills.link    = /a, /b\n  placed one\n"
	if got != want {
		t.Fatalf("printInstalledSkills = %q, want %q", got, want)
	}
}

func TestPrintPromptEntries(t *testing.T) {
	var listed wire.PromptEntriesResult
	if err := json.Unmarshal([]byte(`{"file":{"path":"/p"},"host":null,"entries":["one\ntwo"]}`), &listed); err != nil {
		t.Fatal(err)
	}
	got := commandstest.Capture(commands.Stdout, func() { verbs.PrintPromptEntries(listed, "global") })
	want := "prompt entries  /p (global)\n\n  1. one\n     two\n"
	if got != want {
		t.Fatalf("printPromptEntries = %q, want %q", got, want)
	}
}
