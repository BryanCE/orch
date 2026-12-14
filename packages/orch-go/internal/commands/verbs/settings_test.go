package verbs

import (
	"encoding/json"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// captureStdout runs write and returns what it wrote to standard output.
func captureStdout(t *testing.T, write func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = writer
	write()
	os.Stdout = saved
	_ = writer.Close()
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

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
		mode, ok := SettingsEditorMode(c.args, c.tty)
		if mode != c.mode || ok != c.ok {
			t.Errorf("SettingsEditorMode(%v, %v) = %q, %v; want %q, %v", c.args, c.tty, mode, ok, c.mode, c.ok)
		}
	}
}

// TestBareSettingsWithoutTerminalTakesPrintPath sets stdin to a character device that is not a terminal,
// as /dev/null is: the decision must answer no, so the bare call prints and makes no terminal ioctl.
func TestBareSettingsWithoutTerminalTakesPrintPath(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = devNull.Close() }()
	saved := os.Stdin
	os.Stdin = devNull
	defer func() { os.Stdin = saved }()
	if util.IsTerminal(os.Stdin) {
		t.Fatal("stdin is a terminal for /dev/null")
	}
	if mode, ok := SettingsEditorMode(nil, util.IsTerminal(os.Stdin)); ok {
		t.Fatalf("a bare call without a terminal opens the editor in mode %q", mode)
	}
}

func TestWithoutHost(t *testing.T) {
	got := withoutHost([]string{"--host", "box", "--local", "--host=other", "key"})
	if want := []string{"--local", "key"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("withoutHost = %v, want %v", got, want)
	}
}

func TestPaddingCountsUTF16Units(t *testing.T) {
	if got := padUTF16("é", 3); got != "é  " {
		t.Fatalf("padUTF16 = %q", got)
	}
	if got := padUTF16("long", 2); got != "long" {
		t.Fatalf("padUTF16 = %q", got)
	}
	if got := unitsOf("😀"); got != 2 {
		t.Fatalf("unitsOf = %d", got)
	}
}

func TestQuotedAndIndentJSON(t *testing.T) {
	if got := quoted("a<b\"c"); got != `"a<b\"c"` {
		t.Fatalf("quoted = %s", got)
	}
	got := orchjson.TextIndent(map[string]any{"a": []int{1}}, "  ")
	if want := "{\n    \"a\": [\n      1\n    ]\n  }"; got != want {
		t.Fatalf("indentJSON = %q, want %q", got, want)
	}
}

func TestModelListRow(t *testing.T) {
	if got := modelListRow("picker", "pi", []string{"a", "b"}, "(none)"); got != "  picker (pi)         2: a, b\n" {
		t.Fatalf("modelListRow = %q", got)
	}
	if got := modelListRow("allowed", "pi", nil, "(all offered)"); got != "  allowed (pi)        (all offered)\n" {
		t.Fatalf("modelListRow = %q", got)
	}
}

func TestReadEntryNumber(t *testing.T) {
	var invocation cli.Invocation
	if got, err := readEntryNumber(invocation, " 2 "); err != nil || got != 2 {
		t.Fatalf("readEntryNumber = %d, %v", got, err)
	}
	for _, bad := range []string{"", "0", "-1", "1.5", "two"} {
		if _, err := readEntryNumber(invocation, bad); err == nil {
			t.Errorf("readEntryNumber(%q) accepted", bad)
		}
	}
}

func TestReadNotifyStates(t *testing.T) {
	if states, err := readNotifyStates(nil); states != nil || err != nil {
		t.Fatalf("an absent flag read %v, %v", states, err)
	}
	if _, err := readNotifyStates(&[]string{"nope"}[0]); err == nil {
		t.Fatal("an unknown state was accepted")
	}
	if _, err := readNotifyStates(&[]string{" , "}[0]); err == nil {
		t.Fatal("an empty list was accepted")
	}
}

func TestRejectUndeclaredFlags(t *testing.T) {
	given := map[string]any{"--url": "x", "--zzz": true, "--aaa": true}
	err := rejectUndeclaredFlags(given, []string{"url"})
	want := "Unknown flag --aaa, --zzz. This sink takes: --only --url."
	if err == nil || err.Error() != want {
		t.Fatalf("rejectUndeclaredFlags = %v, want %q", err, want)
	}
	if err := rejectUndeclaredFlags(map[string]any{"--url": "x"}, []string{"url"}); err != nil {
		t.Fatal(err)
	}
}

func TestSinkFieldsAreReadFromDeclaredFlags(t *testing.T) {
	given := map[string]any{"--url": "https://x", "--bare": true}
	if value, ok := sinkFieldValue(given, "url"); !ok || value != "https://x" {
		t.Fatalf("sinkFieldValue = %v, %v", value, ok)
	}
	if _, ok := sinkFieldValue(given, "bare"); ok {
		t.Fatal("a bare flag was read as a value")
	}
	picked := pickDeclaredFields([]string{"url", "missing"}, func(name string) (any, bool) { return sinkFieldValue(given, name) })
	if len(picked) != 1 || picked["url"] != "https://x" {
		t.Fatalf("pickDeclaredFields = %v", picked)
	}
	if names := fieldNames([]map[string]string{{"name": "url"}}); !reflect.DeepEqual(names, []string{"url"}) {
		t.Fatalf("fieldNames = %v", names)
	}
}

func TestPrintInstalledSkills(t *testing.T) {
	got := captureStdout(t, func() {
		printInstalledSkills(true, skillRoots{store: "/s", link: []string{"/a", "/b"}}, []string{"placed one"})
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
	got := captureStdout(t, func() { printPromptEntries(listed, "global") })
	want := "prompt entries  /p (global)\n\n  1. one\n     two\n"
	if got != want {
		t.Fatalf("printPromptEntries = %q, want %q", got, want)
	}
}
