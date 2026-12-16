package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"strings"
	"testing"
)

type recordedSocket struct {
	written strings.Builder
	ended   bool
}

func (s *recordedSocket) Write(text string) bool { s.written.WriteString(text); return true }
func (s *recordedSocket) End()                   { s.ended = true }

// testRouting is the routing orchd serves, built as StartRpcServer builds it.
func testRouting(t *testing.T) server.EnvelopeRouting {
	t.Helper()
	routing, err := server.EnvelopeRoutingOf(orchd.Routes)
	if err != nil {
		t.Fatal(err)
	}
	return routing
}

func readEnvelope(t *testing.T, read func([]byte) error, chunk []byte) {
	t.Helper()
	if err := read(chunk); err != nil {
		t.Fatal(err)
	}
}

func TestEnvelopeReaderPassesBareLinesThrough(t *testing.T) {
	var lines []string
	read := server.EnvelopeReader(&recordedSocket{}, server.EnvelopeOptions{Routing: testRouting(t), OnLine: func(line string) { lines = append(lines, line) }})
	readEnvelope(t, read, []byte(`{"id":1,"method":"daemon-status"}`+"\n"+`{"id":2,`))
	readEnvelope(t, read, []byte(`"method":"status"}`+"\n"))
	if len(lines) != 2 || lines[1] != `{"id":2,"method":"status"}` {
		t.Fatalf("lines = %q", lines)
	}
}

func TestEnvelopeReaderTurnsARestCallIntoARequestLine(t *testing.T) {
	var lines []string
	var exchanges int
	read := server.EnvelopeReader(&recordedSocket{}, server.EnvelopeOptions{
		Routing:    testRouting(t),
		OnExchange: func(server.HttpExchange) { exchanges++ },
		OnLine:     func(line string) { lines = append(lines, line) },
	})
	readEnvelope(t, read, []byte("GET /agents/ab12 HTTP/1.1\r\nHost: x\r\n\r\n"))
	if exchanges != 1 || len(lines) != 1 || !strings.HasPrefix(lines[0], `{"id":1,"method":"agent-status"`) || !strings.Contains(lines[0], `"target":"ab12"`) {
		t.Fatalf("exchanges %d lines %q", exchanges, lines)
	}
}

func TestEnvelopeReaderRefusesWhatItCannotRoute(t *testing.T) {
	socket := &recordedSocket{}
	read := server.EnvelopeReader(socket, server.EnvelopeOptions{Routing: testRouting(t), OnLine: func(string) { t.Fatal("a refused call was dispatched") }})
	readEnvelope(t, read, []byte("GET /nowhere HTTP/1.1\r\n"))
	if !strings.HasPrefix(socket.written.String(), "HTTP/1.1 404 Not Found") || !socket.ended {
		t.Fatalf("written %q ended %v", socket.written.String(), socket.ended)
	}
}

func TestEnvelopeReaderRefusesAMissingBearer(t *testing.T) {
	socket := &recordedSocket{}
	token := "secret"
	read := server.EnvelopeReader(socket, server.EnvelopeOptions{Routing: testRouting(t), Token: orchd.Some(token), OnLine: func(string) { t.Fatal("an unauthorized call was dispatched") }})
	readEnvelope(t, read, []byte("GET /agents HTTP/1.1\r\n\r\n"))
	if !strings.HasPrefix(socket.written.String(), "HTTP/1.1 401 Unauthorized") {
		t.Fatalf("written %q", socket.written.String())
	}
}
