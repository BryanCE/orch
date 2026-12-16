package verbs_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
)

func capture(t *testing.T) *strings.Builder {
	t.Helper()
	var out strings.Builder
	saved := commands.Stdout
	commands.Stdout = outputpkg.New(&out)
	t.Cleanup(func() { commands.Stdout = saved })
	return &out
}

func TestWriteEmptyOrJson(t *testing.T) {
	out := capture(t)
	if !verbs.WriteEmptyOrJson([]string{}, false, "none") || out.String() != "none\n" {
		t.Fatalf("empty text: %q", out.String())
	}
	out.Reset()
	if !verbs.WriteEmptyOrJson([]string{}, true, "none") || out.String() != "[]\n" {
		t.Fatalf("empty json: %q", out.String())
	}
	out.Reset()
	if verbs.WriteEmptyOrJson([]string{"a"}, false, "none") || out.String() != "" {
		t.Fatalf("rows, no json: %q", out.String())
	}
	if !verbs.WriteEmptyOrJson([]string{"a"}, true, "none") || out.String() != "[\n  \"a\"\n]\n" {
		t.Fatalf("rows, json: %q", out.String())
	}
	out.Reset()
	jsonValue, err := json.Marshal(map[string]int{"n": 1})
	if err != nil {
		t.Fatal(err)
	}
	if !verbs.WriteEmptyOrJson([]string{"a"}, true, "none", jsonValue) || out.String() != "{\n  \"n\": 1\n}\n" {
		t.Fatalf("rows, given json value: %q", out.String())
	}
}

func TestRequiredWord(t *testing.T) {
	invocation := cli.Invocation{Positional: []string{"a", ""}}
	if word, err := verbs.RequiredWord(invocation, 0); err != nil || word != "a" {
		t.Fatalf("got %q, %v", word, err)
	}
	if _, err := verbs.RequiredWord(invocation, 1); err == nil {
		t.Fatal("an empty word is a usage error")
	}
	if _, err := verbs.RequiredWord(invocation, 2); err == nil {
		t.Fatal("a missing word is a usage error")
	}
}

func TestReadSplitAndZoom(t *testing.T) {
	split, err := verbs.ReadSplit(cli.Invocation{Flags: cli.ParsedFlags{Singles: map[string]string{"--split": "down"}}})
	if err != nil || split != "down" {
		t.Fatalf("got %v, %v", split, err)
	}
	if split, err := verbs.ReadSplit(cli.Invocation{Flags: cli.ParsedFlags{}}); err != nil || split != "" {
		t.Fatalf("got %v, %v", split, err)
	}
	if _, err := verbs.ReadSplit(cli.Invocation{Flags: cli.ParsedFlags{Singles: map[string]string{"--split": "up"}}}); err == nil || !strings.HasPrefix(err.Error(), `--split takes right or down, not "up"`) {
		t.Fatalf("got %v", err)
	}
	mode, err := verbs.ReadZoomMode(cli.Invocation{Flags: cli.ParsedFlags{Switches: map[string]bool{"--no-zoom": true}}})
	if err != nil || mode != "off" {
		t.Fatalf("got %q, %v", mode, err)
	}
	mode, err = verbs.ReadZoomMode(cli.Invocation{Flags: cli.ParsedFlags{}})
	if err != nil || mode != "toggle" {
		t.Fatalf("got %q, %v", mode, err)
	}
	if _, err := verbs.ReadZoomMode(cli.Invocation{Flags: cli.ParsedFlags{Switches: map[string]bool{"--zoom": true, "--no-zoom": true}}}); err == nil {
		t.Fatal("contradicting flags are a usage error")
	}
}

func TestNumberText(t *testing.T) {
	three := 3.0
	if verbs.NumberText(orchd.Optional[float64]{}) != "-" || verbs.NumberText(orchd.Some(three)) != "3" {
		t.Fatal("numberText is wrong")
	}
}

func TestTabActionRequest(t *testing.T) {
	request, err := verbs.NewTabAction("rename", "t", "l").Request()
	if err != nil {
		t.Fatal(err)
	}
	variant, err := request.Variant()
	if err != nil {
		t.Fatal(err)
	}
	switch rename := variant.(type) {
	case orchd.TabActionRename:
		if rename.Label != "l" || rename.Target != "t" {
			t.Fatalf("got %+v", rename)
		}
	case orchd.TabActionClose, orchd.TabActionFocus, orchd.TabActionList, orchd.TabActionNew:
		t.Fatalf("got %+v, want a rename", variant)
	}
	closing, err := verbs.NewTabAction("close", "t", "").Request()
	if err != nil {
		t.Fatal(err)
	}
	if kind, err := closing.Kind(); err != nil || kind != orchd.TabActionKindClose {
		t.Fatalf("close is %q, %v", kind, err)
	}
	if _, err := verbs.NewTabAction("other", "", "").Request(); err == nil {
		t.Fatal("an unknown tab verb must refuse")
	}
}

func TestRenderPaneAnswer(t *testing.T) {
	out := capture(t)
	verbs.RenderPaneAnswer(verbs.PaneAnswer{Reason: "no-pane", Text: "no pane"}, false)
	verbs.RenderPaneAnswer(verbs.PaneAnswer{Reason: "no-pane", Text: "no pane"}, true)
	want := "no pane\n" + `{"outcome":"answer","reason":"no-pane","text":"no pane"}` + "\n"
	if out.String() != want {
		t.Fatalf("got %q", out.String())
	}
}
