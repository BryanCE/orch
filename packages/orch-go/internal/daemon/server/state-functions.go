package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"time"

	daemonclient "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const socketAnswerTimeoutMs int64 = 200

// Boot is what this orchd process is, read once when it starts: the file it runs, that file's hash,
// and when it started. The lock, the status reply and the event log id all state these values.
type Boot struct {
	Entrypoint string
	CodeHash   string
	StartedAt  time.Time
}

// BootState reads the hash of the orchd file this process runs and records the start time.
func BootState(entrypoint string, now time.Time) (Boot, error) {
	hash, err := daemonclient.ComputeCodeHash(entrypoint)
	if err != nil {
		return Boot{}, err
	}
	return Boot{Entrypoint: entrypoint, CodeHash: hash, StartedAt: now}, nil
}

// LeaseHolderIsAlive reports whether the orchestrator holding a lease is still alive.
func LeaseHolderIsAlive(ctx context.Context, probe processidentity.InstanceProbe, db *store.Store, holderID string) (bool, error) {
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return false, err
	}
	return processplace.RecordedProcessIsLive(probe, ctx, db, holderID, linked)
}

// SocketAnswers reports whether orchd answers a daemon-status request on its socket.
func SocketAnswers(ctx context.Context, directory types.OrchDir) bool {
	_, err := daemonclient.RpcCall(ctx, string(directory), wire.DaemonStatusCall(), socketAnswerTimeoutMs)
	return err == nil
}
