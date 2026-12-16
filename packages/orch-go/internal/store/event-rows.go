package store

import (
	"context"
	"database/sql"
	"encoding/json"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NewestEventSeq returns the newest sequence this store's log holds, 0 when it holds none.
func (s *Store) NewestEventSeq(ctx context.Context) (int64, error) {
	s.eventMu.Lock()
	known := s.eventSeq
	valid := s.eventSeqValid
	s.eventMu.Unlock()
	if valid {
		return known, nil
	}
	var seq sql.NullInt64
	if err := s.db.QueryRow(ctx, stmt("SELECT MAX(seq) FROM events"))(&seq); err != nil {
		return 0, err
	}
	if !seq.Valid {
		seq.Int64 = 0
	}
	s.eventMu.Lock()
	s.eventSeq, s.eventSeqValid = seq.Int64, true
	s.eventMu.Unlock()
	return seq.Int64, nil
}

// AppendEvent appends an event and returns the stored event.
func (s *Store) AppendEvent(ctx context.Context, ts float64, event types.NotifyEvent) (types.StoredEvent, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return types.StoredEvent{}, err
	}
	last, err := s.NewestEventSeq(ctx)
	if err != nil {
		return types.StoredEvent{}, err
	}
	seq := last + 1
	if err := s.queueWrite(ctx, func(ctx context.Context, q queryer) error {
		_, err := q.Exec(ctx, stmt("INSERT INTO events (seq, ts, payload) VALUES (?, ?, ?)", seq, int64(ts), string(payload)))
		return err
	}); err != nil {
		return types.StoredEvent{}, err
	}
	s.eventMu.Lock()
	s.eventSeq, s.eventSeqValid = seq, true
	s.eventMu.Unlock()
	return types.StoredEvent{Seq: seq, Ts: ts, Event: event}, nil
}

// SelectEventsSince returns events after seq, oldest first, optionally limited to agents asked to run by origin.
func (s *Store) SelectEventsSince(ctx context.Context, seq int64, limit int, origin orchd.Optional[orchd.HostId]) ([]types.StoredEvent, error) {
	query := stmt("SELECT "+EventsColumns+" FROM events WHERE seq > ?", seq)
	if origin.Set {
		query = query.and(" AND json_extract(payload, '$.key') IN (SELECT agent_id FROM agent_origins WHERE asked_by_host_id = ?)", string(origin.Value))
	}
	query = query.and(" ORDER BY seq ASC LIMIT ?", limit)
	rows, err := queryRows(ctx, s.db, query, ScanEvents)
	if err != nil {
		return nil, err
	}
	result := make([]types.StoredEvent, 0, len(rows))
	for _, row := range rows {
		event, err := orchjson.Decode[types.NotifyEvent]([]byte(row.Payload))
		if err != nil {
			// A row this build cannot read is left out, as a subscriber is only sent events it can read.
			continue
		}
		result = append(result, types.StoredEvent{Seq: row.Seq, Ts: float64(row.Ts), Event: event})
	}
	return result, nil
}

// OldestEventSeq returns the oldest event sequence, or nil when the log is empty.
func (s *Store) OldestEventSeq(ctx context.Context) (*int64, error) {
	seq, found, err := queryRow(ctx, s.db, stmt("SELECT seq FROM events ORDER BY seq ASC LIMIT 1"), scanValue[int64])
	if err != nil || !found {
		return nil, err
	}
	return &seq, nil
}

// DeleteEventsBefore removes events whose timestamp is before cutoff.
func (s *Store) DeleteEventsBefore(ctx context.Context, cutoff float64) (int64, error) {
	result, err := s.db.Exec(ctx, stmt("DELETE FROM events WHERE ts < ?", cutoff))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
