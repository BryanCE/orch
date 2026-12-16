package client_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// isolatedOrchDir is an orch directory that no daemon listens in, with the temp and home
// directories pointed at empty ones so no discovery file of a real daemon is read.
func isolatedOrchDir(t *testing.T) string {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir, err := os.MkdirTemp("", "orch-rpc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func TestIsNotListening(t *testing.T) {
	if !client.IsNotListening(os.ErrNotExist) || !client.IsNotListening(syscall.ECONNREFUSED) {
		t.Fatal("a missing socket or a refused connection is not listening")
	}
	if client.IsNotListening(errors.New("timed out")) || client.IsNotListening(syscall.EACCES) {
		t.Fatal("another failure is not an absent daemon")
	}
}

func TestDialTimeout(t *testing.T) {
	if got := client.DialTimeout(1500); got != 1500*time.Millisecond {
		t.Fatalf("dialTimeout = %v", got)
	}
}

func TestConnectDaemonWithNothingListeningIsAbsent(t *testing.T) {
	dir := isolatedOrchDir(t)
	conn, err := client.ConnectDaemon(context.Background(), dir, 200)
	if conn != nil {
		_ = conn.Close()
		t.Fatal("connected to a daemon that is not there")
	}
	if err == nil {
		t.Fatal("no error for an absent daemon")
	}
	want := client.NewDaemonAbsentError(types.OrchDir(dir), orchd.Optional[string]{})
	if err.Error() != want.Error() {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestRpcCallOfAnAbsentDaemonIsAbsent(t *testing.T) {
	dir := isolatedOrchDir(t)
	if _, err := client.RpcCall(context.Background(), dir, wire.DaemonStatusCall(), 200); err == nil {
		t.Fatal("a call to an absent daemon answered")
	}
}

func TestReceiveResponseGoesSilentAtTheTimeout(t *testing.T) {
	server, peer := net.Pipe()
	t.Cleanup(func() { _ = server.Close() })
	t.Cleanup(func() { _ = peer.Close() })
	err := client.ReceiveResponse(peer, 50, func(line wire.Line) bool { return false })
	if err == nil {
		t.Fatal("a silent daemon answered")
	}
	want := client.NewDaemonUnreachableError(client.DaemonSilence{Stage: client.DaemonSilenceStageResponse, TimeoutMs: 50})
	if err.Error() != want.Error() {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestReceiveResponseReportsAClosedConnection(t *testing.T) {
	server, peer := net.Pipe()
	t.Cleanup(func() { _ = peer.Close() })
	go func() { _ = server.Close() }()
	err := client.ReceiveResponse(peer, 2000, func(line wire.Line) bool { return false })
	if err == nil || err.Error() != "RPC connection closed" {
		t.Fatalf("error = %v", err)
	}
}

func TestSubscribeEventsKeepsTryingAnAbsentDaemonUntilClosed(t *testing.T) {
	dir := isolatedOrchDir(t)
	base, limit := int64(5), int64(20)
	subscription := client.SubscribeEvents(context.Background(), dir, client.SubscribeOptions{TimeoutMs: 100, ReconnectBaseMs: base, ReconnectCapMs: limit},
		func(types.NotifyEvent, int64) { t.Error("an event came from an absent daemon") },
		func(string) { t.Error("an absent daemon refused") })
	time.Sleep(60 * time.Millisecond)
	if subscription.LastSeq() != 0 {
		t.Fatalf("LastSeq = %d", subscription.LastSeq())
	}
	subscription.Close()
	subscription.Close()
}
