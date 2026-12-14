package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// question_option_kinds are the actions an option choice can take.
var question_option_kinds = orchd.QuestionOptionKindValues

// questionOptionKind is what choosing a question option does.
type questionOptionKind = orchd.QuestionOptionKind

const (
	QuestionOptionKindAllowOnce    questionOptionKind = orchd.AllowOnce
	QuestionOptionKindAllowAlways  questionOptionKind = orchd.AllowAlways
	QuestionOptionKindRejectOnce   questionOptionKind = orchd.RejectOnce
	QuestionOptionKindRejectAlways questionOptionKind = orchd.RejectAlways
	QuestionOptionKindChoice       questionOptionKind = orchd.Choice
)
