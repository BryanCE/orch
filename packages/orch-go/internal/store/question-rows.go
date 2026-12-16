package store

import (
	"context"
	"database/sql"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// QuestionRow is one question record as stored.
type QuestionRow struct {
	ID         types.QuestionId       `json:"id"`
	AgentID    types.AgentId          `json:"agentId"`
	Question   string                 `json:"question"`
	AskedAt    int64                  `json:"askedAt"`
	AnsweredAt orchd.Optional[int64]  `json:"answeredAt"`
	Answer     orchd.Optional[string] `json:"answer"`
}

// PendingQuestionRow is an open question and the choices it carries.
type PendingQuestionRow struct {
	QuestionRow
	Options []orchd.QuestionOption `json:"options"`
}

type QuestionInput struct {
	ID       types.QuestionId
	AgentID  types.AgentId
	Question string
	AskedAt  int64
	Options  []orchd.QuestionOption
}

func validQuestionOptionKind(value string) bool {
	switch value {
	case "allow-once", "allow-always", "reject-once", "reject-always", "choice":
		return true
	default:
		return false
	}
}

func scanQuestion(row QuestionOptionsRow) (orchd.QuestionOption, bool) {
	if !validQuestionOptionKind(row.Kind) {
		return orchd.QuestionOption{}, false
	}
	return orchd.QuestionOption{Id: row.OptionID, Label: row.Label, Kind: orchd.QuestionOptionKind(row.Kind)}, true
}

// RecordQuestion records a new pending question with the options the agent offered.
func (s *Store) RecordQuestion(ctx context.Context, input QuestionInput, supersede bool) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		if supersede {
			if err := closeQuestions(ctx, s.db, stmt("agent_id = ?", input.AgentID), input.AskedAt); err != nil {
				return err
			}
		}
		if _, err := s.db.Exec(ctx, stmt("INSERT INTO questions (id, agent_id, question, asked_at, answered_at, answer) VALUES (?, ?, ?, ?, NULL, NULL)", input.ID, input.AgentID, input.Question, input.AskedAt)); err != nil {
			return err
		}
		for position, option := range input.Options {
			if _, err := s.db.Exec(ctx, stmt("INSERT INTO question_options (question_id, position, option_id, label, kind) VALUES (?, ?, ?, ?, ?)", input.ID, position, option.Id, option.Label, option.Kind)); err != nil {
				return err
			}
		}
		return nil
	})
}

func closeQuestions(ctx context.Context, tx queryer, where statement, at int64) error {
	closing := stmt("UPDATE questions SET answered_at = ?, answer = NULL WHERE ", at).and(where.text, where.args...).and(" AND answered_at IS NULL")
	_, err := tx.Exec(ctx, closing)
	return err
}

// DropQuestion closes one open question with no answer, so it can never be answered.
func (s *Store) DropQuestion(ctx context.Context, id string, at int64) error {
	_, err := s.db.Exec(ctx, stmt("UPDATE questions SET answered_at = ?, answer = NULL WHERE id = ? AND answered_at IS NULL", at, id))
	return err
}

// SettleQuestion settles an open question, rejecting late and duplicate answers.
func (s *Store) SettleQuestion(ctx context.Context, id, answer string, answeredAt int64) (bool, error) {
	result, err := s.db.Exec(ctx, stmt("UPDATE questions SET answered_at = ?, answer = ? WHERE id = ? AND answered_at IS NULL", answeredAt, answer, id))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// QuestionByID returns one question by id, including questions that have already settled.
func (s *Store) QuestionByID(ctx context.Context, id string) (*QuestionRow, error) {
	return queryRecord(ctx, s.db, stmt("SELECT "+QuestionsColumns+" FROM questions WHERE id = ? LIMIT 1", id), ScanQuestions, func(row QuestionsRow) (QuestionRow, error) {
		return *questionRow(row), nil
	})
}

// PendingQuestion returns the oldest question this agent has open.
func (s *Store) PendingQuestion(ctx context.Context, agentID types.AgentId) (*QuestionRow, error) {
	return queryRecord(ctx, s.db, stmt("SELECT "+QuestionsColumns+" FROM questions WHERE agent_id = ? AND answered_at IS NULL ORDER BY asked_at ASC, id ASC LIMIT 1", agentID), ScanQuestions, func(row QuestionsRow) (QuestionRow, error) {
		return *questionRow(row), nil
	})
}

// PendingQuestions returns all open questions with their choices in stored order.
func (s *Store) PendingQuestions(ctx context.Context) ([]PendingQuestionRow, error) {
	type pendingRow struct {
		Question   QuestionsRow
		OptionID   sql.NullString
		Label      sql.NullString
		Kind       sql.NullString
		QuestionID sql.NullString
		Position   sql.NullInt64
	}
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+questionsColumnsQualified+", o.question_id, o.position, o.option_id, o.label, o.kind FROM questions q LEFT JOIN question_options o ON o.question_id = q.id WHERE q.answered_at IS NULL ORDER BY q.asked_at ASC, q.id ASC, o.position ASC"), func(scan scanRow) (pendingRow, error) {
		var row pendingRow
		err := scan(&row.Question.ID, &row.Question.AgentID, &row.Question.Question, &row.Question.AskedAt, column(&row.Question.AnsweredAt), column(&row.Question.Answer), &row.QuestionID, &row.Position, &row.OptionID, &row.Label, &row.Kind)
		return row, err
	})
	if err != nil {
		return nil, err
	}
	pending := []PendingQuestionRow{}
	indices := make(map[string]int)
	for _, row := range rows {
		q := row.Question
		index, ok := indices[q.ID]
		if !ok {
			index = len(pending)
			indices[q.ID] = index
			pending = append(pending, PendingQuestionRow{QuestionRow: *questionRow(q), Options: []orchd.QuestionOption{}})
		}
		if row.QuestionID.Valid && row.OptionID.Valid && row.Label.Valid && row.Kind.Valid {
			option, valid := scanQuestion(QuestionOptionsRow{QuestionID: row.QuestionID.String, Position: row.Position.Int64, OptionID: row.OptionID.String, Label: row.Label.String, Kind: row.Kind.String})
			if valid {
				pending[index].Options = append(pending[index].Options, option)
			}
		}
	}
	return pending, nil
}

const questionsColumnsQualified = "q.id, q.agent_id, q.question, q.asked_at, q.answered_at, q.answer"

// QuestionOptionsOf returns the options a question was asked with, in the order the agent offered them.
func (s *Store) QuestionOptionsOf(ctx context.Context, questionID types.QuestionId) ([]orchd.QuestionOption, error) {
	rows, err := queryRows(ctx, s.db, stmt("SELECT "+QuestionOptionsColumns+" FROM question_options WHERE question_id = ? ORDER BY position ASC", questionID), ScanQuestionOptions)
	if err != nil {
		return nil, err
	}
	options := []orchd.QuestionOption{}
	for _, row := range rows {
		if option, valid := scanQuestion(row); valid {
			options = append(options, option)
		}
	}
	return options, nil
}

func questionRow(row QuestionsRow) *QuestionRow {
	return &QuestionRow{ID: types.QuestionId(row.ID), AgentID: types.AgentId(row.AgentID), Question: row.Question, AskedAt: row.AskedAt, AnsweredAt: row.AnsweredAt, Answer: row.Answer}
}
