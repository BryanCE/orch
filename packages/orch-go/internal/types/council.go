package types

import (
	"regexp"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// councilName matches a council's name: one directory name of letters, digits, - and _, starting with a letter or digit.
var councilName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// CouncilRecord is a council as the store holds it.
type CouncilRecord struct {
	Id         string                `json:"id"`
	Name       string                `json:"name"`
	Directory  string                `json:"directory"`
	ConvenedBy string                `json:"convenedBy"`
	Scale      float64               `json:"scale"`
	ConvenedAt int64                 `json:"convenedAt"`
	ClosedAt   orchd.Optional[int64] `json:"closedAt"`
}

// CouncilMember is an agent that sits on a council under its convened name.
type CouncilMember struct {
	AgentId string `json:"agentId"`
	Name    string `json:"name"`
}

// ReviewRecord is one member's review of one round asked for by one dispatch.
type ReviewRecord struct {
	DispatchId string                  `json:"dispatchId"`
	CouncilId  string                  `json:"councilId"`
	Round      int64                   `json:"round"`
	Member     string                  `json:"member"`
	AskedAt    int64                   `json:"askedAt"`
	Score      orchd.Optional[float64] `json:"score"`
	Problem    orchd.Optional[string]  `json:"problem"`
	ScoredAt   orchd.Optional[int64]   `json:"scoredAt"`
}

// ReviewOutcome is the score or problem of a finished review.
type ReviewOutcome interface{ Kind() reviewOutcomeKind }

// reviewOutcomeKind identifies a review outcome shape.
type reviewOutcomeKind string

const (
	reviewOutcomeScore   reviewOutcomeKind = "score"
	ReviewOutcomeProblem reviewOutcomeKind = "problem"
)

// ReviewOutcomeScored is a scored review.
type ReviewOutcomeScored struct {
	Score float64 `json:"score"`
}

func (ReviewOutcomeScored) Kind() reviewOutcomeKind { return reviewOutcomeScore }

// ReviewOutcomeProblemValue is a review with a problem.
type ReviewOutcomeProblemValue struct {
	Problem string `json:"problem"`
}

func (ReviewOutcomeProblemValue) Kind() reviewOutcomeKind { return ReviewOutcomeProblem }

// CouncilStopMode controls how a council stops, declared once in orchd.
type CouncilStopMode = orchd.CouncilStopKind

// Values of CouncilStopMode.
const (
	CouncilStopModeRounds = orchd.CouncilStopKindRounds
	CouncilStopModeScore  = orchd.CouncilStopKindScore
)

// CouncilContext controls whether a member keeps its conversation between rounds, declared once in orchd.
type CouncilContext = orchd.CouncilContext

// Values of CouncilContext.
const (
	councilContextKeep  = orchd.Keep
	CouncilContextFresh = orchd.Fresh
)
