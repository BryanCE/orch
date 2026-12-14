package commands

import (
	"bytes"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"math"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestJSONStringify(t *testing.T) {
	if got := orchjson.Text(map[string]string{"a": "<b>"}, false); got != `{"a":"<b>"}` {
		t.Fatalf("compact: %s", got)
	}
	if got := orchjson.Text([]int{1}, true); got != "[\n  1\n]" {
		t.Fatalf("pretty: %s", got)
	}
}

func TestLogFieldsEncodesEachValue(t *testing.T) {
	fields := orchlog.Fields(map[string]any{"count": 0, "name": "x"})
	if string(fields["count"]) != "0" || string(fields["name"]) != `"x"` {
		t.Fatalf("fields: %v", fields)
	}
}

func TestJsNumber(t *testing.T) {
	cases := []struct {
		text string
		want float64
		ok   bool
	}{{"", 0, true}, {" 12 ", 12, true}, {"1.5", 1.5, true}, {"0x10", 16, true}, {"abc", 0, false}, {"nan", 0, false}, {"-Infinity", math.Inf(-1), true}}
	for _, c := range cases {
		got, ok := JsNumber(c.text)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("JsNumber(%q) = %v, %v", c.text, got, ok)
		}
	}
}

func TestIsSafeInteger(t *testing.T) {
	if !IsSafeInteger(3) || IsSafeInteger(1.5) || IsSafeInteger(math.NaN()) || IsSafeInteger(math.Inf(1)) || IsSafeInteger(9007199254740992) {
		t.Fatal("IsSafeInteger")
	}
}

func TestWriteStdout(t *testing.T) {
	var buffer bytes.Buffer
	previous := Stdout
	Stdout = &buffer
	defer func() { Stdout = previous }()
	WriteStdout("hi")
	if buffer.String() != "hi" {
		t.Fatalf("got %q", buffer.String())
	}
}

func TestDaemonClientOf(t *testing.T) {
	got := DaemonClientOf(types.Services{OrchDir: "/x"})
	if got.OrchDir != "/x" {
		t.Fatalf("got %v", got.OrchDir)
	}
}

func TestRegisteredId(t *testing.T) {
	if _, err := RegisteredId(CallerSelf{}); err == nil || err.Error() != "orch has no row for this caller; run orch whoami to register it." {
		t.Fatalf("got %v", err)
	}
	id := "abc"
	self := CallerSelf{}
	self.Id = &id
	if got, err := RegisteredId(self); err != nil || got != "abc" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestRefuseNonOperatorOverride(t *testing.T) {
	err := RefuseNonOperatorOverride(CallerSelf{}, "--all")
	if err == nil || err.Error() != "--all is operator-only: a driving session may only touch agents it holds." {
		t.Fatalf("got %v", err)
	}
}
