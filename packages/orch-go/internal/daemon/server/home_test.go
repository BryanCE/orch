package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// listingHomes is a plexer's home role that lists the coordinates it is given and does nothing else.
type listingHomes struct{ coordinates []string }

func (l listingHomes) List(context.Context) ([]types.PlexerHome, error) {
	homes := make([]types.PlexerHome, 0, len(l.coordinates))
	for _, coordinate := range l.coordinates {
		homes = append(homes, types.PlexerHome{Coordinate: coordinate})
	}
	return homes, nil
}

func (listingHomes) Create(context.Context, types.HomeSubject, types.CreateHomeRequest) (types.CreatedHome[types.BackendHandle], error) {
	return types.CreatedHome[types.BackendHandle]{}, nil
}
func (listingHomes) Rename(context.Context, string, string) error { return nil }
func (listingHomes) Close(context.Context, string) error          { return nil }
func (listingHomes) Focus(context.Context, string) error          { return nil }

func TestHomeLabel(t *testing.T) {
	if got := server.HomeLabel("fleet"); got != "orch/fleet" {
		t.Fatalf("HomeLabel = %q, want orch/fleet", got)
	}
	if got := server.HomeLabel(""); got != "orch/" {
		t.Fatalf("HomeLabel of empty = %q, want orch/", got)
	}
}

// expectListedHandle fails the test unless ListedHomeHandle gives the wanted handle for the subject.
func expectListedHandle(ctx context.Context, t *testing.T, db *store.Store, subject types.HomeSubject, role types.SpaceHomeRole[types.BackendHandle], want orchd.Optional[string], label string) {
	t.Helper()
	handle, err := server.ListedHomeHandle(ctx, db, subject, "tmux", role)
	if err != nil || handle.Set != want.Set || (want.Set && handle.Value != want.Value) {
		t.Fatalf("%s: handle %v, err %v", label, handle, err)
	}
}

func TestListedHomeHandle(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(t.Context()); err != nil {
			t.Error(err)
		}
	}()
	subject := types.SpaceHome{Space: "space-1"}
	if err := db.InsertSpace(ctx, string(subject.Space), "work", "", 1); err != nil {
		t.Fatal(err)
	}
	expectListedHandle(ctx, t, db, subject, nil, orchd.Optional[string]{}, "with no home recorded")
	if err := db.RecordHome(ctx, subject, "tmux", "home-1", 2); err != nil {
		t.Fatal(err)
	}
	expectListedHandle(ctx, t, db, subject, nil, orchd.Some("home-1"), "with no role")
	expectListedHandle(ctx, t, db, subject, listingHomes{coordinates: []string{"home-1"}}, orchd.Some("home-1"), "with the home listed")
	expectListedHandle(ctx, t, db, subject, listingHomes{}, orchd.Optional[string]{}, "with the home closed")
	if handle, err := db.HomeHandle(ctx, subject, "tmux"); err != nil || handle.Set {
		t.Fatalf("the closed home's row stays: handle %v, err %v", handle, err)
	}
}

// refusingGuard is a guard whose approvals are always spent already.
type refusingGuard struct{ types.Guard }

func (refusingGuard) Spend(context.Context, types.GrantAction, orchd.Optional[string]) (bool, error) {
	return false, nil
}

func TestRecordSubjectHomeRefusesASpentApproval(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(t.Context()); err != nil {
			t.Error(err)
		}
	}()
	subject := types.SpaceHome{Space: "space-1"}
	if err := db.InsertSpace(ctx, string(subject.Space), "work", "", 1); err != nil {
		t.Fatal(err)
	}
	grant := types.GrantAction{Kind: types.GrantKind("open-home"), Params: map[string]string{}}
	err = server.RecordSubjectHome(ctx, db, refusingGuard{}, server.NewSubjectHomeRecord(subject, "tmux", "home-1", &grant, time.UnixMilli(0)))
	if err == nil {
		t.Fatal("a spent approval recorded a home")
	}
	if handle, err := db.HomeHandle(ctx, subject, "tmux"); err != nil || handle.Set {
		t.Fatalf("a refused approval left a home: handle %v, err %v", handle, err)
	}
	if err := server.RecordSubjectHome(ctx, db, refusingGuard{}, server.NewSubjectHomeRecord(subject, "tmux", "home-1", nil, time.UnixMilli(0))); err != nil {
		t.Fatalf("no grant should spend nothing: %v", err)
	}
	if handle, err := db.HomeHandle(ctx, subject, "tmux"); err != nil || !handle.Set || handle.Value != "home-1" {
		t.Fatalf("home not recorded: handle %v, err %v", handle, err)
	}
}
