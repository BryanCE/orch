package store_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestQuestionRowsParity(t *testing.T) {
	seedDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/question-rows.ts", seedDir)
	s, err := store.Open(context.Background(), seedDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareQuestionCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	goStore, err := store.Open(context.Background(), goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedQuestions(t, goStore)
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}
	goCalls := parity.Calls(t, "scripts/parity/store/question-rows.ts", goDir, "--read-only")
	if len(calls) != len(goCalls) {
		t.Fatalf("call count %d != %d", len(calls), len(goCalls))
	}
	for i := range calls {
		var result any
		if err := json.Unmarshal(goCalls[i].Result, &result); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, calls[i], result)
	}
}

func seedQuestions(t *testing.T, s *store.Store) {
	t.Helper()
	options := []orchd.QuestionOption{{Id: "yes", Label: "Yes", Kind: "allow-once"}, {Id: "free", Label: "Other", Kind: "choice"}}
	for _, input := range []store.QuestionInput{
		{ID: "q-a", AgentID: "agent-a", Question: "Continue?", AskedAt: 10, Options: options},
		{ID: "q-b", AgentID: "agent-a", Question: "Second?", AskedAt: 20},
		{ID: "q-c", AgentID: "agent-b", Question: "Pick?", AskedAt: 15, Options: options},
	} {
		supersede := input.ID == "q-b"
		if err := s.RecordQuestion(context.Background(), input, supersede); err != nil {
			t.Fatal(err)
		}
	}
}

func compareQuestionCalls(t *testing.T, s *store.Store, calls []parity.Call) {
	t.Helper()
	for _, call := range calls {
		switch call.Fn {
		case "questionById":
			got, err := s.QuestionByID(context.Background(), parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "pendingQuestion":
			got, err := s.PendingQuestion(context.Background(), parity.Arg[types.AgentId](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "pendingQuestions":
			got, err := s.PendingQuestions(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "questionOptionsOf":
			got, err := s.QuestionOptionsOf(context.Background(), parity.Arg[types.QuestionId](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
