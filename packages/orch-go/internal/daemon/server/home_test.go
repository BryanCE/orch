package server

import (
	"context"
	"testing"
	"time"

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
	if got := HomeLabel("fleet"); got != "orch/fleet" {
		t.Fatalf("HomeLabel = %q, want orch/fleet", got)
	}
	if got := HomeLabel(""); got != "orch/" {
		t.Fatalf("HomeLabel of empty = %q, want orch/", got)
	}
}

func TestListedHomeHandle(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	subject := types.HomeSubject{Kind: types.HomeSubjectSpace, ID: "space-1"}
	if err := db.InsertSpace(ctx, subject.ID, "work", "", 1); err != nil {
		t.Fatal(err)
	}
	if handle, err := ListedHomeHandle(ctx, db, subject, "tmux", nil); err != nil || handle.Set {
		t.Fatalf("with no home recorded: handle %v, err %v", handle, err)
	}
	if err := db.RecordHome(ctx, subject, "tmux", "home-1", 2); err != nil {
		t.Fatal(err)
	}
	if handle, err := ListedHomeHandle(ctx, db, subject, "tmux", nil); err != nil || handle != orchd.Some("home-1") {
		t.Fatalf("with no role: handle %v, err %v", handle, err)
	}
	if handle, err := ListedHomeHandle(ctx, db, subject, "tmux", listingHomes{coordinates: []string{"home-1"}}); err != nil || handle != orchd.Some("home-1") {
		t.Fatalf("with the home listed: handle %v, err %v", handle, err)
	}
	if handle, err := ListedHomeHandle(ctx, db, subject, "tmux", listingHomes{}); err != nil || handle.Set {
		t.Fatalf("with the home closed: handle %v, err %v", handle, err)
	}
	if handle, err := db.HomeHandle(ctx, subject, "tmux"); err != nil || handle.Set {
		t.Fatalf("the closed home's row stays: handle %v, err %v", handle.Pointer(), err)
	}
}

// refusingGuard is a guard whose approvals are always spent already.
type refusingGuard struct{ types.Guard }

func (refusingGuard) Spend(context.Context, types.GrantAction, orchd.Optional[string]) (bool, error) {
	return false, nil
}

func TestRecordSubjectHomeRefusesASpentApproval(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	subject := types.HomeSubject{Kind: types.HomeSubjectSpace, ID: "space-1"}
	if err := db.InsertSpace(ctx, subject.ID, "work", "", 1); err != nil {
		t.Fatal(err)
	}
	grant := types.GrantAction{Kind: types.GrantKind("open-home"), Params: map[string]string{}}
	err = recordSubjectHome(ctx, db, refusingGuard{}, subjectHomeRecord{subject: subject, plexerID: "tmux", handle: "home-1", grant: &grant, at: time.UnixMilli(0)})
	if err == nil {
		t.Fatal("a spent approval recorded a home")
	}
	if handle, err := db.HomeHandle(ctx, subject, "tmux"); err != nil || handle.Set {
		t.Fatalf("a refused approval left a home: handle %v, err %v", handle.Pointer(), err)
	}
	if err := recordSubjectHome(ctx, db, refusingGuard{}, subjectHomeRecord{subject: subject, plexerID: "tmux", handle: "home-1", at: time.UnixMilli(0)}); err != nil {
		t.Fatalf("no grant should spend nothing: %v", err)
	}
	if handle, err := db.HomeHandle(ctx, subject, "tmux"); err != nil || !handle.Set || handle.Value != "home-1" {
		t.Fatalf("home not recorded: handle %v, err %v", handle.Pointer(), err)
	}
}
