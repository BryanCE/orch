package handlers

import (
	"context"
	"errors"
	"strings"
	"testing"

	grantrefusal "github.com/BryanCE/orch/packages/orch-go/internal/grants/refusal"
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
	if got := NotTheHuman("g1").Error(); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestPendingRequestAndOperator(t *testing.T) {
	guard := fakeGuard{waiting: []orchd.GrantRequest{{Id: "g1"}}}
	if _, err := pendingRequest(context.Background(), guard, "g2"); err == nil || !strings.HasPrefix(err.Error(), "no pending request g2") {
		t.Fatalf("unexpected error %v", err)
	}
	if _, err := operatorsRequest(context.Background(), guard, "g1", nil); err == nil || !strings.HasPrefix(err.Error(), "only the human decides grant g1") {
		t.Fatalf("an agent must be refused, got %v", err)
	}
	yes := true
	if request, err := operatorsRequest(context.Background(), guard, "g1", &yes); err != nil || request.Id != "g1" {
		t.Fatalf("the operator gets the request, got %v %v", request, err)
	}
}

func TestApproveFor(t *testing.T) {
	ctx := context.Background()
	if expires, err := ApproveFor(ctx, fakeGuard{approve: 5}, "g1", "g1"); err != nil || expires != 5 {
		t.Fatalf("got %v %v", expires, err)
	}
	signature := fakeGuard{approveErr: grantrefusal.GuardRefusal{Code: "signature-required", Message: "x"}}
	if _, err := ApproveFor(ctx, signature, "g1", "typed"); err == nil || !strings.HasPrefix(err.Error(), "approving grant typed takes your signature") {
		t.Fatalf("unexpected error %v", err)
	}
	notChosenGuard := fakeGuard{approveErr: grantrefusal.GuardRefusal{Code: "not-chosen", Message: "x"}}
	if _, err := ApproveFor(ctx, notChosenGuard, "g1", "g1"); err == nil || !strings.HasPrefix(err.Error(), "grant g1 cannot be approved") {
		t.Fatalf("unexpected error %v", err)
	}
	off := fakeGuard{approveErr: grantrefusal.GuardRefusal{Code: "signing-off", Message: "x"}}
	if _, err := ApproveFor(ctx, off, "g1", "g1"); err == nil || !strings.Contains(err.Error(), "takes no signature") {
		t.Fatalf("unexpected error %v", err)
	}
	other := errors.New("boom")
	if _, err := ApproveFor(ctx, fakeGuard{approveErr: other}, "g1", "g1"); !errors.Is(err, other) {
		t.Fatalf("an unknown error passes through, got %v", err)
	}
}

func TestChallengeAndSignedFor(t *testing.T) {
	ctx := context.Background()
	result, err := ChallengeFor(ctx, fakeGuard{challenge: types.GuardChallenge{Nonce: "n", ExpiresAt: 9}}, "g1", "typed")
	if err != nil || result.Id != "typed" || result.Nonce != "n" || result.ExpiresAt != 9 {
		t.Fatalf("got %v %v", result, err)
	}
	denied := fakeGuard{approveErr: grantrefusal.GuardRefusal{Code: "consent", Message: "no consent"}}
	if _, err := ApproveSignedFor(ctx, denied, "g1", "typed", "n", "s"); err == nil || err.Error() != "grant typed is not approved: no consent." {
		t.Fatalf("unexpected error %v", err)
	}
	if expires, err := ApproveSignedFor(ctx, fakeGuard{approve: 7}, "g1", "g1", "n", "s"); err != nil || expires != 7 {
		t.Fatalf("got %v %v", expires, err)
	}
}
