package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func failingHandler(context.Context, json.RawMessage, types.RpcEventEmitter, types.RpcRequestContext) (json.RawMessage, error) {
	return nil, errors.New("handler failed")
}

func TestInvokeReturnsHandlerError(t *testing.T) {
	s := &server.RpcServer{}
	_, err := s.invoke(context.Background(), types.RpcHandlers{"boom": failingHandler}, wire.Request{Method: "boom"}, nil, types.RpcRequestContext{})
	if err == nil || err.Error() != "handler failed" {
		t.Fatalf("error = %v, want handler error", err)
	}
}
