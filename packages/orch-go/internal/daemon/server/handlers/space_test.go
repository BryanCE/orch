package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// fakeHomeRole is a plexer's space home role that does nothing.
type fakeHomeRole struct{}

func (fakeHomeRole) Rename(context.Context, string, string) error { return nil }
func (fakeHomeRole) Close(context.Context, string) error          { return nil }
func (fakeHomeRole) Focus(context.Context, string) error          { return nil }

func TestDrivableHomeNeedsRoleAndCoordinate(t *testing.T) {
	coordinate := "w1"
	if _, _, ok := drivableHome(nil, orchd.SpaceListing{Home: &coordinate}); ok {
		t.Error("a plexer without a home role drove a home")
	}
	if _, _, ok := drivableHome(fakeHomeRole{}, orchd.SpaceListing{}); ok {
		t.Error("a space with no recorded coordinate was driven")
	}
	role, got, ok := drivableHome(fakeHomeRole{}, orchd.SpaceListing{Home: &coordinate})
	if !ok || role == nil || got != "w1" {
		t.Errorf("drivableHome = %v, %q, %v", role, got, ok)
	}
}
