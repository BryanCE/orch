package server

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func panickingHandler(context.Context, json.RawMessage, types.RpcEventEmitter, types.RpcRequestContext) (any, error) {
	panic("handler blew up")
}

func TestInvokeLogsAHandlerPanicWithItsStack(t *testing.T) {
	logger := logtest.NewRecorder()
	s := &rpcServer{logger: logger}
	_, err := s.invoke(context.Background(), types.RpcHandlers{"boom": panickingHandler}, wire.Request{Method: "boom"}, nil, types.RpcRequestContext{})
	if err == nil || err.Error() != "handler blew up" {
		t.Fatalf("error = %v, want the panic text", err)
	}
	if events := logger.Events(types.LogLevelError); len(events) != 1 || events[0] != "rpc.handler-panic" {
		t.Fatalf("error logs = %v, want one rpc.handler-panic", events)
	}
	record, _ := logger.Last("rpc.handler-panic")
	if panicText, _ := record.Fields["panic"].(types.LogText); !strings.Contains(string(panicText), "handler blew up") {
		t.Fatalf("panic field = %v", record.Fields["panic"])
	}
	if stack, _ := record.Fields["stack"].(types.LogText); !strings.Contains(string(stack), "panickingHandler") {
		t.Fatalf("stack field does not name the handler: %v", record.Fields["stack"])
	}
}
