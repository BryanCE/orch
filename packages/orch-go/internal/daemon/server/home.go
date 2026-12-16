// A plexer home for orch's own structure. orchd drives the caller's plexer, which runs on this
// machine, and records the coordinate it hands back in the same breath.
package server

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// orchHomeLabel is the mark every home orch opens carries: allowable, but never unmarked.
// Without it a fleet's home is indistinguishable from the human's own panes and
// its agents read as random agents with no discoverable origin.
const orchHomeLabel = "orch"

// HomeLabel is the label orch asks a plexer to put on a home it opens for itself.
func HomeLabel(name string) string {
	return orchHomeLabel + "/" + name
}

// OpenHome opens a plexer home for one space or pack and records its coordinate. A home
// opened on a human's approval spends that approval here, by `actor`, before the record, so a spent approval never records a second home.
//
// Returns the home as the plexer created it: coordinate, root group and root
// place. The coordinate is for orch to STORE and to hand back to the plexer,
// never to display and never to use as an orch id.
func OpenHome(ctx context.Context, state *DaemonState, request types.OpenHomeRequest) (types.CreatedHome[types.BackendHandle], error) {
	label := HomeLabel(request.Label)
	created, err := request.Home.Create(ctx, request.Subject, types.CreateHomeRequest{Cwd: request.Cwd, Label: orchd.Some(label), Env: request.Env})
	if err != nil {
		return types.CreatedHome[types.BackendHandle]{}, err
	}
	settings, err := request.Services.Settings.Current()
	if err != nil {
		return types.CreatedHome[types.BackendHandle]{}, err
	}
	guard, err := GuardOf(ctx, state, settings.Grants)
	if err != nil {
		return types.CreatedHome[types.BackendHandle]{}, err
	}
	err = recordSubjectHome(ctx, state.Store.Get(), guard, subjectHomeRecord{
		subject: request.Subject, plexerID: request.PlexerId, handle: created.Coordinate, grant: request.Grant, actor: request.Actor,
		at: state.Clock(),
	})
	if err != nil {
		return types.CreatedHome[types.BackendHandle]{}, err
	}
	return created, nil
}

// ListedHomeHandle is the recorded home coordinate the plexer still lists. A home the human closed
// from the plexer side leaves its row open; that row is dropped here so the
// subject is owed a fresh home instead of a spawn into a coordinate that is gone.
func ListedHomeHandle(ctx context.Context, db *store.Store, subject types.HomeSubject, plexerID types.BackendId, role types.SpaceHomeRole[types.BackendHandle]) (orchd.Optional[string], error) {
	handle, err := db.HomeHandle(ctx, subject, plexerID)
	if err != nil || !handle.Set {
		return orchd.Optional[string]{}, err
	}
	if role == nil {
		return orchd.Some(handle.Value), nil
	}
	homes, err := role.List(ctx)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	for _, home := range homes {
		if home.Coordinate == handle.Value {
			return orchd.Some(handle.Value), nil
		}
	}
	return orchd.Optional[string]{}, db.ClearHome(ctx, subject)
}

// subjectHomeRecord is a home the caller's plexer opened, and the approval it opened on.
type subjectHomeRecord struct {
	subject  types.HomeSubject
	plexerID types.BackendId
	handle   string
	grant    *types.GrantAction
	actor    orchd.Optional[string]
	at       time.Time
}

// recordSubjectHome records a home the caller's plexer opened. A home opened on a human's approval spends that
// approval here, by `actor`, before the record, so a home that never opened costs no grant and a retry
// finds the approval unspent.
func recordSubjectHome(ctx context.Context, db *store.Store, guard types.Guard, record subjectHomeRecord) error {
	if record.grant != nil {
		spent, err := guard.Spend(ctx, *record.grant, record.actor)
		if err != nil {
			return err
		}
		if !spent {
			return errors.New("the approval to open this home was already spent by another spawn; run the spawn again to ask for a new one")
		}
	}
	return db.RecordHome(ctx, record.subject, record.plexerID, record.handle, record.at.UnixMilli())
}
