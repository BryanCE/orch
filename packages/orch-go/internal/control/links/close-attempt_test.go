package links

import (
	"context"
	"errors"
	"testing"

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

func TestCloseByPaneResults(t *testing.T) {
	placer := &closeAttemptPlacer{}
	attempt := closeByPane(context.Background(), placer, types.PlacedHandle("pane-1"))
	if !placer.called || attempt.Failure != nil || !attempt.ClosedByBackend || attempt.AlreadyAbsent {
		t.Fatalf("successful close: %#v", attempt)
	}
	placer = &closeAttemptPlacer{err: errors.New("pane_not_found: pane-1")}
	attempt = closeByPane(context.Background(), placer, types.PlacedHandle("pane-1"))
	if !placer.called || attempt.Failure != nil || !attempt.ClosedByBackend || !attempt.AlreadyAbsent {
		t.Fatalf("already absent: %#v", attempt)
	}
	placer = &closeAttemptPlacer{err: errors.New("permission denied")}
	attempt = closeByPane(context.Background(), placer, types.PlacedHandle("pane-1"))
	if !placer.called || attempt.Failure == nil || *attempt.Failure != "permission denied" || attempt.ClosedByBackend || attempt.AlreadyAbsent {
		t.Fatalf("failed close: %#v", attempt)
	}
}
