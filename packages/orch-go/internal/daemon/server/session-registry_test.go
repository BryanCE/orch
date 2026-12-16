package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClaimedEnvironmentNormalization(t *testing.T) {
	label := "  worker  "
	token := "session-token"
	space := "  space-a  "
	handle := "  pane-1  "
	version := "  1.2.3  "
	claim := orchd.SessionClaim{Label: label, SessionToken: orchd.PatchSet(token), Space: orchd.PatchSet(space)}
	plexer := &types.DetectedPlexer{Plexer: "tmux", Handle: orchd.Some(handle), PlexerVersion: orchd.Some(version)}
	host := orchd.HostIdentity{Id: "host-local", Name: "local", Os: "linux"}
	got := server.ClaimedEnvironmentFor(claim, host, plexer)
	if got.Label() != "worker" || !got.SessionToken().Set || got.SessionToken().Value != token || !got.Space().Set || got.Space().Value != "space-a" {
		t.Fatalf("unexpected normalized claim: %#v", got)
	}
	if !got.Handle().Set || got.Handle().Value != "pane-1" || !got.PlexerVersion().Set || got.PlexerVersion().Value != "1.2.3" {
		t.Fatalf("unexpected normalized plexer: %#v", got)
	}
}

func TestClaimedEnvironmentEmptyOptionalValues(t *testing.T) {
	blank := "  "
	// The TypeScript keeps a token that is only blank and drops only an empty one.
	empty := ""
	claim := orchd.SessionClaim{Label: blank, SessionToken: orchd.PatchSet(empty), Space: orchd.PatchSet(blank)}
	got := server.ClaimedEnvironmentFor(claim, orchd.HostIdentity{}, nil)
	if got.Label() != "" || got.SessionToken().Set || got.Space().Set || got.Handle().Set {
		t.Fatalf("unexpected empty claim normalization: %#v", got)
	}
}
