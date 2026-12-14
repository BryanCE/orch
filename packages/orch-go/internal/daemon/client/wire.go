package client

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DaemonAbsentError is the error for a daemon nothing holds: every dial was refused or found no endpoint at all.
type DaemonAbsentError struct {
	Code      string
	OrchDir   types.OrchDir
	LastEvent *string
}

// NewDaemonAbsentError makes the error for an orch dir with no daemon, naming the last event orchd logged when one is known.
func NewDaemonAbsentError(orchDir types.OrchDir, lastEvent *string) *DaemonAbsentError {
	return &DaemonAbsentError{Code: "DAEMON_ABSENT", OrchDir: orchDir, LastEvent: lastEvent}
}

// Error returns the one wording every caller prints.
func (e *DaemonAbsentError) Error() string {
	message := fmt.Sprintf("orchd daemon is absent (%s)", e.OrchDir)
	if e.LastEvent != nil {
		message += "; orchd last logged " + *e.LastEvent
	}
	return message
}

// DaemonSilenceStage is how far a request got before its budget ran out.
type DaemonSilenceStage string

const (
	DaemonSilenceStageConnect  DaemonSilenceStage = "connect"  // orchd never saw the request: the dial outran its budget
	DaemonSilenceStageResponse DaemonSilenceStage = "response" // orchd holds the request and may have acted on it
)

// Valid reports whether the stage is one of the declared stages.
func (s DaemonSilenceStage) Valid() bool {
	switch s {
	case DaemonSilenceStageConnect, DaemonSilenceStageResponse:
		return true
	default:
		return false
	}
}

// DaemonSilence is how far a request got before its budget ran out. At response orchd holds the request and may have
// acted on it; at connect it never saw it.
type DaemonSilence struct {
	Stage     DaemonSilenceStage `json:"stage"`
	TimeoutMs int64              `json:"timeoutMs"`
}

// DaemonUnreachableError is the error for a dial or request that outran its budget. Says nothing about liveness.
type DaemonUnreachableError struct {
	Code    string
	Silence DaemonSilence
}

// NewDaemonUnreachableError makes the error for a dial or request that outran the budget in silence.
func NewDaemonUnreachableError(silence DaemonSilence) *DaemonUnreachableError {
	return &DaemonUnreachableError{Code: "DAEMON_UNREACHABLE", Silence: silence}
}

// Error names how long orchd was silent and at which stage.
func (e *DaemonUnreachableError) Error() string {
	return fmt.Sprintf("orchd did not answer within %dms (%s); its liveness is unknown", e.Silence.TimeoutMs, e.Silence.Stage)
}

// RpcError is the error a failed RPC call returns: the code orchd gave and its message.
type RpcError struct {
	Code    orchd.ErrorCode
	Message string
}

// NewRpcError makes the error for one failed RPC call.
func NewRpcError(code orchd.ErrorCode, message string) *RpcError {
	return &RpcError{Code: code, Message: message}
}

// Error returns the message orchd gave.
func (e *RpcError) Error() string {
	return e.Message
}

// EndpointPaths returns the endpoint paths of the daemon: the live registration's when one is running for this orch
// dir, else the paths the runtime files of the orch dir name.
func EndpointPaths(getenv func(string) string, hostOS string, tempDir, home string, orchDir types.OrchDir) types.EndpointPaths {
	if registration := LiveDaemonRegistration(getenv, hostOS, tempDir, home, &orchDir); registration != nil {
		return types.EndpointPaths{Socket: registration.Socket, Port: registration.Port, Token: registration.Token}
	}
	files := DaemonRuntimeFiles(orchDir)
	return types.EndpointPaths{Socket: files.Socket, Port: files.Port, Token: files.Token}
}

// WriteEncodedLine writes one already-encoded line to a live socket. A write to a socket that is gone is dropped.
func WriteEncodedLine(conn net.Conn, encoded string) {
	_, _ = io.WriteString(conn, encoded)
}

// LineResponse encodes a server line and writes it to the socket.
func LineResponse(conn net.Conn, line any) {
	WriteEncodedLine(conn, wire.EncodeLine(line))
}

// ResponseError is the error an error line carries, as an RpcError.
func ResponseError(line orchd.ServerLineError) *RpcError {
	return NewRpcError(line.Error.Code, line.Error.Message)
}

// FramedLineReader calls onLine with each newline-terminated line the stream carries. It reads in its own goroutine and
// returns at once.
func FramedLineReader(stream io.Reader, onLine func(line string)) {
	go scanLines(stream, onLine, nil)
}

// ReadRpcLines calls onLine with each server line the stream carries. Blank and malformed lines are skipped. It reads in
// its own goroutine and returns at once.
func ReadRpcLines(stream io.Reader, onLine func(line wire.Line)) {
	go decodeScan(stream, onLine, nil)
}

// scanLines reads the stream until it ends, calling onLine with each line it terminates. A line the stream ends before
// its newline is dropped. onEnd, when set, runs once the stream has ended.
func scanLines(stream io.Reader, onLine func(line string), onEnd func()) {
	if onEnd != nil {
		defer onEnd()
	}
	reader := bufio.NewReader(stream)
	for {
		raw, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		onLine(strings.TrimSuffix(raw, "\n"))
	}
}

// decodeScan reads the stream until it ends, calling onLine with each line that decodes as a server line.
func decodeScan(stream io.Reader, onLine func(line wire.Line), onEnd func()) {
	scanLines(stream, func(raw string) {
		if line := wire.DecodeLine(raw); line != nil && onLine != nil {
			onLine(line)
		}
	}, onEnd)
}
