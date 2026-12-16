package links_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type closeAttemptPlacer struct {
	err    error
	called bool
}

func (p *closeAttemptPlacer) Open(context.Context, types.PlacementRequest[types.BackendHandle]) (types.Placement[types.BackendHandle], error) {
	return types.Placement[types.BackendHandle]{}, nil
}
func (p *closeAttemptPlacer) Close(context.Context, types.BackendHandle) error {
	p.called = true
	return p.err
}

func TestCloseAttemptParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/control/close-attempt.ts") {
		switch call.Fn {
		case "attemptClose":
			got, err := links.AttemptClose(context.Background(), links.CloseTarget{Recorded: links.NoRecordedProcess{}}, links.ExitTiming{ExitPollMs: 10, CloseExitMs: 20})
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestCloseByPaneResults(t *testing.T) {
	cases := []struct {
		name        string
		err         error
		wantFailure string
		wantClosed  bool
		wantAbsent  bool
	}{
		{name: "successful close", wantClosed: true},
		{name: "already absent", err: errors.New("pane_not_found: pane-1"), wantClosed: true, wantAbsent: true},
		{name: "failed close", err: errors.New("permission denied"), wantFailure: "permission denied"},
	}
	for _, tc := range cases {
		placer := &closeAttemptPlacer{err: tc.err}
		attempt := links.CloseByPane(context.Background(), placer, types.PlacedHandle("pane-1"))
		if !placer.called || attempt.Failure != tc.wantFailure || attempt.ClosedByBackend != tc.wantClosed || attempt.AlreadyAbsent != tc.wantAbsent {
			t.Fatalf("%s: %#v", tc.name, attempt)
		}
	}
}
