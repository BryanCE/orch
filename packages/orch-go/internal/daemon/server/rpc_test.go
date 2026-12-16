package server_test

import (
	"context"
	"io"
	"net"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRpcParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/rpc.ts") {
		switch call.Fn {
		case "subscriberBehind":
			queued := parity.Arg[int64](t, call, 0)
			// An undefined limit is left out of the recorded arguments.
			var limit *int64
			if len(call.Args) > 1 {
				limit = parity.Arg[*int64](t, call, 1)
			}
			parity.Same(t, call, server.SubscriberBehind(queued, limit))
		default:
			t.Fatalf("no Go port for parity function %q", call.Fn)
		}
	}
}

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
