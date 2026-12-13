package server

import (
	"context"
	"time"

	daemonclient "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const socketAnswerTimeoutMs int64 = 200

// Boot holds values computed once when orchd starts.
type Boot struct {
	CodeHash  string
	StartedAt time.Time
}

// BootState computes the entrypoint hash and records the daemon's start time.
func BootState(getenv func(string) string, entrypoint string, now time.Time) (Boot, error) {
	if configured := getenv("ORCHD_ENTRYPOINT"); configured != "" {
		entrypoint = configured
	}
	hash, err := daemonclient.ComputeCodeHash(entrypoint)
	if err != nil {
		return Boot{}, err
	}
	return Boot{CodeHash: hash, StartedAt: now}, nil
}

// LeaseHolderIsAlive reports whether the orchestrator holding a lease is still alive.
func LeaseHolderIsAlive(ctx context.Context, db *store.Store, holderID string) (bool, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	return processplace.RecordedProcessIsLive(ctx, db, holderID, linked)
}

// SocketAnswers reports whether orchd answers a daemon-status request on its socket.
func SocketAnswers(ctx context.Context, directory types.OrchDir) bool {
	_, err := daemonclient.RequestOnce(ctx, directory, "daemon-status", nil, socketAnswerTimeoutMs)
	return err == nil
}

