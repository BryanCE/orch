package table

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var HarnessReportIgnored = harnessReportIgnored
var ReceiptID = receiptID
var NotifyEvent = notifyEvent
var GovernedAs = governedAs

func Waking[P, R any](state *server.DaemonState, handler func(ctx context.Context, params P) (R, error)) func(ctx context.Context, params P) (R, error) {
	return waking(state, handler)
}

func OnceReply[R any](receipts *server.Receipts, id string, run func() (R, error)) (R, error) {
	return onceReply(receipts, id, run)
}

func WithState[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return withState(state, handler)
}

func WithStore[P, R any](state *server.DaemonState, handler func(ctx context.Context, db *store.Store, params P) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return withStore(state, handler)
}

func WithContext[P, R any](state *server.DaemonState, handler func(ctx context.Context, state *server.DaemonState, params P, request types.RpcRequestContext) (R, error)) func(context.Context, P, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return withContext(state, handler)
}

func Bare[R any](handler func(ctx context.Context) (R, error)) func(context.Context, types.RpcEventEmitter, types.RpcRequestContext) (R, error) {
	return bare(handler)
}
