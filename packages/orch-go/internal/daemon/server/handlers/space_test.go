package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeHomeRole is a plexer's space home role that does nothing.
type fakeHomeRole struct{}

func (fakeHomeRole) List(context.Context) ([]types.PlexerHome, error) { return nil, nil }
func (fakeHomeRole) Create(context.Context, types.HomeSubject, types.CreateHomeRequest) (types.CreatedHome[types.BackendHandle], error) {
	return types.CreatedHome[types.BackendHandle]{}, nil
}
func (fakeHomeRole) Rename(context.Context, string, string) error { return nil }
func (fakeHomeRole) Close(context.Context, string) error          { return nil }
func (fakeHomeRole) Focus(context.Context, string) error          { return nil }

func TestDrivableHomeNeedsRoleAndCoordinate(t *testing.T) {
	coordinate := "w1"
	if _, _, ok := handlers.XDrivableHome(nil, orchd.SpaceListing{Home: orchd.Some(coordinate)}); ok {
		t.Error("a plexer without a home role drove a home")
	}
	if _, _, ok := handlers.XDrivableHome(fakeHomeRole{}, orchd.SpaceListing{}); ok {
		t.Error("a space with no recorded coordinate was driven")
	}
	role, got, ok := handlers.XDrivableHome(fakeHomeRole{}, orchd.SpaceListing{Home: orchd.Some(coordinate)})
	if !ok || role == nil || got != "w1" {
		t.Errorf("drivableHome = %v, %q, %v", role, got, ok)
	}
}
