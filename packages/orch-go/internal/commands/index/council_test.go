package index_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func scoresFixture(t *testing.T, stop string) orchd.CouncilScoresResult {
	t.Helper()
	var scores orchd.CouncilScoresResult
	body := `{"name":"c1","directory":"/d","scale":10,"closedAt":null,"stopped":null,"members":["elk","fox"],"stop":` + stop + `,"reviews":[]}`
	if err := json.Unmarshal([]byte(body), &scores); err != nil {
		t.Fatal(err)
	}
	return scores
}

func TestScoreCell(t *testing.T) {
	if index.ScoreCell(nil) != "-" {
		t.Fatal("no review is a dash")
	}
	if index.ScoreCell(&orchd.CouncilReview{Score: orchd.Some(int64(8))}) != "8" {
		t.Fatal("a score prints")
	}
	if index.ScoreCell(&orchd.CouncilReview{}) != "running" {
		t.Fatal("unscored and unfinished is running")
	}
	if index.ScoreCell(&orchd.CouncilReview{ScoredAt: orchd.Some(float64(1))}) != "?" {
		t.Fatal("scored with no score is a question mark")
	}
}

func TestMeanCellAndTotalCost(t *testing.T) {
	reviews := []orchd.CouncilReview{{Score: orchd.Some(int64(7))}, {Score: orchd.Some(int64(8))}, {}}
	if index.MeanCell(reviews) != "7.5" {
		t.Fatalf("mean = %s", index.MeanCell(reviews))
	}
	if index.MeanCell(nil) != "-" {
		t.Fatal("no scores is a dash")
	}
	if index.TotalCost(nil) != index.TotalCost([]orchd.CouncilReview{{}}) {
		t.Fatal("no costs is one answer")
	}
	if index.TotalCost([]orchd.CouncilReview{{Cost: orchd.Some(1.5)}, {Cost: orchd.Some(0.5)}}) == index.TotalCost(nil) {
		t.Fatal("costs add up")
	}
}

func TestRenderScoresNoRounds(t *testing.T) {
	scores := scoresFixture(t, `{"stop":"rounds","rounds":3}`)
	got, err := index.RenderScores(scores)
	if err != nil {
		t.Fatalf("RenderScores: %v", err)
	}
	if !strings.HasPrefix(got, "Council c1, open. 0 rounds run. It stops ") || !strings.HasSuffix(got, ". Scores are out of 10.") {
		t.Fatalf("got %q", got)
	}
}

func TestRenderScoresTable(t *testing.T) {
	scores := scoresFixture(t, `{"stop":"rounds","rounds":3}`)
	scores.Reviews = []orchd.CouncilReview{
		{Member: "elk", Round: 1, Score: orchd.Some(int64(8)), Model: orchd.Some("opus")},
		{Member: "fox", Round: 1, ScoredAt: orchd.Some(float64(1)), Problem: orchd.Some("no score line")},
		{Member: "elk", Round: 2},
	}
	closedAt := 5.0
	scores.ClosedAt = orchd.Some(closedAt)
	stopped := "stopped after round 2"
	scores.Stopped = orchd.Some(stopped)
	got, err := index.RenderScores(scores)
	if err != nil {
		t.Fatalf("RenderScores: %v", err)
	}
	for _, want := range []string{"Council c1, closed. 2 rounds run.", "MEMBER", "R1", "R2", "COST", "elk", "opus", "running", "mean", "Round 1, fox: no score line.", "Council c1 stopped after round 2."} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func TestSubjectOfWithoutReferences(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	// Parsing happens in cmdCouncil; an unknown subcommand is a usage refusal before any RPC.
	out := output.New(&bytes.Buffer{})
	err = index.CmdCouncil(context.Background(), out, reg, types.Services{}, []string{"convene"})
	if err == nil || !strings.HasPrefix(err.Error(), "usage: orch council convene") {
		t.Fatalf("err = %v", err)
	}
	err = index.CmdCouncil(context.Background(), out, reg, types.Services{}, []string{"scores"})
	if err == nil || !strings.HasPrefix(err.Error(), "usage: orch council scores") {
		t.Fatalf("err = %v", err)
	}
	err = index.CmdCouncil(context.Background(), out, reg, types.Services{}, []string{"close", "a", "b"})
	if err == nil || !strings.HasPrefix(err.Error(), "usage: orch council close") {
		t.Fatalf("err = %v", err)
	}
	err = index.CmdCouncil(context.Background(), out, reg, types.Services{}, []string{"round", "a"})
	if err == nil || !strings.HasPrefix(err.Error(), "usage: orch council round") {
		t.Fatalf("err = %v", err)
	}
	err = index.CmdCouncil(context.Background(), out, reg, types.Services{}, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "usage: orch council") {
		t.Fatalf("err = %v", err)
	}
}
