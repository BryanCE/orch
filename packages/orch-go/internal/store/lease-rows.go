package store

import (
	"context"
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// writeAgent runs body in one transaction, then refreshes the agent that body changed.
func (s *Store) writeAgent(ctx context.Context, agentID types.AgentId, body func(ctx context.Context) error) error {
	if err := s.Atomically(ctx, body); err != nil {
		return err
	}
	return s.RefreshAgent(ctx, agentID)
}

// leaseOf is a lease row as the store reads it back: its release reason is one a lease closes with, or
// nil for an open lease.
func leaseOf(row AgentLeasesRow) (types.Lease, error) {
	lease := types.Lease{ID: row.ID, AgentID: types.AgentId(row.AgentID), OrchID: types.OrchId(row.OrchID), Since: float64(row.Since)}
	if row.Until.Set {
		until := float64(row.Until.Value)
		lease.Until = orchd.Some(until)
	}
	if row.ReleaseReason.Set {
		reason := types.LeaseReleaseReason(row.ReleaseReason.Value)
		if !validLeaseReleaseReason(reason) {
			return types.Lease{}, errors.New("invalid lease release reason")
		}
		lease.ReleaseReason = orchd.Some(reason)
	}
	return lease, nil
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
func openLeaseRow(ctx context.Context, q queryer, agentID types.AgentId) (AgentLeasesRow, bool, error) {
	row, found, err := queryRow(ctx, q, stmt("SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE agent_id = ? AND until IS NULL", agentID), ScanAgentLeases)
	if err != nil || !found {
		return AgentLeasesRow{}, found, err
	}
	if err != nil {
		return AgentLeasesRow{}, false, err
	}
	return row, true, nil
}

// openLeaseID returns the fencing token of agentID's open lease, or nil when the agent is unleased.
func openLeaseID(ctx context.Context, q queryer, agentID types.AgentId) (*int64, error) {
	row, found, err := openLeaseRow(ctx, q, agentID)
	if err != nil || !found {
		return nil, err
	}
	return &row.ID, nil
}

// insertLease opens a lease for orchID on agentID since the instant given, and answers its id.
func insertLease(ctx context.Context, tx queryer, agentID types.AgentId, orchID types.OrchId, since int64) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, stmt("INSERT INTO "+AgentLeasesTable+" (agent_id, orch_id, since) VALUES (?, ?, ?) RETURNING id", agentID, orchID, since))(&id)
	return id, err
}

// closeLease closes the open lease of agentID at until, with reason. A nil orchID closes whoever holds
// it, which is expiry, and nobody asserts that. A non-nil fence must be the open lease's id: a holder that
// carries an id superseded by a later holding is refused before any row changes.
func closeLease(ctx context.Context, tx queryer, agentID types.AgentId, orchID *types.OrchId, until int64, reason types.LeaseReleaseReason, fence *int64) error {
	if fence != nil {
		current, err := openLeaseID(ctx, tx, agentID)
		if err != nil {
			return err
		}
		if current == nil || *current != *fence {
			return errors.New("stale_fence")
		}
	}
	query := stmt("UPDATE "+AgentLeasesTable+" SET until = ?, release_reason = ? WHERE agent_id = ? AND until IS NULL", until, string(reason), agentID)
	if orchID != nil {
		query = query.and(" AND orch_id = ?", *orchID)
	}
	refusal := errors.New("lease_holder")
	if orchID == nil {
		refusal = errors.New("no_lease")
	}
	return execOne(ctx, tx, query, refusal)
}

// openLeaseID returns the fencing token of the open lease on agentID, or nil when the agent is unleased.
// Every holding is an INSERT and ids only grow, so the id a holder was handed at acquire time identifies
// that holding and no later one.
func (s *Store) openLeaseID(ctx context.Context, agentID types.AgentId) (*int64, error) {
	return openLeaseID(ctx, s.db, agentID)
}

// acquireLease opens a lease on agentID for orchID since the instant given,, and answers its id.
// It refuses when the agent already has an open lease.
func acquireLease(ctx context.Context, q queryer, agentID types.AgentId, orchID types.OrchId, since int64) (int64, error) {
	_, found, err := openLeaseRow(ctx, q, agentID)
	if err != nil {
		return 0, err
	}
	if found {
		return 0, errors.New("one_lease")
	}
	return insertLease(ctx, q, agentID, orchID, since)
}

// AcquireLease opens a lease on agentID for orchID since the instant given, and answers its id. It refuses
// when the agent already has an open lease.
func (s *Store) AcquireLease(ctx context.Context, agentID types.AgentId, orchID types.OrchId, since int64) (int64, error) {
	var id int64
	err := s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		var err error
		id, err = acquireLease(ctx, s.db, agentID, orchID, since)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// ReleaseLease closes orchID's open lease on agentID at until, as released. A non-nil fence must be the
// open lease's id.
func (s *Store) ReleaseLease(ctx context.Context, agentID types.AgentId, orchID types.OrchId, until int64, fence *int64) error {
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return closeLease(ctx, s.db, agentID, &orchID, until, types.LeaseReleaseReasonReleased, fence)
	})
}

// ExpireLease closes whoever holds the open lease on agentID at until, as expired.
func (s *Store) ExpireLease(ctx context.Context, agentID types.AgentId, until int64) error {
	return s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		return closeLease(ctx, s.db, agentID, nil, until, types.LeaseReleaseReasonExpired, nil)
	})
}

// handoffLease closes from's open lease on agentID at since, as handed off, and opens one for to from the
// same instant. It answers the new lease's id. A non-nil fence must be the open lease's id.
func (s *Store) handoffLease(ctx context.Context, agentID types.AgentId, from types.OrchId, to types.OrchId, since int64, fence *int64) (int64, error) {
	var id int64
	err := s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		if err := closeLease(ctx, s.db, agentID, &from, since, types.LeaseReleaseReasonHandoff, fence); err != nil {
			return err
		}
		var err error
		id, err = insertLease(ctx, s.db, agentID, to, since)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// AdoptLease gives orchID the lease on agentID since the instant given. An open lease held by anyone else
// closes as adopted first, and the new lease's id is answered.
func (s *Store) AdoptLease(ctx context.Context, agentID types.AgentId, orchID types.OrchId, since int64) (int64, error) {
	var id int64
	err := s.writeAgent(ctx, agentID, func(ctx context.Context) error {
		_, found, err := openLeaseRow(ctx, s.db, agentID)
		if err != nil {
			return err
		}
		if found {
			if err := closeLease(ctx, s.db, agentID, nil, since, types.LeaseReleaseReasonAdopted, nil); err != nil {
				return err
			}
		}
		id, err = insertLease(ctx, s.db, agentID, orchID, since)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// CurrentLease returns the open lease on agentID, or nil when the agent is unleased.
func (s *Store) CurrentLease(ctx context.Context, agentID types.AgentId) (*types.Lease, error) {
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
func (s *Store) HoldsLease(ctx context.Context, agentID types.AgentId, holder string) (bool, error) {
	lease, err := s.CurrentLease(ctx, agentID)
	if err != nil {
		return false, err
	}
	return lease != nil && lease.OrchID == types.OrchId(holder), nil
}

// leaseHistory returns every lease agentID has ever had, oldest first. History is read from the lease
// trail, never inferred from whoever holds the agent now.
func (s *Store) leaseHistory(ctx context.Context, agentID types.AgentId) ([]types.Lease, error) {
	return queryRecords(ctx, s.db, stmt("SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE agent_id = ? ORDER BY id ASC", agentID), ScanAgentLeases, leaseOf)
}

// LeasesByOrch returns the open leases orchID holds, oldest first.
func (s *Store) LeasesByOrch(ctx context.Context, orchID types.OrchId) ([]types.Lease, error) {
	return queryRecords(ctx, s.db, stmt("SELECT "+AgentLeasesColumns+" FROM "+AgentLeasesTable+" WHERE orch_id = ? AND until IS NULL ORDER BY id ASC", orchID), ScanAgentLeases, leaseOf)
}
