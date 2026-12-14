package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// HolderIsDead is whether a lock's holder is dead, given the linked hosts. A holder on a host orch cannot
// ask right now is unknown, never dead.
func HolderIsDead(probe processidentity.InstanceProbe, linked map[orchd.HostId]store.LinkedHost, row store.CommandLockRow) (bool, error) {
	liveness, err := processplace.ProcessLiveness(probe, store.LockHolder(row), linked)
	if err != nil {
		return false, err
	}
	return liveness == orchd.LivenessDead, nil
}

// ReleaseDeadHolders releases every lock whose holder is dead, and wakes the requests waiting on each
// pattern released.
func ReleaseDeadHolders(ctx context.Context, probe processidentity.InstanceProbe, db *store.Store) error {
	rows, err := db.SelectAllCommandLocks(ctx)
	if err != nil {
		return err
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		dead, err := HolderIsDead(probe, linked, row)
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
			LockWaiters.Changed(pattern)
		}
	}
	return nil
}
