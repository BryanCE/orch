// Package clienttest holds the fake orchd that the client tests and the command tests share. It is imported only by
// _test.go files.
package clienttest

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// Mode is how a Fake answers each request line. The TypeScript fake in
// packages/orch/scripts/parity/daemon/client/fake-orchd.ts answers the same way, byte for byte, for the first four.
type Mode string

const (
	// ModeAccept answers every request with a reply carrying {"ok":true}.
	ModeAccept Mode = "accept"
	// ModeRefuse answers every request with an INVALID_PARAMS error line.
	ModeRefuse Mode = "refuse"
	// modeSilent reads each request and never answers it.
	modeSilent Mode = "silent"
	// ModeClose closes the connection on the first request.
	ModeClose Mode = "close"
	// modeAnswers answers each request by its method, through the answer function the test gives. The TypeScript fake
	// has no such mode: the parity cases use the four above.
	modeAnswers Mode = "answers"
)

// Reply is what a modeAnswers Fake gives one request: a result, a refusal, or a hang up before any reply.
type Reply struct {
	// Hangup closes the connection without a reply.
	Hangup bool
	// Refused answers the request with an INVALID_PARAMS error line.
	Refused bool
	// Result is the JSON text of the reply's result when neither Hangup nor Refused is set.
	Result string
}

// Fake listens where orchd would, answers each request line from its Mode, and keeps the request lines it was sent.
type Fake struct {
	mode     Mode
	answer   func(request string) Reply
	listener net.Listener
	mu       sync.Mutex
	sent     []string
	conns    []net.Conn
}

// Serve starts a Fake in dir in the given Mode: on orchd.sock for transport "unix", or on a loopback port that it
// writes to orchd.port for any other transport. The Fake stops when the test ends.
func Serve(t *testing.T, dir string, mode Mode, transport string) *Fake {
	t.Helper()
	return serveFake(t, dir, &Fake{mode: mode}, transport)
}

// Dir is a short temp folder for a fake orchd: a Unix socket path on Windows holds at most 108 bytes, and t.TempDir() grows with the test name.
func Dir(t *testing.T) string {
	dir, err := os.MkdirTemp("", "orch")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return dir
}

// ServeAnswers starts a Fake on orchd.sock in dir that answers each request by its method. The Fake stops when the test
// ends.
func ServeAnswers(t *testing.T, dir string, answer func(method string) Reply) *Fake {
	t.Helper()
	return ServeRequests(t, dir, func(request string) Reply {
		return answer(requestMethod(request))
	})
}

// ServeRequests starts a Fake on orchd.sock in dir that answers each request by its whole request line, so the answer
// can read the request's params. The Fake stops when the test ends.
func ServeRequests(t *testing.T, dir string, answer func(request string) Reply) *Fake {
	t.Helper()
	return serveFake(t, dir, &Fake{mode: modeAnswers, answer: answer}, "unix")
}

// serveFake starts fake on the transport, as Serve describes.
func serveFake(t *testing.T, dir string, fake *Fake, transport string) *Fake {
	t.Helper()
	var err error
	if transport == "unix" {
		fake.listener, err = net.Listen("unix", filepath.Join(dir, orchd.DaemonFilesSocket))
	} else {
		fake.listener, err = net.Listen("tcp", net.JoinHostPort(orchd.NetworkLoopbackHost, "0"))
	}
	if err != nil {
		t.Fatal(err)
	}
	if transport != "unix" {
		var port int
		switch address := fake.listener.Addr().(type) {
		case *net.TCPAddr:
			port = address.Port
		default:
			t.Fatalf("listener address is %T, not a TCP address", fake.listener.Addr())
		}
		if err := os.WriteFile(filepath.Join(dir, orchd.DaemonFilesPort), []byte(strconv.Itoa(port)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	go fake.accept(t)
	t.Cleanup(func() {
		if err := fake.Close(); err != nil {
			t.Error(err)
		}
	})
	return fake
}

func (f *Fake) accept(t *testing.T) {
	for {
		conn, err := f.listener.Accept()
		if err != nil {
			return
		}
		go f.handle(t, conn)
	}
}

// handle answers the request lines one connection carries, in the Mode the Fake was started with.
func (f *Fake) handle(t *testing.T, conn net.Conn) {
	f.mu.Lock()
	f.conns = append(f.conns, conn)
	f.mu.Unlock()
	reader := bufio.NewReader(conn)
	for {
		raw, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line := strings.TrimSuffix(raw, "\n")
		f.mu.Lock()
		f.sent = append(f.sent, line)
		f.mu.Unlock()
		answer, stop := f.answerLine(t, conn, line)
		if stop {
			return
		}
		if answer == "" {
			continue
		}
		if _, err := io.WriteString(conn, answer); err != nil {
			return
		}
	}
}

// answerLine is the line the Fake's mode answers request line with. An empty answer is silence, and stop
// closes the connection.
func (f *Fake) answerLine(t *testing.T, conn net.Conn, line string) (answer string, stop bool) {
	id := requestID(line)
	switch f.mode {
	case ModeAccept:
		return fmt.Sprintf("{\"kind\":\"reply\",\"id\":%s,\"result\":{\"ok\":true}}\n", id), false
	case ModeRefuse:
		return refusedLine(id), false
	case ModeClose:
		closeFakeConn(t, conn)
		return "", true
	case modeAnswers:
		return f.answersLine(t, conn, line)
	case modeSilent:
		return "", false
	}
	return "", false
}

// answersLine answers a request line the way the Fake's answer function says.
func (f *Fake) answersLine(t *testing.T, conn net.Conn, line string) (string, bool) {
	id := requestID(line)
	reply := f.answer(line)
	if reply.Hangup {
		closeFakeConn(t, conn)
		return "", true
	}
	if reply.Refused {
		return refusedLine(id), false
	}
	return fmt.Sprintf("{\"kind\":\"reply\",\"id\":%s,\"result\":%s}\n", id, reply.Result), false
}

// closeFakeConn closes a connection the Fake hangs up on, failing the test when the close errors.
func closeFakeConn(t *testing.T, conn net.Conn) {
	if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		t.Errorf("close fake connection: %v", err)
	}
}

// refusedLine is the error line that refuses request id.
func refusedLine(id string) string {
	return fmt.Sprintf("{\"kind\":\"error\",\"id\":%s,\"error\":{\"code\":\"INVALID_PARAMS\",\"message\":\"refused\"}}\n", id)
}

// Sent returns the request lines the Fake was sent, in order. A Fake that answers by method gives each
// line with its caller replaced by a mark, as the TypeScript kit's fake does.
func (f *Fake) Sent() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	sent := append([]string{}, f.sent...)
	if f.mode == modeAnswers {
		for i, line := range sent {
			sent[i] = recordedLine(line)
		}
	}
	return sent
}

// recordedLine is a request line as a case records it: its keys sorted, and each param of markedParams
// replaced by its mark. The caller is the process that ran the command (its pid, its harness session) and cwd is
// the directory it ran in: both differ on every run and in every port.
func recordedLine(line string) string {
	request, err := schema.Decode([]byte(line))
	if err != nil || request == nil || request.Kind != schema.Object {
		return line
	}
	if params := request.Get("params"); params != nil && params.Kind == schema.Object {
		for key, mark := range map[string]string{"caller": "<caller>", "cwd": "<cwd>"} {
			if params.Get(key) != nil {
				params.Set(key, &schema.Value{Kind: schema.String, Str: mark})
			}
		}
	}
	sortKeys(request)
	return string(schema.Encode(request))
}

// sortKeys puts every object's keys in sorted order: two ports that send the same request write its
// keys in whatever order their own code builds them, and a JSON object has no order.
func sortKeys(value *schema.Value) {
	if value == nil {
		return
	}
	for _, item := range value.Items {
		sortKeys(item)
	}
	sort.Strings(value.Keys)
	for _, key := range value.Keys {
		sortKeys(value.Fields[key])
	}
}

// Close stops listening and closes every connection the Fake accepted.
func (f *Fake) Close() error {
	err := ignoreClosed(f.listener.Close())
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, conn := range f.conns {
		err = errors.Join(err, ignoreClosed(conn.Close()))
	}
	return err
}

// ignoreClosed is err, unless it says the connection or listener was already closed.
func ignoreClosed(err error) error {
	if errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}

// requestMethod is the method of a request line, or the empty string when the line names none.
func requestMethod(line string) string {
	var request struct {
		Method string `json:"method"`
	}
	if err := json.Unmarshal([]byte(line), &request); err != nil {
		return ""
	}
	return request.Method
}

// requestID is the id of a request line as JSON text, or null when the line has none.
func requestID(line string) string {
	var request map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &request); err != nil {
		return "null"
	}
	if id, ok := request["id"]; ok {
		return string(id)
	}
	return "null"
}
