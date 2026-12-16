// orch's own grouping, written by orchd. A space is user-created, optional and
// named by orch; a plexer may additionally HOLD it as a home. orchd drives the home in the
// caller's plexer, which runs on this machine, and writes the rows that record it.
package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// listingOf is a space with the home coordinate ONE plexer holds for it: a home recorded in
// another plexer is not the caller's to drive, so it reads as none.
func listingOf(ctx context.Context, db *store.Store, space orchd.SpaceRow, plexerID types.BackendId) (orchd.SpaceListing, error) {
	home, err := db.HomeHandle(ctx, types.SpaceHome{Space: types.SpaceId(space.Id)}, plexerID)
	if err != nil {
		return orchd.SpaceListing{}, err
	}
	return orchd.SpaceListing{Id: space.Id, Name: space.Name, Home: home}, nil
}

// SpaceListing is one space, with the home the given plexer holds for it.
func SpaceListing(ctx context.Context, db *store.Store, target string, plexerID types.BackendId) (orchd.SpaceListing, error) {
	space, err := db.FindSpace(ctx, target)
	if err != nil {
		return orchd.SpaceListing{}, err
	}
	return listingOf(ctx, db, space, plexerID)
}

// homePlexer is the plexer the caller works in, which settings name, and its home role when it
// composes one.
func homePlexer(ctx context.Context, state *server.DaemonState) (types.BackendId, types.SpaceHomeRole[types.BackendHandle], error) {
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return "", nil, err
	}
	backend, err := spawn.SelectBackend(ctx, state.Backends, "", settings)
	if err != nil {
		return "", nil, err
	}
	var home types.SpaceHomeRole[types.BackendHandle]
	if role := backend.Roles().SpaceHome; role != nil {
		home = *role
	}
	return backend.ID(), home, nil
}

// drivableHome is the home a recorded coordinate names, when this plexer composes the role that
// opened it.
func drivableHome(home types.SpaceHomeRole[types.BackendHandle], space orchd.SpaceListing) (types.SpaceHomeRole[types.BackendHandle], string, bool) {
	if home == nil || !space.Home.Set {
		return nil, "", false
	}
	return home, space.Home.Value, true
}

// SpaceListings lists every space with the home the caller's plexer holds for it.
func SpaceListings(ctx context.Context, state *server.DaemonState) (wire.SpacesResult, error) {
	db := state.Store.Get()
	plexerID, _, err := homePlexer(ctx, state)
	if err != nil {
		return wire.SpacesResult{}, err
	}
	rows, err := db.ListSpaces(ctx)
	if err != nil {
		return wire.SpacesResult{}, err
	}
	spaces := []orchd.SpaceListing{}
	for _, row := range rows {
		listing, err := listingOf(ctx, db, row, plexerID)
		if err != nil {
			return wire.SpacesResult{}, err
		}
		spaces = append(spaces, listing)
	}
	return wire.SpacesResult{Spaces: spaces}, nil
}

// CreateSpace makes a space. The spaces row lands FIRST: the home row's foreign key names it. The
// home is part of what was asked for, so its failure fails the whole create.
func CreateSpace(ctx context.Context, state *server.DaemonState, params wire.SpaceCreateParams) (wire.SpaceCreateResult, error) {
	db := state.Store.Get()
	taken, err := db.SpaceNameTaken(ctx, params.Name, nil)
	if err != nil {
		return wire.SpaceCreateResult{}, err
	}
	if taken {
		return wire.SpaceCreateResult{}, fmt.Errorf("A space named %q already exists.", params.Name)
	}
	id, err := shared.MintAgentId()
	if err != nil {
		return wire.SpaceCreateResult{}, err
	}
	if err := db.InsertSpace(ctx, id, params.Name, types.AgentId(params.Actor), state.Clock().UnixMilli()); err != nil {
		return wire.SpaceCreateResult{}, err
	}
	plexerID, home, err := homePlexer(ctx, state)
	if err != nil {
		return wire.SpaceCreateResult{}, err
	}
	if home == nil {
		return wire.SpaceCreateResult{Id: id, Name: params.Name, Home: orchd.SpaceHomeCreateNone}, nil
	}
	_, err = server.OpenHome(ctx, state, types.OpenHomeRequest{
		Services: types.DaemonContext{OrchDir: state.Directory, Settings: state.Services.Settings, Logger: state.Services.Logger, Now: state.Clock},
		Subject:  types.SpaceHome{Space: types.SpaceId(id)},
		PlexerId: plexerID,
		Home:     home,
		Cwd:      params.Cwd,
		Label:    params.Name,
		Actor:    orchd.NonEmpty(params.Actor),
	})
	if err != nil {
		return wire.SpaceCreateResult{}, err
	}
	return wire.SpaceCreateResult{Id: id, Name: params.Name, Home: orchd.SpaceHomeCreateCreated}, nil
}

// RenameSpace renames a space. orch's name is orch's own write and commits first; plexer chrome is
// a separate action whose failure never rewrites whether the rename happened. The home keeps
// orch's MARK.
func RenameSpace(ctx context.Context, state *server.DaemonState, params wire.SpaceRenameParams) (wire.SpaceRenameResult, error) {
	db := state.Store.Get()
	space, err := db.FindSpace(ctx, params.Target)
	if err != nil {
		return wire.SpaceRenameResult{}, err
	}
	exceptID := types.SpaceId(space.Id)
	taken, err := db.SpaceNameTaken(ctx, params.Name, &exceptID)
	if err != nil {
		return wire.SpaceRenameResult{}, err
	}
	if taken {
		return wire.SpaceRenameResult{}, fmt.Errorf("A space named %q already exists.", params.Name)
	}
	if err := db.RenameSpaceRow(ctx, space.Id, params.Name); err != nil {
		return wire.SpaceRenameResult{}, err
	}
	plexerID, plexerHome, err := homePlexer(ctx, state)
	if err != nil {
		return wire.SpaceRenameResult{}, err
	}
	renamed, err := listingOf(ctx, db, orchd.SpaceRow{Id: space.Id, Name: params.Name}, plexerID)
	if err != nil {
		return wire.SpaceRenameResult{}, err
	}
	outcome := orchd.SpaceHomeRenameNone
	if role, coordinate, ok := drivableHome(plexerHome, renamed); ok {
		if err := role.Rename(ctx, coordinate, server.HomeLabel(params.Name)); err != nil {
			return wire.SpaceRenameResult{}, err
		}
		outcome = orchd.SpaceHomeRenameRenamed
	}
	return wire.SpaceRenameResult{Id: space.Id, Name: params.Name, PreviousName: space.Name, Home: outcome}, nil
}

// DeleteSpace deletes a space. Nobody moves the wall out from under someone else's agents: an
// occupied space stays, and no plexer window closes for it.
func DeleteSpace(ctx context.Context, state *server.DaemonState, params wire.SpaceDeleteParams) (wire.SpaceDeleteResult, error) {
	db := state.Store.Get()
	plexerID, plexerHome, err := homePlexer(ctx, state)
	if err != nil {
		return wire.SpaceDeleteResult{}, err
	}
	found, err := db.FindSpace(ctx, params.Target)
	if err != nil {
		return wire.SpaceDeleteResult{}, err
	}
	space, err := listingOf(ctx, db, found, plexerID)
	if err != nil {
		return wire.SpaceDeleteResult{}, err
	}
	occupied, err := db.SpaceOccupied(ctx, space.Id)
	if err != nil {
		return wire.SpaceDeleteResult{}, err
	}
	if occupied {
		return wire.SpaceDeleteResult{}, fmt.Errorf("Space %q is not empty; move its agents out first.", space.Name)
	}
	if err := db.ClearHome(ctx, types.SpaceHome{Space: types.SpaceId(space.Id)}); err != nil {
		return wire.SpaceDeleteResult{}, err
	}
	if err := db.DeleteSpaceRow(ctx, space.Id); err != nil {
		return wire.SpaceDeleteResult{}, err
	}
	outcome := orchd.SpaceHomeDeleteNone
	if role, coordinate, ok := drivableHome(plexerHome, space); ok {
		if err := role.Close(ctx, coordinate); err != nil {
			return wire.SpaceDeleteResult{}, err
		}
		outcome = orchd.SpaceHomeDeleteClosed
	}
	return wire.SpaceDeleteResult{Id: space.Id, Name: space.Name, Home: outcome}, nil
}

// FocusSpace focuses a space's home. Only focus genuinely needs the home, so only focus is
// answered with an absence, naming the space and the verb.
func FocusSpace(ctx context.Context, state *server.DaemonState, params wire.SpaceFocusParams) (wire.SpaceFocusResult, error) {
	db := state.Store.Get()
	plexerID, plexerHome, err := homePlexer(ctx, state)
	if err != nil {
		return wire.SpaceFocusResult{}, err
	}
	space, err := SpaceListing(ctx, db, params.Target, plexerID)
	if err != nil {
		return wire.SpaceFocusResult{}, err
	}
	role, coordinate, ok := drivableHome(plexerHome, space)
	if !ok {
		return orchd.NewSpaceFocusResultAnswer(orchd.EnvironmentAnswer{Outcome: orchd.EnvironmentAnswerOutcomeAnswer, Reason: orchd.EnvironmentAnswerReasonNoEnvironmentRole, Text: fmt.Sprintf("%s has no home in this environment; focus does not apply.", space.Name)})
	}
	if err := role.Focus(ctx, coordinate); err != nil {
		return wire.SpaceFocusResult{}, err
	}
	return orchd.NewSpaceFocusResultFocused(orchd.SpaceFocusResultFocused{Outcome: orchd.Focused, Space: orchd.SpaceRow{Id: space.Id, Name: space.Name}})
}
