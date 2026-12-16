package client_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"io"
	"net"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// errorRecord is an error as the TypeScript case records it: its name, its code and its message.
type errorRecord struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// absentRecord is a DaemonAbsentError as the TypeScript case records it.
type absentRecord struct {
	Name      string             `json:"name"`
	Code      string             `json:"code"`
	Message   string             `json:"message"`
	LastEvent types.Null[string] `json:"lastEvent"`
}

// unreachableRecord is a DaemonUnreachableError as the TypeScript case records it.
type unreachableRecord struct {
	Name    string               `json:"name"`
	Code    string               `json:"code"`
	Message string               `json:"message"`
	Silence client.DaemonSilence `json:"silence"`
}

// feedChunks writes the chunks into a pipe that read consumes, then waits until read reports its stream has ended. read
// must start its reader in its own goroutine.
func feedChunks(t *testing.T, chunks []string, read func(stream io.Reader, done func())) {
	t.Helper()
	reader, writer := io.Pipe()
	done := make(chan struct{})
	read(reader, func() { close(done) })
	for _, chunk := range chunks {
		if _, err := io.WriteString(writer, chunk); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-t.Context().Done():
		t.Fatal("the reader did not end")
	}
}

// TestWireParity compares each wire function with the TypeScript script's recording.
func TestWireParity(t *testing.T) {
	base := t.TempDir()
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/wire.ts") {
		switch call.Fn {
		case "endpointPaths":
			orch := inBase(parity.Arg[string](t, call, 0), base)
			discovery := inBase(parity.Arg[string](t, call, 1), base)
			getenv := func(key string) string {
				if key == "ORCH_DAEMON_DISCOVERY_DIR" {
					return discovery
				}
				return ""
			}
			sameScrubbed(t, call, base, client.EndpointPaths(getenv, "linux", "", "", types.OrchDir(orch)))
		case "responseError":
			failure := client.ResponseError(parity.Arg[orchd.ServerLineError](t, call, 0))
			sameScrubbed(t, call, base, errorRecord{Name: "RpcError", Code: string(failure.Code), Message: failure.Message})
		case "DaemonAbsentError":
			lastEventValue := parity.Arg[orchd.Optional[string]](t, call, 1)
			lastEvent := types.Null[string]{}
			if lastEventValue.Set {
				lastEvent = types.Null[string]{Set: true, Value: lastEventValue.Value}
			}
			absent := client.NewDaemonAbsentError(types.OrchDir(inBase(parity.Arg[string](t, call, 0), base)), lastEventValue)
			sameScrubbed(t, call, base, absentRecord{Name: "DaemonAbsentError", Code: absent.Code, Message: absent.Error(), LastEvent: lastEvent})
		case "DaemonUnreachableError":
			unreachable := client.NewDaemonUnreachableError(parity.Arg[client.DaemonSilence](t, call, 0))
			sameScrubbed(t, call, base, unreachableRecord{Name: "DaemonUnreachableError", Code: unreachable.Code, Message: unreachable.Error(), Silence: unreachable.Silence})
		case "RpcError":
			failure := client.NewRpcError(parity.Arg[orchd.ErrorCode](t, call, 0), parity.Arg[string](t, call, 1))
			sameScrubbed(t, call, base, errorRecord{Name: "RpcError", Code: string(failure.Code), Message: failure.Message})
		case "framedLineReader":
			lines := []string{}
			feedChunks(t, parity.Arg[[]string](t, call, 0), func(stream io.Reader, done func()) {
				go client.ScanLines(stream, func(line string) { lines = append(lines, line) }, done)
			})
			sameScrubbed(t, call, base, lines)
		case "readRpcLines":
			lines := []any{}
			feedChunks(t, parity.Arg[[]string](t, call, 0), func(stream io.Reader, done func()) {
				go client.DecodeScan(stream, func(line wire.Line) { lines = append(lines, line) }, done)
			})
			sameScrubbed(t, call, base, lines)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

// TestFramedLineReaderDeliversLines checks the exported reader, which returns at once and delivers each line from its
// own goroutine. The last line is a sentinel, so the test knows when the others have arrived.
func TestFramedLineReaderDeliversLines(t *testing.T) {
	reader, writer := io.Pipe()
	got := make(chan string, 8)
	client.FramedLineReader(reader, func(line string) { got <- line })
	go func() {
		for _, chunk := range []string{"a\nb", "c\n", "done\n"} {
			_, _ = io.WriteString(writer, chunk)
		}
		_ = writer.Close()
	}()
	for _, want := range []string{"a", "bc", "done"} {
		select {
		case line := <-got:
			if line != want {
				t.Errorf("line %q, want %q", line, want)
			}
		case <-t.Context().Done():
			t.Fatal("no line arrived")
		}
	}
}

// TestLineResponseWritesOneLine checks that a response is written as one newline-terminated line.
func TestLineResponseWritesOneLine(t *testing.T) {
	server, peer := net.Pipe()
	go func() {
		if err := client.LineResponse(server, json.RawMessage(`{"kind":"reply"}`)); err != nil {
			t.Errorf("write response: %v", err)
		}
		if err := server.Close(); err != nil {
			t.Errorf("close response socket: %v", err)
		}
	}()
	data, err := io.ReadAll(peer)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{\"kind\":\"reply\"}\n" {
		t.Errorf("wrote %q", data)
	}
}

// TestWriteEncodedLineDropsClosedSocket checks that a write to a socket that is gone returns without a panic.
func TestWriteEncodedLineDropsClosedSocket(t *testing.T) {
	server, peer := net.Pipe()
	if err := peer.Close(); err != nil {
		t.Fatalf("close client socket: %v", err)
	}
	if err := server.Close(); err != nil {
		t.Fatalf("close server socket: %v", err)
	}
	if err := client.WriteEncodedLine(server, "{\"kind\":\"reply\"}\n"); err == nil {
		t.Fatal("write to closed socket succeeded")
	}
}
