package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestLifecycleParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/handlers/lifecycle.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "moveHandle":
				params := parity.Arg[wire.SetHandleParams](t, call, 0)
				got, err := handlers.MoveHandle(ctx, state.Store.Get(), params, state.Clock())
				parity.SameResult(t, call, got, err)
			case "recordAgentQuestion":
				params := parity.Arg[wire.QuestionParams](t, call, 0)
				got, err := handlers.RecordAgentQuestion(ctx, state, params)
				parity.SameResult(t, call, got, err)
			case "listPendingQuestions":
				params := parity.Arg[wire.QuestionsParams](t, call, 0)
				got, err := handlers.ListPendingQuestions(ctx, state, params)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
