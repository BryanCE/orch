package handlers_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeGuard answers what a test sets and nothing else.
type fakeGuard struct {
	types.Guard
	waiting    []orchd.GrantRequest
	approve    float64
	approveErr error
	challenge  types.GuardChallenge
}

func (g fakeGuard) Pending(context.Context) ([]orchd.GrantRequest, error) { return g.waiting, nil }
func (g fakeGuard) Approve(context.Context, string) (float64, error)      { return g.approve, g.approveErr }
func (g fakeGuard) Challenge(context.Context, string) (types.GuardChallenge, error) {
	return g.challenge, g.approveErr
}
func (g fakeGuard) ApproveSigned(context.Context, string, string, string) (float64, error) {
	return g.approve, g.approveErr
}

func TestNotTheHuman(t *testing.T) {
	want := "only the human decides grant g1: run it in your own terminal, never from an agent."
	if got := handlers.NotTheHuman("g1").Error(); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestPendingRequestAndOperator(t *testing.T) {
	guard := fakeGuard{waiting: []orchd.GrantRequest{{Id: "g1"}}}
	if _, err := handlers.XPendingRequest(context.Background(), guard, "g2"); err == nil || !strings.HasPrefix(err.Error(), "no pending request g2") {
		t.Fatalf("unexpected error %v", err)
	}
	if _, err := handlers.XOperatorsRequest(context.Background(), guard, "g1", orchd.Optional[bool]{}); err == nil || !strings.HasPrefix(err.Error(), "only the human decides grant g1") {
		t.Fatalf("an agent must be refused, got %v", err)
	}
	yes := true
	if request, err := handlers.XOperatorsRequest(context.Background(), guard, "g1", orchd.Some(yes)); err != nil || request.Id != "g1" {
		t.Fatalf("the operator gets the request, got %v %v", request, err)
	}
}

func TestApproveFor(t *testing.T) {
	ctx := context.Background()
	if expires, err := handlers.XApproveFor(ctx, fakeGuard{approve: 5}, "g1", "g1"); err != nil || expires != 5 {
		t.Fatalf("got %v %v", expires, err)
	}
	signature := fakeGuard{approveErr: grants.GuardRefusal{Code: "signature-required", Message: "x"}}
	if _, err := handlers.XApproveFor(ctx, signature, "g1", "typed"); err == nil || !strings.HasPrefix(err.Error(), "approving grant typed takes your signature") {
		t.Fatalf("unexpected error %v", err)
	}
	notChosenGuard := fakeGuard{approveErr: grants.GuardRefusal{Code: "not-chosen", Message: "x"}}
	if _, err := handlers.XApproveFor(ctx, notChosenGuard, "g1", "g1"); err == nil || !strings.HasPrefix(err.Error(), "grant g1 cannot be approved") {
		t.Fatalf("unexpected error %v", err)
	}
	off := fakeGuard{approveErr: grants.GuardRefusal{Code: "signing-off", Message: "x"}}
	if _, err := handlers.XApproveFor(ctx, off, "g1", "g1"); err == nil || !strings.Contains(err.Error(), "takes no signature") {
		t.Fatalf("unexpected error %v", err)
	}
	other := errors.New("boom")
	if _, err := handlers.XApproveFor(ctx, fakeGuard{approveErr: other}, "g1", "g1"); !errors.Is(err, other) {
		t.Fatalf("an unknown error passes through, got %v", err)
	}
}

func TestChallengeAndSignedFor(t *testing.T) {
	ctx := context.Background()
	result, err := handlers.XChallengeFor(ctx, fakeGuard{challenge: types.GuardChallenge{Nonce: "n", ExpiresAt: 9}}, "g1", "typed")
	if err != nil || result.Id != "typed" || result.Nonce != "n" || result.ExpiresAt != 9 {
		t.Fatalf("got %v %v", result, err)
	}
	denied := fakeGuard{approveErr: grants.GuardRefusal{Code: "consent", Message: "no consent"}}
	if _, err := handlers.XApproveSignedFor(ctx, denied, "g1", "typed", "n", "s"); err == nil || err.Error() != "grant typed is not approved: no consent." {
		t.Fatalf("unexpected error %v", err)
	}
	if expires, err := handlers.XApproveSignedFor(ctx, fakeGuard{approve: 7}, "g1", "g1", "n", "s"); err != nil || expires != 7 {
		t.Fatalf("got %v %v", expires, err)
	}
}
