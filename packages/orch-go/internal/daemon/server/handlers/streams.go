package handlers

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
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
		process, err := localprocess.ObservedHere(pid, nil)
		if err == nil {
			var target types.LocalProcess
			target.Pid = process.Pid
			target.StartToken = process.StartToken
			target.Brand = "LocalProcess"
			err = backends.SignalOtherProcess(target, "SIGTERM", nil)
		}
		if err != nil {
			state.Services.Logger.Debug("streams.end-failed", map[string]types.LogValue{
				"pid":   logValue(pid),
				"error": logValue(util.ErrorMessage(err)),
			}, nil)
			continue
		}
		ended++
	}
	return orchd.EndStreamsResult{Ended: ended}, nil
}

func logValue(value any) types.LogValue {
	encoded, err := json.Marshal(value)
	if err != nil {
		return types.LogValue(`null`)
	}
	return types.LogValue(encoded)
}
