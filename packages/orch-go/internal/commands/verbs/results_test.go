package verbs_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHumanResult(t *testing.T) {
	if got := verbs.HumanResult(json.RawMessage(`"plain"`)); got != "plain" {
		t.Fatalf("string: %q", got)
	}
	if got := verbs.HumanResult(json.RawMessage(`{"text":"said"}`)); got != "said" {
		t.Fatalf("text: %q", got)
	}
	if got := verbs.HumanResult(json.RawMessage(`{"n":1}`)); got != `{"n":1}` {
		t.Fatalf("json: %q", got)
	}
}

func TestLastItems(t *testing.T) {
	items := []string{"a", "b", "c"}
	if got := verbs.LastItems(items, 2); strings.Join(got, "") != "bc" {
		t.Fatalf("two: %v", got)
	}
	if got := verbs.LastItems(items, 0); len(got) != 3 {
		t.Fatalf("zero keeps all: %v", got)
	}
	if got := verbs.LastItems(items, 9); len(got) != 3 {
		t.Fatalf("more than there are: %v", got)
	}
	if got := verbs.LastItems(items, -1); len(got) != 2 {
		t.Fatalf("negative skips from the front: %v", got)
	}
}

func TestFormatViewModel(t *testing.T) {
	if got := verbs.FormatViewModel(orchd.SessionView{}, "-"); got != "-" {
		t.Fatalf("fallback: %q", got)
	}
	model, provider, thinking := "m", "p", "high"
	view := orchd.SessionView{Model: model, Provider: provider, Thinking: thinking}
	if got := verbs.FormatViewModel(view, "-"); got != "p/m:high" {
		t.Fatalf("full: %q", got)
	}
}

func TestFormatViewTokens(t *testing.T) {
	if got := verbs.FormatViewTokens(nil); got != "in 0 / out 0 / cacheR 0 / cacheW 0" {
		t.Fatalf("nil: %q", got)
	}
	input, output := 5.0, 2.5
	if got := verbs.FormatViewTokens(&orchd.TokenTotals{Input: orchd.Some(input), Output: orchd.Some(output)}); got != "in 5 / out 2.5 / cacheR 0 / cacheW 0" {
		t.Fatalf("record: %q", got)
	}
}

func TestTailLastText(t *testing.T) {
	if got := verbs.TailLastText(orchd.SessionView{}, 2); got != "(no session text)" {
		t.Fatalf("none: %q", got)
	}
	text := "a\r\nb\nc"
	if got := verbs.TailLastText(orchd.SessionView{LastText: text}, 2); got != "b\nc" {
		t.Fatalf("tail: %q", got)
	}
}

func TestTailEntriesEmpty(t *testing.T) {
	if got := verbs.TailEntries(nil, 5); got != "(no entries)" {
		t.Fatalf("got %q", got)
	}
}

func TestPrintResults(t *testing.T) {
	var buf bytes.Buffer
	out := output.New(&buf)
	var payload orchd.JsonValue
	if err := json.Unmarshal([]byte(`"done"`), &payload); err != nil {
		t.Fatal(err)
	}
	found := verbs.EntryOf(verbs.HostedResult{Lookup: types.FoundResultLookup{Source: types.ResultSourceHistory, Payload: payload}}, "a")
	missing := verbs.EntryOf(verbs.MissingResult("gone"), "b")
	err := verbs.PrintResults(out, []verbs.ResultEntry{found, missing}, false)
	var status commands.ExitStatus
	if !errors.As(err, &status) || status != commands.ExitStatus(orchd.ExitCodeFailure) {
		t.Fatalf("status: %v", err)
	}
	want := "== a\n(result from run history)\ndone\n== b\nerror: gone\n"
	if buf.String() != want {
		t.Fatalf("got %q", buf.String())
	}
	if err := verbs.PrintResults(out, []verbs.ResultEntry{missing}, false); err == nil || err.Error() != "gone" {
		t.Fatalf("single missing: %v", err)
	}
}

func TestJSONEntry(t *testing.T) {
	missing := verbs.EntryOf(verbs.MissingResult("gone"), "b")
	encoded, err := verbs.JsonEntry(missing)
	if err != nil {
		t.Fatal(err)
	}
	if got := orchjson.Text(encoded, false); got != `{"target":"b","host":null,"error":"gone"}` {
		t.Fatalf("got %s", got)
	}
}

func TestOrDashAndIsoTime(t *testing.T) {
	empty := ""
	if verbs.OrDash(orchd.Optional[string]{}) != "-" || verbs.OrDash(orchd.Some(empty)) != "-" {
		t.Fatal("orDash")
	}
	if got := verbs.IsoTime(0); got != "1970-01-01T00:00:00.000Z" {
		t.Fatalf("isoTime: %s", got)
	}
}

func TestHeadlessSessionText(t *testing.T) {
	var buf bytes.Buffer
	out := output.New(&buf)
	verbs.WriteSessionText(out, orchd.Optional[string]{}, "/s", nil)
	want := "path:    /s\nexists:  false\nentries: 0\nturns:   0\ncost:    $0.0000\ntokens:  in 0 / out 0 / cacheR 0 / cacheW 0\nmodel:   (none)\n"
	if buf.String() != want {
		t.Fatalf("got %q", buf.String())
	}
}

func TestRequireSessionTarget(t *testing.T) {
	if _, err := commands.FirstPositional(cli.Invocation{}); err == nil {
		t.Fatal("expected usage error")
	}
}
