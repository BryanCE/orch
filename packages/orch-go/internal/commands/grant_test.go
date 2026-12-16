package commands_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func terminalOf(isTerminal bool) commands.GrantTerminal {
	return commands.GrantTerminal{IsTerminal: func() bool { return isTerminal }, Confirm: func(string, bool) (bool, error) { return false, nil }}
}

func TestShownRequestNamesAForeignHost(t *testing.T) {
	local := commands.ListedRequest{Id: "g1"}
	far := "far"
	remote := commands.ListedRequest{Id: "g1", Host: orchd.Some(far)}
	if strings.Contains(commands.ShownRequest(local), "on host") {
		t.Fatal("a local request names no host")
	}
	if got := commands.ShownRequest(remote); !strings.HasSuffix(got, "\n    on host    far") {
		t.Fatalf("got %q", got)
	}
}

func TestRequestsToReview(t *testing.T) {
	requests := []commands.ListedRequest{{Id: "a"}, {Id: "b"}}
	all, err := commands.RequestsToReview(terminalOf(true), requests, nil)
	if err != nil || len(all) != 2 {
		t.Fatalf("all = %v, %v", all, err)
	}
	named := "b"
	one, err := commands.RequestsToReview(terminalOf(true), requests, &named)
	if err != nil || len(one) != 1 || one[0].Id != "b" {
		t.Fatalf("one = %v, %v", one, err)
	}
	missing := "z"
	if _, err := commands.RequestsToReview(terminalOf(true), requests, &missing); err == nil || err.Error() != "no pending request z; 'orch grant list' shows what is waiting." {
		t.Fatalf("err = %v", err)
	}
	if _, err := commands.RequestsToReview(terminalOf(false), requests, nil); err == nil || !strings.HasPrefix(err.Error(), "approving needs a terminal") {
		t.Fatalf("err = %v", err)
	}
}

func TestCmdGrantRefusesStrayWords(t *testing.T) {
	for _, args := range [][]string{{"test", "extra"}, {"list", "extra"}, {"a", "b"}} {
		err := commands.CmdGrant(context.Background(), types.Services{Now: func() time.Time { return time.UnixMilli(0) }}, args, terminalOf(true))
		if err == nil || !strings.HasPrefix(err.Error(), "usage: orch grant") {
			t.Fatalf("%v: err = %v", args, err)
		}
	}
}

func TestTestSignatureNeedsATerminal(t *testing.T) {
	err := commands.TestSignature(context.Background(), types.DaemonClient{}, terminalOf(false))
	if err == nil || err.Error() != "orch grant test asks for your PIN: run it in your own terminal." {
		t.Fatalf("err = %v", err)
	}
}
