package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestSeconds(t *testing.T) {
	cases := map[int64]string{0: "0s", 1499: "1s", 1500: "2s", 61000: "61s"}
	for ms, want := range cases {
		if got := seconds(ms); got != want {
			t.Errorf("seconds(%d) = %q, want %q", ms, got, want)
		}
	}
}

func TestContainsString(t *testing.T) {
	if !containsString([]string{"a", "b"}, "b") || containsString(nil, "a") {
		t.Fatal("containsString is wrong")
	}
}

func TestHeldBy(t *testing.T) {
	process := orchd.HostedProcess{Host: "h", Pid: 4}
	own := heldBy(LockRequest{Process: process})
	if !own(store.CommandLockRow{HostID: "h", Pid: 4}) || own(store.CommandLockRow{HostID: "h", Pid: 5}) {
		t.Fatal("a row is the caller's only when host, pid and token all match")
	}
}

func TestLockHandlersHaveTheirSignatures(t *testing.T) {
	var _ func(context.Context, *store.Store, LockSettings, LockRequest, lockPublish) (wire.CommandLockResult, error) = LockCommand
	var _ func(context.Context, *store.Store, orchd.HostedProcess) (wire.CommandUnlockResult, error) = UnlockCommand
}
