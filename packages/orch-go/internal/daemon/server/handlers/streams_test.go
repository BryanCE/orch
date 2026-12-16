package handlers_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type streamsTestServer struct {
	types.RpcServer
	pids []int64
}

func (s streamsTestServer) StreamPids() []int64 { return s.pids }

type streamsTestLogger struct {
	types.Logger
	debugCalls *int
	t          *testing.T
}

func (l streamsTestLogger) Debug(event string, fields ...types.LogField) {
	if l.t != nil {
		l.t.Log(event, fields)
	}
	if l.debugCalls != nil {
		*l.debugCalls++
	}
}

func TestEndStreamsSignalsEachStreamProcess(t *testing.T) {
	processtest.HoldChild()
	command := processtest.StartChild(t, "TestEndStreamsSignalsEachStreamProcess")

	state := &server.DaemonState{
		Services: types.DaemonServices{Logger: streamsTestLogger{t: t}},
		Server:   streamsTestServer{pids: []int64{int64(command.Process.Pid)}},
	}
	got, err := handlers.EndStreams(context.Background(), state)
	if err != nil {
		t.Fatal(err)
	}
	if got.Ended != 1 {
		t.Fatalf("ended = %d, want 1", got.Ended)
	}
	if err := command.Wait(); err == nil {
		t.Fatal("stream process exited without being signaled")
	}
}

func TestEndStreamsLogsUnsignalableProcess(t *testing.T) {
	debugCalls := 0
	state := &server.DaemonState{
		Services: types.DaemonServices{Logger: streamsTestLogger{debugCalls: &debugCalls}},
		Server:   streamsTestServer{pids: []int64{-1}},
	}
	got, err := handlers.EndStreams(context.Background(), state)
	if err != nil {
		t.Fatal(err)
	}
	if got.Ended != 0 || debugCalls != 1 {
		t.Fatalf("ended = %d, debug calls = %d, want 0 and 1", got.Ended, debugCalls)
	}
}
