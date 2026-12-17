package council_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClosingByCarriesWhoGovernsAndTheAgent(t *testing.T) {
	actor, steal := "agent-1", true
	caller := orchd.Caller{}
	got := council.ClosingBy(orchd.Governance{Caller: &caller, Actor: actor, Steal: orchd.Some(steal)}, "k")
	want := wire.AgentClosedParams{Caller: &caller, Actor: actor, Steal: orchd.Some(steal), Key: "k"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("council.ClosingBy = %+v, want %+v", got, want)
	}
}

func TestStillWritingNamesTheLastRoundsUnscoredMembers(t *testing.T) {
	scored := int64(5)
	reviews := []types.ReviewRecord{
		{Round: 1, Member: "a"},
		{Round: 2, Member: "b"},
		{Round: 2, Member: "c", ScoredAt: orchd.Some(scored)},
		{Round: 2, Member: "d"},
	}
	if got := council.StillWriting(reviews, 2); !reflect.DeepEqual(got, []string{"b", "d"}) {
		t.Fatalf("council.StillWriting = %v", got)
	}
	if got := council.StillWriting(nil, 1); len(got) != 0 {
		t.Fatalf("council.StillWriting of nothing = %v", got)
	}
}

func TestSendToEachKeepsOneRefusalFromHidingTheOthers(t *testing.T) {
	members := []council.SittingMember{
		{Member: types.CouncilMember{AgentId: "id-a", Name: "a"}},
		{Member: types.CouncilMember{AgentId: "id-b", Name: "b"}},
		{Member: types.CouncilMember{AgentId: "id-c", Name: "c"}},
	}
	sent := council.SendToEach(context.Background(), members, func(_ context.Context, seat council.SittingMember) (council.Accepted, error) {
		if seat.Member.Name == "b" {
			return council.Accepted{}, errors.New("b is busy")
		}
		return council.Accepted{ID: types.DispatchId("write-" + seat.Member.Name), Ack: orchd.DeliveryAckSent}, nil
	})
	if len(sent.Deliveries) != 2 || sent.Deliveries[0].Member != "a" || sent.Deliveries[0].Key != "id-a" || sent.Deliveries[0].Id != "write-a" || sent.Deliveries[1].Member != "c" {
		t.Fatalf("deliveries = %+v", sent.Deliveries)
	}
	if len(sent.Refused) != 1 || sent.Refused[0].Member != "b" || sent.Refused[0].Reason != "b is busy" {
		t.Fatalf("refused = %+v", sent.Refused)
	}
}

func TestMemberAgentIsTheMemberReadOnlyInItsOwnDirectory(t *testing.T) {
	member := orchd.TileAgent{Name: "opus", Harness: "claude", Model: "anthropic/opus", Thinking: "high"}
	got := council.MemberAgent(member, "/councils/review")
	out := filepath.Join("/councils/review", "opus")
	want := orchd.SpawnAgent{Name: "opus", Harness: "claude", Model: "anthropic/opus", Thinking: "high", ReadOnly: &orchd.ReadOnlySpawn{Out: orchd.Some(out)}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("council.MemberAgent = %+v, want %+v", got, want)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(encoded); !strings.Contains(text, `"prompt":null`) {
		t.Fatalf("a member has no prompt: %s", text)
	}
}

func TestScoreRecordHoldsTheScoreOrTheProblem(t *testing.T) {
	run := orchd.RunRecord{AgentKey: "k", DispatchId: "d"}
	review := types.ReviewRecord{Round: 2, Member: "opus"}
	scored, err := council.ScoreRecord(types.ReviewOutcomeScored{Score: 7}, run, "review", review, 100)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(scored)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"council":"review","dispatchId":"d","key":"k","member":"opus","round":2,"score":7,"ts":100}`; string(encoded) != want {
		t.Fatalf("score line = %s, want %s", encoded, want)
	}
	problem, err := council.ScoreRecord(council.ProblemOutcome("no <file>"), run, "review", review, 100)
	if err != nil {
		t.Fatal(err)
	}
	if _, held := problem["score"]; held || string(problem["problem"]) != `"no \u003cfile\u003e"` {
		t.Fatalf("problem line = %s", problem)
	}
}

func TestProblemOutcomeIsAProblem(t *testing.T) {
	outcome := council.ProblemOutcome("no file")
	if outcome.Kind() != types.ReviewOutcomeProblem {
		t.Fatalf("kind = %s", outcome.Kind())
	}
}

func TestScoreFinishedRunLeavesAStillRunningRunAlone(t *testing.T) {
	run := orchd.RunRecord{State: "running", DispatchId: "d", AgentKey: "k"}
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	if err := council.ScoreFinishedRun(context.Background(), hoststest.Here(t), handle.Get(), presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {}), run, time.Now()); err != nil {
		t.Fatal(err)
	}
}
