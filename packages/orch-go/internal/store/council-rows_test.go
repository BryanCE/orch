package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const councilRowsParityScript = "scripts/parity/store/council-rows.ts"

func TestCouncilRowsParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, councilRowsParityScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		replayCouncilCall(t, s, call)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	writeCouncilFixture(t, fresh)
	requireParityCalls(t, calls, parity.Calls(t, councilRowsParityScript, fresh, "--read-only"))
}

func replayCouncilCall(t *testing.T, s *store.Store, call parity.Call) {
	ctx := t.Context()
	switch call.Fn {
	case "councilAt":
		got, err := s.CouncilAt(ctx, parity.Arg[string](t, call, 0))
		sameOrError(t, call, got, err)
	case "councilMembersOf":
		got, err := s.CouncilMembersOf(ctx, parity.Arg[types.CouncilId](t, call, 0))
		sameOrError(t, call, got, err)
	case "lastRound":
		got, err := s.LastRound(ctx, parity.Arg[types.CouncilId](t, call, 0))
		sameOrError(t, call, got, err)
	case "waitingReview":
		got, err := s.WaitingReview(ctx, parity.Arg[types.DispatchId](t, call, 0))
		sameOrError(t, call, got, err)
	case "councilReviewsOf":
		got, err := s.CouncilReviewsOf(ctx, parity.Arg[types.CouncilId](t, call, 0))
		sameOrError(t, call, got, err)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

func writeCouncilFixture(t *testing.T, dir string) {
	ctx := t.Context()
	written, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := written.EnsureHarness(ctx, "pi", "pi", int64Ptr(1)); err != nil {
		t.Fatal(err)
	}
	if _, err := written.InsertAgent(ctx, types.AgentInput{ID: "agent-a", HarnessID: "pi", Host: testHostIdentity(), Cwd: "/tmp", Name: "agent-a", CreatedAt: 2}); err != nil {
		t.Fatal(err)
	}
	council := types.CouncilRecord{Id: "council-a", Name: "alpha", Directory: "/tmp/alpha", ConvenedBy: "agent-a", Scale: 10, ConvenedAt: 10}
	members := []types.CouncilMember{{AgentId: "agent-a", Name: "Ada"}}
	if err := written.InsertCouncil(ctx, council, members); err != nil {
		t.Fatal(err)
	}
	if err := written.AskReview(ctx, store.ReviewRequest{DispatchID: "dispatch-a", CouncilID: council.Id, Round: 1, Member: "Ada", AskedAt: 11}); err != nil {
		t.Fatal(err)
	}
	if err := written.ScoreReview(ctx, "dispatch-a", 12, types.ReviewOutcomeScored{Score: 8}); err != nil {
		t.Fatal(err)
	}
	if err := written.CloseCouncil(ctx, council.Id, 13); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
}
