package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// HolderIsDead is whether a lock's holder is dead, given the linked hosts. A holder on a host orch cannot
// ask right now is unknown, never dead.
func HolderIsDead(ctx context.Context, liveness *processplace.Liveness, linked map[orchd.HostId]store.LinkedHost, row store.CommandLockRow) (bool, error) {
	state, err := liveness.Process(ctx, store.LockHolder(row), linked)
	if err != nil {
		return false, err
	}
	return state == orchd.LivenessDead, nil
}

// ReleaseDeadHolders releases every lock whose holder is dead, and wakes the requests waiting on each
// pattern released on locks.
func ReleaseDeadHolders(ctx context.Context, liveness *processplace.Liveness, db *store.Store, locks *Waiters) error {
	rows, err := db.SelectAllCommandLocks(ctx)
	if err != nil {
		return err
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		dead, err := HolderIsDead(ctx, liveness, linked, row)
		if err != nil {
			return err
		}
		if !dead {
			continue
		}
		patterns, err := db.ReleaseCommandLocks(ctx, store.LockHolder(row))
		if err != nil {
			return err
		}
		for _, pattern := range patterns {
			locks.Changed(pattern)
		}
	}
	return nil
}
