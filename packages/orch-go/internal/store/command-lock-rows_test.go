package store_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// checkCommandLockCall runs the Go function that one recorded call names, and compares its result with the call.

// writeCommandLockRows takes and releases command locks through the Go writers in a fresh store, and returns its directory.

func TestReleaseCommandLocksReturnsItsPatterns(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })
	token := "token-a"
	if err := db.TakeCommandLocks(ctx, []store.CommandLockRow{
		{Pattern: "*.ts", HostID: "host-a", Pid: 101, StartToken: orchd.Some(token), Command: "test", AcquiredAt: 10},
		{Pattern: "*.go", HostID: "host-a", Pid: 101, StartToken: orchd.Some(token), Command: "vet", AcquiredAt: 10},
		{Pattern: "*.md", HostID: "host-b", Pid: 202, Command: "lint", AcquiredAt: 20},
	}, nil); err != nil {
		t.Fatal(err)
	}
	released, err := db.ReleaseCommandLocks(ctx, orchd.HostedProcess{Host: orchd.HostId("host-a"), Pid: 101, StartToken: orchd.Some(token)})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(released)
	if want := []string{"*.go", "*.ts"}; !slices.Equal(released, want) {
		t.Fatalf("ReleaseCommandLocks = %v, want %v", released, want)
	}
	left, err := db.SelectAllCommandLocks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0].Pattern != "*.md" {
		t.Fatalf("rows left after release = %+v, want only *.md", left)
	}
}
