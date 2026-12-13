package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// QUESTION_OPTION_KINDS are the actions an option choice can take.
var QUESTION_OPTION_KINDS = [...]QuestionOptionKind{
	QuestionOptionKindAllowOnce,
	QuestionOptionKindAllowAlways,
	QuestionOptionKindRejectOnce,
	QuestionOptionKindRejectAlways,
	QuestionOptionKindChoice,
}

// QuestionOptionKind is what choosing a question option does.
type QuestionOptionKind = orchd.QuestionOptionKind

const (
	QuestionOptionKindAllowOnce    QuestionOptionKind = orchd.AllowOnce
	QuestionOptionKindAllowAlways  QuestionOptionKind = orchd.AllowAlways
	QuestionOptionKindRejectOnce   QuestionOptionKind = orchd.RejectOnce
	QuestionOptionKindRejectAlways QuestionOptionKind = orchd.RejectAlways
	QuestionOptionKindChoice       QuestionOptionKind = orchd.Choice
)
