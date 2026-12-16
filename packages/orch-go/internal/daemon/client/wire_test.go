package client_test

import (
	"encoding/json"
	"io"
	"net"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
)

// errorRecord is an error as the TypeScript case records it: its name, its code and its message.

// absentRecord is a DaemonAbsentError as the TypeScript case records it.

// unreachableRecord is a DaemonUnreachableError as the TypeScript case records it.

// feedChunks writes the chunks into a pipe that read consumes, then waits until read reports its stream has ended. read
// must start its reader in its own goroutine.

// TestWireParity compares each wire function with the TypeScript script's recording.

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
