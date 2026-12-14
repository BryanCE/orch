package server

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClaimedEnvironmentNormalization(t *testing.T) {
	label := "  worker  "
	token := "session-token"
	space := "  space-a  "
	handle := "  pane-1  "
	version := "  1.2.3  "
	claim := orchd.SessionClaim{Label: &label, SessionToken: orchd.PatchSet(token), Space: orchd.PatchSet(space)}
	plexer := &types.DetectedPlexer{Plexer: "tmux", Handle: &handle, PlexerVersion: &version}
	host := orchd.HostIdentity{Id: "host-local", Name: "local", Os: "linux"}
	got := claimedEnvironmentFor(claim, host, plexer)
	if got.label != "worker" || got.sessionToken == nil || *got.sessionToken != token || got.space == nil || *got.space != "space-a" {
		t.Fatalf("unexpected normalized claim: %#v", got)
	}
	if got.handle == nil || *got.handle != "pane-1" || got.plexerVersion == nil || *got.plexerVersion != "1.2.3" {
		t.Fatalf("unexpected normalized plexer: %#v", got)
	}
}

func TestClaimedEnvironmentEmptyOptionalValues(t *testing.T) {
	blank := "  "
	// The TypeScript keeps a token that is only blank and drops only an empty one.
	empty := ""
	claim := orchd.SessionClaim{Label: &blank, SessionToken: orchd.PatchSet(empty), Space: orchd.PatchSet(blank)}
	got := claimedEnvironmentFor(claim, orchd.HostIdentity{}, nil)
	if got.label != "" || got.sessionToken != nil || got.space != nil || got.handle != nil {
		t.Fatalf("unexpected empty claim normalization: %#v", got)
	}
}
