package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// questionOptionKind is what choosing a question option does.
type questionOptionKind = orchd.QuestionOptionKind

const (
	QuestionOptionKindAllowOnce    questionOptionKind = orchd.AllowOnce
	QuestionOptionKindAllowAlways  questionOptionKind = orchd.AllowAlways
	QuestionOptionKindRejectOnce   questionOptionKind = orchd.RejectOnce
	QuestionOptionKindRejectAlways questionOptionKind = orchd.RejectAlways
	QuestionOptionKindChoice       questionOptionKind = orchd.Choice
)
