package types

import "regexp"

// CouncilName matches a council's name: one directory name of letters, digits, - and _, starting with a letter or digit.
var CouncilName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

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
type ReviewOutcome interface{ Kind() ReviewOutcomeKind }

// ReviewOutcomeKind identifies a review outcome shape.
type ReviewOutcomeKind string

const (
	ReviewOutcomeScore   ReviewOutcomeKind = "score"
	ReviewOutcomeProblem ReviewOutcomeKind = "problem"
)

// ReviewOutcomeScored is a scored review.
type ReviewOutcomeScored struct {
	Score float64 `json:"score"`
}

func (ReviewOutcomeScored) Kind() ReviewOutcomeKind { return ReviewOutcomeScore }

// ReviewOutcomeProblemValue is a review with a problem.
type ReviewOutcomeProblemValue struct {
	Problem string `json:"problem"`
}

func (ReviewOutcomeProblemValue) Kind() ReviewOutcomeKind { return ReviewOutcomeProblem }

// CouncilStops lists the council stop modes.
var CouncilStops = [...]CouncilStopMode{CouncilStopModeRounds, CouncilStopModeScore}

// CouncilStopMode controls how a council stops.
type CouncilStopMode string

const (
	CouncilStopModeRounds CouncilStopMode = "rounds"
	CouncilStopModeScore  CouncilStopMode = "score"
)

// Valid reports whether the stop mode is valid.
func (v CouncilStopMode) Valid() bool { return v == CouncilStopModeRounds || v == CouncilStopModeScore }

// CouncilContexts lists the council context modes.
var CouncilContexts = [...]CouncilContext{CouncilContextKeep, CouncilContextFresh}

// CouncilContext controls whether a member keeps its conversation between rounds.
type CouncilContext string

const (
	CouncilContextKeep  CouncilContext = "keep"
	CouncilContextFresh CouncilContext = "fresh"
)

// Valid reports whether the context mode is valid.
func (v CouncilContext) Valid() bool { return v == CouncilContextKeep || v == CouncilContextFresh }

// CouncilStop describes when a council stops taking rounds.
type CouncilStop interface{ Kind() CouncilStopMode }

// CouncilStopRounds stops after a count of rounds.
type CouncilStopRounds struct {
	Rounds int64 `json:"rounds"`
}

func (CouncilStopRounds) Kind() CouncilStopMode { return CouncilStopModeRounds }

// CouncilStopScore stops when a target score or patience threshold is reached.
type CouncilStopScore struct {
	TargetScore float64 `json:"targetScore"`
	Patience    int64   `json:"patience"`
}

func (CouncilStopScore) Kind() CouncilStopMode { return CouncilStopModeScore }
