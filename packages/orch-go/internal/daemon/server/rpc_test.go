package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// An undefined limit is left out of the recorded arguments.

func TestAfterReplyRunsWhenItsRecordRuns(t *testing.T) {
	record := &server.AfterReplyRecord{}
	ctx := server.WithAfterReply(context.Background(), record)
	runs := 0
	if !server.AfterReply(ctx, func() { runs++ }) {
		t.Fatal("AfterReply reported no request for a ctx that carries one")
	}
	if runs != 0 {
		t.Fatalf("work ran before the record was run: runs = %d", runs)
	}
	record.Run()
	if runs != 1 {
		t.Fatalf("work runs = %d, want 1", runs)
	}
	record.Run()
	if runs != 1 {
		t.Fatalf("a record that has run its work ran it again: runs = %d", runs)
	}
}

func TestAfterReplyWithoutRequestRunsNothing(t *testing.T) {
	runs := 0
	if server.AfterReply(context.Background(), func() { runs++ }) {
		t.Fatal("AfterReply reported queued work for a ctx that belongs to no request")
	}
	if runs != 0 {
		t.Fatalf("work ran without a request: runs = %d", runs)
	}
}

func TestWriteThenRunsWrittenAfterBytesLeave(t *testing.T) {
	client, serverEnd := net.Pipe()
	defer func() {
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	}()
	w := server.NewSocketWriter(serverEnd, logtest.Discard{})
	defer w.Destroy()
	written := make(chan struct{})
	const reply = "reply\n"
	w.WriteThen(reply, func() { close(written) })
	buf := make([]byte, len(reply))
	if _, err := io.ReadFull(client, buf); err != nil {
		t.Fatalf("reading the reply: %v", err)
	}
	if string(buf) != reply {
		t.Fatalf("reply = %q, want %q", buf, reply)
	}
	<-written
}

// A request that waits, as a spawn waits on its plexer, keeps no other request waiting: of two
// requests on one connection, one is answered while the other is still held.
func TestHeldRequestKeepsNoOtherRequestWaiting(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	release := make(chan struct{})
	var calls atomic.Int64
	handlers := types.RpcHandlers{
		"daemon-status": func(context.Context, json.RawMessage, types.RpcEventEmitter, types.RpcRequestContext) (json.RawMessage, error) {
			if calls.Add(1) == 1 {
				<-release
			}
			return json.RawMessage(`{}`), nil
		},
	}
	rpc, err := server.StartRpcServer(ctx, state, handlers, types.RpcServerOptions{Logger: logtest.Discard{}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		close(release)
		if err := rpc.Close(); err != nil {
			t.Error(err)
		}
	})
	conn, err := client.ConnectDaemon(ctx, string(state.Directory), 5000)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	}()
	if _, err := fmt.Fprintln(conn, `{"id":1,"method":"daemon-status"}`+"\n"+`{"id":2,"method":"daemon-status"}`); err != nil {
		t.Fatal(err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("no request was answered while the other was held: %v", err)
	}
	var reply struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal([]byte(line), &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Kind == "error" || calls.Load() != 2 {
		t.Fatalf("answer %s after %d handler calls, want a result with both requests in their handlers", line, calls.Load())
	}
}
