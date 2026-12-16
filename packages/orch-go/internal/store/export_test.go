package store

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var AssertStoreRecreatable = assertStoreRecreatable

type EnvironmentRow = environmentRow

var ErrUnitEnded = errUnitEnded
var ErrWaitedOnUnit = errWaitedOnUnit
var GrantRequest = grantRequest

type LeaseRow = leaseRow

var OpenLocation = openLocation
var OpenReadOnly = openReadOnly

type OrphanRow = orphanRow

var ReadOnly = readOnly
var RecordCallerProcess = recordCallerProcess
var Relocate = relocate

type Statement = statement

var Stmt = stmt
var StoreAddress = storeAddress
var StoreExists = storeExists
var StoreFiles = storeFiles

type TaskWithState = taskWithState

func NullableJSONText[T any](value *T) (*string, error) { return nullableJSONText(value) }

func QueryRow[T any](ctx context.Context, q queryer, query statement, scan rowReader[T]) (T, bool, error) {
	return queryRow(ctx, q, query, scan)
}

func ScanValue[T any](scan scanRow) (T, error) { return scanValue[T](scan) }

// DB is the store's connection, for tests of the package.
func (s *Store) DB() *connection { return s.db }

// SetOrchDir points the handle at another directory, for tests of the package.
func (h *Handle) SetOrchDir(dir string) { h.orchDir = dir }

// SetOpts sets the opts of changes, for the external test.
func SetOpts(v *TaskChanges, x json.RawMessage) { v.opts = x }

// AfterUnit runs a hook after the current unit commits, for tests of the package.
func (s *Store) AfterUnit(ctx context.Context, run func(ctx context.Context) error) error {
	return s.afterUnit(ctx, run)
}

func (s *Store) PackMembers(ctx context.Context, rootAgentID types.AgentId) ([]types.AgentRow, error) {
	return s.packMembers(ctx, rootAgentID)
}

func (s *Store) IsLiveAgentIdentity(ctx context.Context, raw json.RawMessage) (bool, error) {
	return s.isLiveAgentIdentity(ctx, raw)
}

func (s *Store) EnsureHostPlexer(ctx context.Context, hostID orchd.HostId, plexerID types.BackendId, version string, since int64) error {
	return s.ensureHostPlexer(ctx, hostID, plexerID, version, since)
}

func (s *Store) HostPlexers(ctx context.Context, hostID *orchd.HostId, plexerID *types.BackendId) ([]hostPlexerRecord, error) {
	return s.hostPlexers(ctx, hostID, plexerID)
}

func (s *Store) EndProcess(ctx context.Context, agent types.HereAgent, now int64) error {
	return s.endProcess(ctx, agent, now)
}

func (s *Store) ClearSpace(ctx context.Context, agentID types.AgentId, now int64) error {
	return s.clearSpace(ctx, agentID, now)
}

func (s *Store) CurrentHandle(ctx context.Context, agentID types.AgentId) (*handleRow, error) {
	return s.currentHandle(ctx, agentID)
}

func (s *Store) OpenLeaseID(ctx context.Context, agentID types.AgentId) (*int64, error) {
	return s.openLeaseID(ctx, agentID)
}

func (s *Store) HandoffLease(ctx context.Context, agentID types.AgentId, from types.OrchId, to types.OrchId, since int64, fence *int64) (int64, error) {
	return s.handoffLease(ctx, agentID, from, to, since, fence)
}

func (s *Store) LeaseHistory(ctx context.Context, agentID types.AgentId) ([]types.Lease, error) {
	return s.leaseHistory(ctx, agentID)
}

func (s *Store) OutboxMessageUnsent(ctx context.Context, id types.DeliveryId) (bool, error) {
	return s.outboxMessageUnsent(ctx, id)
}

func (c *connection) PingContext(ctx context.Context) error { return c.pingContext(ctx) }

// EnsureHost records a host row, as a session agent's registration does first.
func EnsureHost(ctx context.Context, s *Store, host orchd.HostIdentity, createdAt int64) error {
	return s.ensureHost(ctx, host, createdAt)
}
