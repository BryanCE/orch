package council

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAskerKeepsOnlyTheGovernedFieldsARequestCarries(t *testing.T) {
	caller := "agent-1"
	params := struct {
		Name   string  `json:"name"`
		Caller *string `json:"caller,omitempty"`
		Actor  *string `json:"actor,omitempty"`
		Steal  *bool   `json:"steal,omitempty"`
	}{Name: "review", Caller: &caller}
	got, err := asker(params)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || string(got["caller"]) != `"agent-1"` {
		t.Fatalf("asker = %v", got)
	}
}

func TestRequestFromSetsFieldsOverTheAskersOwn(t *testing.T) {
	from := Asker{"actor": []byte(`"a"`), "steal": []byte(`true`)}
	got, err := requestFrom[map[string]any](from, map[string]any{"key": "k", "actor": "b"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"actor": "b", "steal": true, "key": "k"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("requestFrom = %v, want %v", got, want)
	}
}

func TestStillWritingNamesTheLastRoundsUnscoredMembers(t *testing.T) {
	scored := int64(5)
	reviews := []types.ReviewRecord{
		{Round: 1, Member: "a"},
		{Round: 2, Member: "b"},
		{Round: 2, Member: "c", ScoredAt: &scored},
		{Round: 2, Member: "d"},
	}
	if got := stillWriting(reviews, 2); !reflect.DeepEqual(got, []string{"b", "d"}) {
		t.Fatalf("stillWriting = %v", got)
	}
	if got := stillWriting(nil, 1); len(got) != 0 {
		t.Fatalf("stillWriting of nothing = %v", got)
	}
}

func TestSendToEachKeepsOneRefusalFromHidingTheOthers(t *testing.T) {
	members := []SittingMember{
		{Member: types.CouncilMember{AgentId: "id-a", Name: "a"}},
		{Member: types.CouncilMember{AgentId: "id-b", Name: "b"}},
		{Member: types.CouncilMember{AgentId: "id-c", Name: "c"}},
	}
	sent := sendToEach(context.Background(), members, func(_ context.Context, seat SittingMember) (accepted, error) {
		if seat.Member.Name == "b" {
			return accepted{}, errors.New("b is busy")
		}
		return accepted{ID: "write-" + seat.Member.Name, Ack: orchd.DeliveryAckSent}, nil
	})
	if len(sent.Deliveries) != 2 || sent.Deliveries[0].Member != "a" || sent.Deliveries[0].Key != "id-a" || sent.Deliveries[0].Id != "write-a" || sent.Deliveries[1].Member != "c" {
		t.Fatalf("deliveries = %+v", sent.Deliveries)
	}
	if len(sent.Refused) != 1 || sent.Refused[0].Member != "b" || sent.Refused[0].Reason != "b is busy" {
		t.Fatalf("refused = %+v", sent.Refused)
	}
}

func TestMemberObjectReadsTheNameOfALineupMember(t *testing.T) {
	object, name, err := memberObject(map[string]any{"name": "opus", "adapter": "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "opus" || string(object["adapter"]) != `"claude"` {
		t.Fatalf("memberObject = %v, %q", object, name)
	}
	if _, _, err := memberObject(map[string]any{"adapter": "claude"}); err == nil {
		t.Fatal("a member without a name was accepted")
	}
}

func TestProblemOutcomeIsAProblem(t *testing.T) {
	outcome := problemOutcome("no file")
	if outcome.Kind() != types.ReviewOutcomeProblem {
		t.Fatalf("kind = %s", outcome.Kind())
	}
}

func TestScoreFinishedRunLeavesAStillRunningRunAlone(t *testing.T) {
	run := orchd.RunRecord{State: "running", DispatchId: "d", AgentKey: "k"}
	if err := ScoreFinishedRun(context.Background(), types.OrchDir(t.TempDir()), nil, run, time.Now()); err != nil {
		t.Fatal(err)
	}
}
