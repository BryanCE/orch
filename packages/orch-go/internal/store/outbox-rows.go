package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func validOutboxState(value string) bool {
	switch value {
	case "pending", "awaiting", "delivered", "undeliverable":
		return true
	default:
		return false
	}
}

func outboxMessage(row OutboxRow) (types.OutboxMessage, error) {
	if !validOutboxState(row.State) {
		return types.OutboxMessage{}, fmt.Errorf("invalid outbox state %q", row.State)
	}
	var payload any
	if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		return types.OutboxMessage{}, fmt.Errorf("invalid outbox payload for %s", row.ID)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(row.Payload), &fields); err != nil || !validPayload(fields) {
		return types.OutboxMessage{}, fmt.Errorf("invalid outbox payload for %s", row.ID)
	}
	return types.OutboxMessage{ID: row.ID, Target: row.Target, Payload: payload, State: types.OutboxState(row.State), Attempts: row.Attempts, CreatedAt: float64(row.CreatedAt), NextAttemptAt: float64(row.NextAttemptAt)}, nil
}

func validPayload(fields map[string]json.RawMessage) bool {
	var action string
	if json.Unmarshal(fields["action"], &action) != nil {
		return false
	}
	required := []string{}
	switch action {
	case "dispatch", "message":
		required = []string{"text"}
	case "answer":
		required = []string{"text", "questionId"}
	case "model":
		required = []string{"model"}
	case "abort":
	default:
		return false
	}
	for _, key := range required {
		var value string
		if raw, ok := fields[key]; !ok || json.Unmarshal(raw, &value) != nil {
			return false
		}
	}
	if action == "message" {
		for _, key := range []string{"from", "sender"} {
			var value string
			if raw, ok := fields[key]; !ok || json.Unmarshal(raw, &value) != nil {
				return false
			}
		}
	}
	if action == "answer" {
		var optionID *string
		if raw, ok := fields["optionId"]; !ok || json.Unmarshal(raw, &optionID) != nil {
			return false
		}
	}
	return true
}

// InsertOutboxMessage queues a message for delivery.
func (s *Store) InsertOutboxMessage(ctx context.Context, message types.OutboxMessageInput) error {
	payload, err := json.Marshal(message.Payload)
	if err != nil {
		return err
	}
	// A payload the outbox cannot read back is refused here, where its writer is, and not at the delivery.
	var fields map[string]json.RawMessage
	if json.Unmarshal(payload, &fields) != nil || !validPayload(fields) {
		return fmt.Errorf("invalid outbox payload for %s", message.ID)
	}
	createdAt := float64(time.Now().UnixMilli())
	if message.CreatedAt != nil {
		createdAt = *message.CreatedAt
	}
	s.QueueWrite(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO outbox (id, target, payload, state, created_at, next_attempt_at) VALUES (?, ?, ?, 'pending', ?, 0)", message.ID, message.Target, string(payload), createdAt)
		return err
	})
	return nil
}

// SelectPendingOutbox returns open messages whose retry time has arrived, oldest first.
func (s *Store) SelectPendingOutbox(ctx context.Context, now float64) ([]types.OutboxMessage, error) {
	return s.selectOutbox(ctx, "SELECT "+OutboxColumns+" FROM outbox WHERE state IN ('pending', 'awaiting') AND next_attempt_at <= ? ORDER BY created_at ASC", now)
}

// SelectNextOutboxAttempt returns the earliest retry time among open writes that are not yet due. The
// bool is false when no open write waits.
func (s *Store) SelectNextOutboxAttempt(ctx context.Context, now float64) (float64, bool, error) {
	return queryRow(ctx, s.db, "SELECT next_attempt_at FROM outbox WHERE state IN ('pending', 'awaiting') AND next_attempt_at > ? ORDER BY next_attempt_at ASC LIMIT 1", []any{now}, scanValue[float64])
}

// SelectOpenOutboxForTarget returns every open write for a target, including rows waiting past their retry time.
func (s *Store) SelectOpenOutboxForTarget(ctx context.Context, target string) ([]types.OutboxMessage, error) {
	return s.selectOutbox(ctx, "SELECT "+OutboxColumns+" FROM outbox WHERE target = ? AND state IN ('pending', 'awaiting') ORDER BY created_at ASC", target)
}

// SelectOutboxByIDPrefix returns every write whose id starts with the given prefix.
func (s *Store) SelectOutboxByIDPrefix(ctx context.Context, prefix string) ([]types.OutboxMessage, error) {
	length := len(utf16.Encode([]rune(prefix)))
	return s.selectOutbox(ctx, "SELECT "+OutboxColumns+" FROM outbox WHERE substr(id, 1, ?) = ?", length, prefix)
}

// SelectOpenOutboxTargets returns every target that still has an open write, once each.
func (s *Store) SelectOpenOutboxTargets(ctx context.Context) ([]string, error) {
	return queryRows(ctx, s.db, "SELECT DISTINCT target FROM outbox WHERE state IN ('pending', 'awaiting')", nil, scanValue[string])
}

// SelectOutboxMessage returns one message by id, whatever its state.
func (s *Store) SelectOutboxMessage(ctx context.Context, id string) (*types.OutboxMessage, error) {
	return queryRecord(ctx, s.db, "SELECT "+OutboxColumns+" FROM outbox WHERE id = ? LIMIT 1", []any{id}, ScanOutbox, outboxMessage)
}

// OutboxMessageState returns an outbox row's state, or null when no row has that id.
func (s *Store) OutboxMessageState(ctx context.Context, id string) (*types.OutboxState, error) {
	state, found, err := queryRow(ctx, s.db, "SELECT state FROM outbox WHERE id = ? LIMIT 1", []any{id}, scanValue[string])
	if err != nil || !found {
		return nil, err
	}
	if !validOutboxState(state) {
		return nil, fmt.Errorf("invalid outbox state %q", state)
	}
	value := types.OutboxState(state)
	return &value, nil
}

// OutboxMessageUnsent reports whether no channel has taken this write.
func (s *Store) OutboxMessageUnsent(ctx context.Context, id string) (bool, error) {
	_, found, err := queryRow(ctx, s.db, "SELECT 1 FROM outbox WHERE id = ? AND state = 'pending' LIMIT 1", []any{id}, scanValue[int])
	return found, err
}

// OutboxMessageOpen reports whether this write has not settled.
func (s *Store) OutboxMessageOpen(ctx context.Context, id string) (bool, error) {
	_, found, err := queryRow(ctx, s.db, "SELECT 1 FROM outbox WHERE id = ? AND state IN ('pending', 'awaiting') LIMIT 1", []any{id}, scanValue[int])
	return found, err
}

func (s *Store) settleOutbox(ctx context.Context, id, state string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE outbox SET state = ? WHERE id = ? AND state IN ('pending', 'awaiting')", state, id)
	return err
}

// MarkOutboxAwaiting records that a channel took the write and an ack is expected.
func (s *Store) MarkOutboxAwaiting(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE outbox SET state = 'awaiting' WHERE id = ? AND state = 'pending'", id)
	return err
}

// MarkOutboxDelivered records delivery of a write.
func (s *Store) MarkOutboxDelivered(ctx context.Context, id string) error {
	return s.settleOutbox(ctx, id, "delivered")
}

// MarkOutboxUndeliverable closes a write whose target is gone.
func (s *Store) MarkOutboxUndeliverable(ctx context.Context, id string) error {
	return s.settleOutbox(ctx, id, "undeliverable")
}

// CloseOutboxForTarget closes every open write to an agent that has ended, answering with how many.
func (s *Store) CloseOutboxForTarget(ctx context.Context, target string) (int64, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE outbox SET state = 'undeliverable' WHERE target = ? AND state IN ('pending', 'awaiting')", target)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// BumpOutboxAttempt increments attempts and sets the next retry time while the write remains open.
func (s *Store) BumpOutboxAttempt(ctx context.Context, id string, nextAttemptAt float64) error {
	attempts, found, err := queryRow(ctx, s.db, "SELECT attempts FROM outbox WHERE id = ?", []any{id}, scanValue[int64])
	if err != nil || !found {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE outbox SET attempts = ?, next_attempt_at = ? WHERE id = ? AND state IN ('pending', 'awaiting')", attempts+1, nextAttemptAt, id)
	return err
}

// DeleteDeliveredBefore removes settled writes created before cutoff.
func (s *Store) DeleteDeliveredBefore(ctx context.Context, cutoff float64) (int64, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM outbox WHERE state IN ('delivered', 'undeliverable') AND created_at < ?", cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *Store) selectOutbox(ctx context.Context, query string, args ...any) ([]types.OutboxMessage, error) {
	return queryRecords(ctx, s.db, query, args, ScanOutbox, outboxMessage)
}
