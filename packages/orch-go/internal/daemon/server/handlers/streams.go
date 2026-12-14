package handlers

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// EndStreams ends the CLI streams (orch events, orch monitor) subscribed to this orchd. Each one
// named its process when it subscribed; orchd ends that process, so its reconnect loop goes with it.
func EndStreams(ctx context.Context, state *server.DaemonState) (orchd.EndStreamsResult, error) {
	_ = ctx
	state.Mu.Lock()
	rpcServer := state.Server
	state.Mu.Unlock()
	if rpcServer == nil {
		return orchd.EndStreamsResult{}, nil
	}

	ended := int64(0)
	for _, pid := range rpcServer.StreamPids() {
		process, err := processidentity.ObservedHere(pid, nil)
		if err == nil {
			err = backends.SignalOtherProcess(process, "SIGTERM", backends.SignalOsProcess)
		}
		if err != nil {
			state.Services.Logger.Debug("streams.end-failed", orchlog.Int("pid", int64(pid)), orchlog.Text("error", util.ErrorMessage(err)))
			continue
		}
		ended++
	}
	return orchd.EndStreamsResult{Ended: ended}, nil
}
