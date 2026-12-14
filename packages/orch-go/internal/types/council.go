package types

import (
	"regexp"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// councilName matches a council's name: one directory name of letters, digits, - and _, starting with a letter or digit.
var councilName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// CouncilRecord is a council as the store holds it.
type CouncilRecord struct {
	Id         string  `json:"id"`
	Name       string  `json:"name"`
	Directory  string  `json:"directory"`
	ConvenedBy string  `json:"convenedBy"`
	Scale      float64 `json:"scale"`
	ConvenedAt int64   `json:"convenedAt"`
	ClosedAt   *int64  `json:"closedAt"`
}

// CouncilMember is an agent that sits on a council under its convened name.
type CouncilMember struct {
	AgentId string `json:"agentId"`
	Name    string `json:"name"`
}

// ReviewRecord is one member's review of one round asked for by one dispatch.
type ReviewRecord struct {
	DispatchId string   `json:"dispatchId"`
	CouncilId  string   `json:"councilId"`
	Round      int64    `json:"round"`
	Member     string   `json:"member"`
	AskedAt    int64    `json:"askedAt"`
	Score      *float64 `json:"score"`
	Problem    *string  `json:"problem"`
	ScoredAt   *int64   `json:"scoredAt"`
}

// ReviewOutcome is the score or problem of a finished review.
type ReviewOutcome interface{ Kind() reviewOutcomeKind }

// reviewOutcomeKind identifies a review outcome shape.
type reviewOutcomeKind string

const (
	ReviewOutcomeScore   reviewOutcomeKind = "score"
	ReviewOutcomeProblem reviewOutcomeKind = "problem"
)

// ReviewOutcomeScored is a scored review.
type ReviewOutcomeScored struct {
	Score float64 `json:"score"`
}

func (ReviewOutcomeScored) Kind() reviewOutcomeKind { return ReviewOutcomeScore }

// ReviewOutcomeProblemValue is a review with a problem.
type ReviewOutcomeProblemValue struct {
	Problem string `json:"problem"`
}

func (ReviewOutcomeProblemValue) Kind() reviewOutcomeKind { return ReviewOutcomeProblem }

// councilStopMode controls how a council stops, declared once in orchd.
type councilStopMode = orchd.CouncilStopKind

// Values of councilStopMode.
const (
	CouncilStopModeRounds = orchd.CouncilStopKindRounds
	councilStopModeScore  = orchd.CouncilStopKindScore
)

// councilStops lists the council stop modes.
var councilStops = [...]councilStopMode{CouncilStopModeRounds, councilStopModeScore}

// councilContexts lists the council context modes.
var councilContexts = [...]CouncilContext{councilContextKeep, CouncilContextFresh}

// CouncilContext controls whether a member keeps its conversation between rounds, declared once in orchd.
type CouncilContext = orchd.CouncilContext

// Values of CouncilContext.
const (
	councilContextKeep  = orchd.Keep
	CouncilContextFresh = orchd.Fresh
)

// councilStop describes when a council stops taking rounds.
type councilStop interface{ Kind() councilStopMode }

// councilStopRounds stops after a count of rounds.
type councilStopRounds struct {
	Rounds int64 `json:"rounds"`
}

func (councilStopRounds) Kind() councilStopMode { return CouncilStopModeRounds }

// councilStopScore stops when a target score or patience threshold is reached.
type councilStopScore struct {
	TargetScore float64 `json:"targetScore"`
	Patience    int64   `json:"patience"`
}

func (councilStopScore) Kind() councilStopMode { return councilStopModeScore }
