package server_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fixedClock is the time every replay test runs at.
func fixedClock() time.Time { return time.UnixMilli(1000) }

func replayStore(t *testing.T) *store.Store {
	t.Helper()
	db, err := store.Open(context.Background(), t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })
	return db
}

// replayEvent is a closed event for one key, as the log stores it.
func replayEvent(t *testing.T, key string) types.NotifyEvent {
	t.Helper()
	union, err := orchd.NewNotifyEventClosed(orchd.NotifyEventClosed{Type: orchd.NotifyEventClosedTypeClosed, Key: key})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(union)
	if err != nil {
		t.Fatal(err)
	}
	var event types.NotifyEvent
	if err := json.Unmarshal(encoded, &event); err != nil {
		t.Fatal(err)
	}
	return event
}

// replayKey is the key of an event the log returned.
func replayKey(t *testing.T, event types.NotifyEvent) string {
	t.Helper()
	head, err := server.HeadOf(event)
	if err != nil {
		t.Fatal(err)
	}
	return head.Key
}

func TestEventLogIDJoinsStoreAndBuild(t *testing.T) {
	ctx := context.Background()
	db := replayStore(t)
	id, err := db.StoreID(ctx, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	got, err := server.EventLogID(ctx, db, "abc123", fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if got != id+"@abc123" {
		t.Fatalf("EventLogID = %q, want %q", got, id+"@abc123")
	}
}

func TestReplayBufferPushAndPlace(t *testing.T) {
	ctx := context.Background()
	db := replayStore(t)
	buffer := server.NewReplayBuffer(db, "boot", fixedClock)
	first, err := buffer.Push(ctx, replayEvent(t, "a"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := buffer.Push(ctx, replayEvent(t, "b"))
	if err != nil {
		t.Fatal(err)
	}
	if second.Seq != first.Seq+1 {
		t.Fatalf("sequence numbers %d then %d are not consecutive", first.Seq, second.Seq)
	}
	place, err := buffer.Place(ctx)
	if err != nil {
		t.Fatal(err)
	}
	log, err := server.EventLogID(ctx, db, "boot", fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if place.Seq != second.Seq || place.Log != log {
		t.Fatalf("Place = %+v, want seq %d in log %q", place, second.Seq, log)
	}
}

func TestReplayBufferResume(t *testing.T) {
	ctx := context.Background()
	db := replayStore(t)
	buffer := server.NewReplayBuffer(db, "boot", fixedClock)
	if _, err := buffer.Push(ctx, replayEvent(t, "a")); err != nil {
		t.Fatal(err)
	}
	if _, err := buffer.Push(ctx, replayEvent(t, "b")); err != nil {
		t.Fatal(err)
	}
	place, err := buffer.Place(ctx)
	if err != nil {
		t.Fatal(err)
	}
	from := orchd.EventLogPlace{Seq: 0, Log: place.Log}
	missed, ok, err := buffer.Resume(ctx, from, orchd.Optional[orchd.HostId]{})
	if err != nil || !ok {
		t.Fatalf("Resume from the start = ok %v err %v", ok, err)
	}
	if len(missed) != 2 || replayKey(t, missed[0].Event) != "a" || replayKey(t, missed[1].Event) != "b" {
		t.Fatalf("Resume returned %+v", missed)
	}
	caughtUp, ok, err := buffer.Resume(ctx, place, orchd.Optional[orchd.HostId]{})
	if err != nil || !ok || len(caughtUp) != 0 {
		t.Fatalf("Resume from the newest = %+v ok %v err %v", caughtUp, ok, err)
	}
}

func TestReplayBufferResumeRefusesAPlaceThatDoesNotContinue(t *testing.T) {
	ctx := context.Background()
	db := replayStore(t)
	buffer := server.NewReplayBuffer(db, "boot", fixedClock)
	if _, err := buffer.Push(ctx, replayEvent(t, "a")); err != nil {
		t.Fatal(err)
	}
	place, err := buffer.Place(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := buffer.Resume(ctx, orchd.EventLogPlace{Seq: place.Seq, Log: "another-log"}, orchd.Optional[orchd.HostId]{}); err != nil || ok {
		t.Fatalf("a place from another log resumed: ok %v err %v", ok, err)
	}
	if _, ok, err := buffer.Resume(ctx, orchd.EventLogPlace{Seq: place.Seq + 1, Log: place.Log}, orchd.Optional[orchd.HostId]{}); err != nil || ok {
		t.Fatalf("a place beyond the newest event resumed: ok %v err %v", ok, err)
	}
}

func TestReplayBufferResumeRefusesMoreThanOneWindow(t *testing.T) {
	ctx := context.Background()
	db := replayStore(t)
	buffer := server.NewReplayBuffer(db, "boot", fixedClock)
	for i := 0; i < server.ReplayWindow+2; i++ {
		if _, err := buffer.Push(ctx, replayEvent(t, "a")); err != nil {
			t.Fatal(err)
		}
	}
	place, err := buffer.Place(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := buffer.Resume(ctx, orchd.EventLogPlace{Seq: 0, Log: place.Log}, orchd.Optional[orchd.HostId]{}); err != nil || ok {
		t.Fatalf("a replay larger than the window resumed: ok %v err %v", ok, err)
	}
}
