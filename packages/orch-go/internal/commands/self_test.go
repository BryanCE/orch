package commands_test

import (
	"bytes"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"math"
	"testing"

	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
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

func TestJsNumber(t *testing.T) {
	cases := []struct {
		text string
		want float64
		ok   bool
	}{{"", 0, true}, {" 12 ", 12, true}, {"1.5", 1.5, true}, {"0x10", 16, true}, {"abc", 0, false}, {"nan", 0, false}, {"-Infinity", math.Inf(-1), true}}
	for _, c := range cases {
		got, ok := wire.QueryNumber(c.text)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("wire.QueryNumber(%q) = %v, %v", c.text, got, ok)
		}
	}
}

func TestPrint(t *testing.T) {
	var buffer bytes.Buffer
	previous := commands.Stdout
	commands.Stdout = outputpkg.New(&buffer)
	defer func() { commands.Stdout = previous }()
	commands.Stdout.Print("hi")
	if buffer.String() != "hi" {
		t.Fatalf("got %q", buffer.String())
	}
}

func TestDaemonClientOf(t *testing.T) {
	got := commands.DaemonClientOf(types.Services{OrchDir: "/x"})
	if got.OrchDir != "/x" {
		t.Fatalf("got %v", got.OrchDir)
	}
}

func TestRegisteredId(t *testing.T) {
	if _, err := commands.RegisteredId(commands.CallerSelf{}); err == nil || err.Error() != "orch has no row for this caller; run orch whoami to register it." {
		t.Fatalf("got %v", err)
	}
	id := "abc"
	self := commands.CallerSelf{}
	self.Id = orchd.Some(id)
	if got, err := commands.RegisteredId(self); err != nil || got != "abc" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestRefuseNonOperatorOverride(t *testing.T) {
	err := commands.RefuseNonOperatorOverride(commands.CallerSelf{}, "--all")
	if err == nil || err.Error() != "--all is operator-only: a driving session may only touch agents it holds." {
		t.Fatalf("got %v", err)
	}
}
