package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// reviewVerdict is the nullable columns of a review row as scan targets: NULL until the review is scored.
type reviewVerdict struct {
	score    sql.Null[float64]
	problem  sql.Null[string]
	scoredAt sql.Null[int64]
}

// fill writes the scanned verdict columns into review.
func (v reviewVerdict) fill(review *types.ReviewRecord) {
	review.Score, review.Problem, review.ScoredAt = held(v.score), held(v.problem), held(v.scoredAt)
}

// InsertCouncil records a new council with its members in one transaction.
func (s *Store) InsertCouncil(ctx context.Context, council types.CouncilRecord, members []types.CouncilMember) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		if _, err := s.db.Exec(ctx, stmt("INSERT INTO councils (id, name, directory, convened_by, scale, convened_at, closed_at) VALUES (?, ?, ?, ?, ?, ?, ?)", council.Id, council.Name, council.Directory, council.ConvenedBy, council.Scale, council.ConvenedAt, nullable(council.ClosedAt))); err != nil {
			return err
		}
		for _, member := range members {
			if _, err := s.db.Exec(ctx, stmt("INSERT INTO council_members (agent_id, council_id, name) VALUES (?, ?, ?)", member.AgentId, council.Id, member.Name)); err != nil {
				return err
			}
		}
		return nil
	})
}

// CouncilAt returns the council whose directory matches, open or closed.
func (s *Store) CouncilAt(ctx context.Context, directory string) (*types.CouncilRecord, error) {
	value, found, err := queryRow(ctx, s.db, stmt("SELECT id, name, directory, convened_by, scale, convened_at, closed_at FROM councils WHERE directory = ?", directory), func(scan scanRow) (types.CouncilRecord, error) {
		var value types.CouncilRecord
		var closedAt sql.Null[int64]
		err := scan(&value.Id, &value.Name, &value.Directory, &value.ConvenedBy, &value.Scale, &value.ConvenedAt, &closedAt)
		value.ClosedAt = held(closedAt)
		return value, err
	})
	if err != nil || !found {
		return nil, err
	}
	return &value, nil
}

// CouncilMembersOf returns the agents that sit on a council, by name.
func (s *Store) CouncilMembersOf(ctx context.Context, councilID types.CouncilId) ([]types.CouncilMember, error) {
	return queryRows(ctx, s.db, stmt("SELECT agent_id, name FROM council_members WHERE council_id = ? ORDER BY name", councilID), func(scan scanRow) (types.CouncilMember, error) {
		var value types.CouncilMember
		err := scan(&value.AgentId, &value.Name)
		return value, err
	})
}

// CloseCouncil closes a council. A closed council takes no further round.
func (s *Store) CloseCouncil(ctx context.Context, councilID types.CouncilId, now int64) error {
	_, err := s.db.Exec(ctx, stmt("UPDATE councils SET closed_at = ? WHERE id = ? AND closed_at IS NULL", now, councilID))
	return err
}

// LastRound returns the number of the council's newest round, or 0 before its first.
func (s *Store) LastRound(ctx context.Context, councilID types.CouncilId) (int64, error) {
	var round sql.NullInt64
	err := s.db.QueryRow(ctx, stmt("SELECT MAX(round) FROM council_reviews WHERE council_id = ?", councilID))(&round)
	if err != nil {
		return 0, err
	}
	if !round.Valid {
		return 0, nil
	}
	return round.Int64, nil
}

// AskReview records that a round's prompt went to a member.
type ReviewRequest struct {
	DispatchID types.DispatchId
	CouncilID  types.CouncilId
	Round      int64
	Member     string
	AskedAt    int64
}

func (s *Store) AskReview(ctx context.Context, review ReviewRequest) error {
	_, err := s.db.Exec(ctx, stmt("INSERT INTO council_reviews (dispatch_id, council_id, round, member, asked_at) VALUES (?, ?, ?, ?, ?)", review.DispatchID, review.CouncilID, review.Round, review.Member, review.AskedAt))
	return err
}

// WaitingReview is a review and its council while the review still waits for its run to finish.
type waitingReviewRecord struct {
	Review  types.ReviewRecord  `json:"review"`
	Council types.CouncilRecord `json:"council"`
}

// WaitingReview returns the unscored review a dispatch asked for, with its council.
func (s *Store) WaitingReview(ctx context.Context, dispatchID types.DispatchId) (*waitingReviewRecord, error) {
	return queryRecord(ctx, s.db, stmt("SELECT r.dispatch_id, r.council_id, r.round, r.member, r.asked_at, r.score, r.problem, r.scored_at, c.id, c.name, c.directory, c.convened_by, c.scale, c.convened_at, c.closed_at FROM council_reviews r INNER JOIN councils c ON c.id = r.council_id WHERE r.dispatch_id = ? AND r.scored_at IS NULL", dispatchID), func(scan scanRow) (waitingReviewRecord, error) {
		var value waitingReviewRecord
		var verdict reviewVerdict
		var closedAt sql.Null[int64]
		err := scan(&value.Review.DispatchId, &value.Review.CouncilId, &value.Review.Round, &value.Review.Member, &value.Review.AskedAt, &verdict.score, &verdict.problem, &verdict.scoredAt, &value.Council.Id, &value.Council.Name, &value.Council.Directory, &value.Council.ConvenedBy, &value.Council.Scale, &value.Council.ConvenedAt, &closedAt)
		verdict.fill(&value.Review)
		value.Council.ClosedAt = held(closedAt)
		return value, err
	}, func(value waitingReviewRecord) (waitingReviewRecord, error) { return value, nil })
}

// ScoreReview settles a waiting review once.
func (s *Store) ScoreReview(ctx context.Context, dispatchID types.DispatchId, now int64, outcome types.ReviewOutcome) error {
	var score orchd.Optional[float64]
	var problem orchd.Optional[string]
	switch value := outcome.(type) {
	case types.ReviewOutcomeScored:
		score = orchd.Some(value.Score)
	case types.ReviewOutcomeProblemValue:
		problem = orchd.Some(value.Problem)
	default:
		return errors.New("unknown review outcome")
	}
	_, err := s.db.Exec(ctx, stmt("UPDATE council_reviews SET score = ?, problem = ?, scored_at = ? WHERE dispatch_id = ? AND scored_at IS NULL", nullable(score), nullable(problem), now, dispatchID))
	return err
}

// CouncilReviewsOf returns every review of a council, by round and then by member.
func (s *Store) CouncilReviewsOf(ctx context.Context, councilID types.CouncilId) ([]types.ReviewRecord, error) {
	return queryRows(ctx, s.db, stmt("SELECT dispatch_id, council_id, round, member, asked_at, score, problem, scored_at FROM council_reviews WHERE council_id = ? ORDER BY round, member", councilID), func(scan scanRow) (types.ReviewRecord, error) {
		var value types.ReviewRecord
		var verdict reviewVerdict
		err := scan(&value.DispatchId, &value.CouncilId, &value.Round, &value.Member, &value.AskedAt, &verdict.score, &verdict.problem, &verdict.scoredAt)
		verdict.fill(&value)
		return value, err
	})
}
