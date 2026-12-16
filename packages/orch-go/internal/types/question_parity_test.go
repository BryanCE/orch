package types_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestQuestionConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/question.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "QUESTION_OPTION_KINDS":
				parity.Same(t, call, orchd.QuestionOptionKindValues)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
