package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// queryer is what runs one statement: a *sql.DB outside a transaction, a *sql.Tx inside one.
type queryer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// writeAgent runs body in one transaction, then refreshes the agent that body changed.
func (s *Store) writeAgent(ctx context.Context, agentID string, body func(tx *sql.Tx) error) error {
	if err := s.WithTransaction(ctx, body); err != nil {
		return err
	}
	return s.RefreshAgent(ctx, agentID)
}

// leaseOf is a lease row as the store reads it back: its release reason is one a lease closes with, or
// nil for an open lease.
func leaseOf(row AgentLeasesRow) (types.Lease, error) {
	lease := types.Lease{ID: row.ID, AgentID: row.AgentID, OrchID: row.OrchID, Since: float64(row.Since)}
	if row.Until != nil {
		until := float64(*row.Until)
		lease.Until = &until
	}
	if row.ReleaseReason != nil {
		reason := types.LeaseReleaseReason(*row.ReleaseReason)
		if !validLeaseReleaseReason(reason) {
			return types.Lease{}, errors.New("invalid lease release reason")
		}
		lease.ReleaseReason = &reason
	}
	return lease, nil
}

// leasesOf converts rows to leases in the order given. It answers an empty list, not nil, when there are no rows.
func leasesOf(rows []AgentLeasesRow) ([]types.Lease, error) {
	leases := make([]types.Lease, 0, len(rows))
	for _, row := range rows {
		lease, err := leaseOf(row)
		if err != nil {
			return nil, err
		}
		leases = append(leases, lease)
	}
	return leases, nil
}

// validLeaseReleaseReason reports whether reason is one a lease closes with.
func validLeaseReleaseReason(reason types.LeaseReleaseReason) bool {
	switch reason {
	case types.LeaseReleaseReasonReleased, types.LeaseReleaseReasonHandoff, types.LeaseReleaseReasonAdopted, types.LeaseReleaseReasonExpired:
		return true
	}
	return false
}

// openLeaseRow reads the open lease row of agentID, and reports whether the agent holds one.
func openLeaseRow(ctx context.Context, q queryer, agentID string) (AgentLeasesRow, bool, error) {
	row, err := ScanAgentLeases(q.QueryRowContext(ctx, "SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE agent_id = ? AND until IS NULL", agentID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return AgentLeasesRow{}, false, nil
	}
	if err != nil {
		return AgentLeasesRow{}, false, err
	}
	return row, true, nil
}

// openLeaseID returns the fencing token of agentID's open lease, or nil when the agent is unleased.
func openLeaseID(ctx context.Context, q queryer, agentID string) (*int64, error) {
	row, found, err := openLeaseRow(ctx, q, agentID)
	if err != nil || !found {
		return nil, err
	}
	return &row.ID, nil
}

// insertLease opens a lease for orchID on agentID since the instant given, and answers its id.
func insertLease(ctx context.Context, tx *sql.Tx, agentID, orchID string, since int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "INSERT INTO "+AgentLeasesTable+" (agent_id, orch_id, since) VALUES (?, ?, ?) RETURNING id", agentID, orchID, since).Scan(&id)
	return id, err
}

// closeLease closes the open lease of agentID at until, with reason. A nil orchID closes whoever holds
// it, which is expiry, and nobody asserts that. A non-nil fence must be the open lease's id: a holder that
// carries an id superseded by a later holding is refused before any row changes.
func closeLease(ctx context.Context, tx *sql.Tx, agentID string, orchID *string, until int64, reason types.LeaseReleaseReason, fence *int64) error {
	if fence != nil {
		current, err := openLeaseID(ctx, tx, agentID)
		if err != nil {
			return err
		}
		if current == nil || *current != *fence {
			return errors.New("stale_fence")
		}
	}
	query := "UPDATE " + AgentLeasesTable + " SET until = ?, release_reason = ? WHERE agent_id = ? AND until IS NULL"
	args := []any{until, string(reason), agentID}
	if orchID != nil {
		query += " AND orch_id = ?"
		args = append(args, *orchID)
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		if orchID == nil {
			return errors.New("no_lease")
		}
		return errors.New("lease_holder")
	}
	return nil
}

// OpenLeaseID returns the fencing token of the open lease on agentID, or nil when the agent is unleased.
// Every holding is an INSERT and ids only grow, so the id a holder was handed at acquire time identifies
// that holding and no later one.
func (s *Store) OpenLeaseID(ctx context.Context, agentID string) (*int64, error) {
	return openLeaseID(ctx, s.db, agentID)
}

// AcquireLeaseIn opens a lease on agentID for orchID since the instant given, inside tx, and answers its id.
// It refuses when the agent already has an open lease.
func AcquireLeaseIn(ctx context.Context, tx *sql.Tx, agentID, orchID string, since int64) (int64, error) {
	_, found, err := openLeaseRow(ctx, tx, agentID)
	if err != nil {
		return 0, err
	}
	if found {
		return 0, errors.New("one_lease")
	}
	return insertLease(ctx, tx, agentID, orchID, since)
}

// AcquireLease opens a lease on agentID for orchID since the instant given, and answers its id. It refuses
// when the agent already has an open lease.
func (s *Store) AcquireLease(ctx context.Context, agentID, orchID string, since int64) (int64, error) {
	var id int64
	err := s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		var err error
		id, err = AcquireLeaseIn(ctx, tx, agentID, orchID, since)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// ReleaseLease closes orchID's open lease on agentID at until, as released. A non-nil fence must be the
// open lease's id.
func (s *Store) ReleaseLease(ctx context.Context, agentID, orchID string, until int64, fence *int64) error {
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return closeLease(ctx, tx, agentID, &orchID, until, types.LeaseReleaseReasonReleased, fence)
	})
}

// ExpireLease closes whoever holds the open lease on agentID at until, as expired.
func (s *Store) ExpireLease(ctx context.Context, agentID string, until int64) error {
	return s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		return closeLease(ctx, tx, agentID, nil, until, types.LeaseReleaseReasonExpired, nil)
	})
}

// HandoffLease closes from's open lease on agentID at since, as handed off, and opens one for to from the
// same instant. It answers the new lease's id. A non-nil fence must be the open lease's id.
func (s *Store) HandoffLease(ctx context.Context, agentID, from, to string, since int64, fence *int64) (int64, error) {
	var id int64
	err := s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		if err := closeLease(ctx, tx, agentID, &from, since, types.LeaseReleaseReasonHandoff, fence); err != nil {
			return err
		}
		var err error
		id, err = insertLease(ctx, tx, agentID, to, since)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// AdoptLease gives orchID the lease on agentID since the instant given. An open lease held by anyone else
// closes as adopted first, and the new lease's id is answered.
func (s *Store) AdoptLease(ctx context.Context, agentID, orchID string, since int64) (int64, error) {
	var id int64
	err := s.writeAgent(ctx, agentID, func(tx *sql.Tx) error {
		_, found, err := openLeaseRow(ctx, tx, agentID)
		if err != nil {
			return err
		}
		if found {
			if err := closeLease(ctx, tx, agentID, nil, since, types.LeaseReleaseReasonAdopted, nil); err != nil {
				return err
			}
		}
		id, err = insertLease(ctx, tx, agentID, orchID, since)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// CurrentLease returns the open lease on agentID, or nil when the agent is unleased.
func (s *Store) CurrentLease(ctx context.Context, agentID string) (*types.Lease, error) {
	row, found, err := openLeaseRow(ctx, s.db, agentID)
	if err != nil || !found {
		return nil, err
	}
	lease, err := leaseOf(row)
	if err != nil {
		return nil, err
	}
	return &lease, nil
}

// HoldsLease reports whether holder holds the open lease on agentID.
func (s *Store) HoldsLease(ctx context.Context, agentID, holder string) (bool, error) {
	lease, err := s.CurrentLease(ctx, agentID)
	if err != nil {
		return false, err
	}
	return lease != nil && lease.OrchID == holder, nil
}

// LeaseHistory returns every lease agentID has ever had, oldest first. History is read from the lease
// trail, never inferred from whoever holds the agent now.
func (s *Store) LeaseHistory(ctx context.Context, agentID string) ([]types.Lease, error) {
	rows, err := queryRows(ctx, s, "SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE agent_id = ? ORDER BY id ASC", []any{agentID}, ScanAgentLeases)
	if err != nil {
		return nil, err
	}
	return leasesOf(rows)
}

// LeasesByOrch returns the open leases orchID holds, oldest first.
func (s *Store) LeasesByOrch(ctx context.Context, orchID string) ([]types.Lease, error) {
	rows, err := queryRows(ctx, s, "SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE orch_id = ? AND until IS NULL ORDER BY id ASC", []any{orchID}, ScanAgentLeases)
	if err != nil {
		return nil, err
	}
	return leasesOf(rows)
}
