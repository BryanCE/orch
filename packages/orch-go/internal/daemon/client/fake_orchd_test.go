package client

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// fakeMode is how the fake answers each request line. The TypeScript fake in
// packages/orch/scripts/parity/daemon/client/fake-orchd.ts answers the same way, byte for byte.
type fakeMode string

const (
	fakeAccept fakeMode = "accept"
	fakeRefuse fakeMode = "refuse"
	fakeSilent fakeMode = "silent"
	fakeClose  fakeMode = "close"
)

// fakeAnswers answers each request by its method, through the answer the test gives. The TypeScript fake has no such
// mode: the parity cases use the four above.
const fakeAnswers fakeMode = "answers"

// fakeReply is what a fakeAnswers orchd gives one request: a result, a refusal, or a hang up before any reply.
type fakeReply struct {
	Hangup  bool
	Refused bool
	Result  string
}

// fakeOrchd listens where orchd would, answers each request line from its mode, and keeps the request lines it was
// sent.
type fakeOrchd struct {
	mode     fakeMode
	answer   func(method string) fakeReply
	listener net.Listener
	mu       sync.Mutex
	sent     []string
	conns    []net.Conn
}

// serveFake starts a fake orchd in dir: on orchd.sock for transport "unix", or on a loopback port that it writes to
// orchd.port for "tcp". The fake stops when the test ends.
func serveFake(t *testing.T, dir string, mode fakeMode, transport string) *fakeOrchd {
	t.Helper()
	return serveFakeOrchd(t, dir, &fakeOrchd{mode: mode}, transport)
}

// serveAnswers starts a fake orchd on orchd.sock in dir that answers each request by its method.
func serveAnswers(t *testing.T, dir string, answer func(method string) fakeReply) *fakeOrchd {
	t.Helper()
	return serveFakeOrchd(t, dir, &fakeOrchd{mode: fakeAnswers, answer: answer}, "unix")
}

// serveFakeOrchd starts fake on the transport, as serveFake describes.
func serveFakeOrchd(t *testing.T, dir string, fake *fakeOrchd, transport string) *fakeOrchd {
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
		port := fake.listener.Addr().(*net.TCPAddr).Port
		if err := os.WriteFile(filepath.Join(dir, orchd.DaemonFilesPort), []byte(strconv.Itoa(port)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	go fake.accept()
	t.Cleanup(fake.Close)
	return fake
}

func (f *fakeOrchd) accept() {
	for {
		conn, err := f.listener.Accept()
		if err != nil {
			return
		}
		go f.handle(conn)
	}
}

// handle answers the request lines one connection carries, in the mode the fake was started with.
func (f *fakeOrchd) handle(conn net.Conn) {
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
		id := requestID(line)
		switch f.mode {
		case fakeAccept:
			fmt.Fprintf(conn, "{\"kind\":\"reply\",\"id\":%s,\"result\":{\"ok\":true}}\n", id)
		case fakeRefuse:
			fmt.Fprintf(conn, "{\"kind\":\"error\",\"id\":%s,\"error\":{\"code\":\"INVALID_PARAMS\",\"message\":\"refused\"}}\n", id)
		case fakeClose:
			_ = conn.Close()
			return
		case fakeAnswers:
			reply := f.answer(requestMethod(line))
			if reply.Hangup {
				_ = conn.Close()
				return
			}
			if reply.Refused {
				fmt.Fprintf(conn, "{\"kind\":\"error\",\"id\":%s,\"error\":{\"code\":\"INVALID_PARAMS\",\"message\":\"refused\"}}\n", id)
				continue
			}
			fmt.Fprintf(conn, "{\"kind\":\"reply\",\"id\":%s,\"result\":%s}\n", id, reply.Result)
		}
	}
}

// Sent returns the request lines the fake was sent, in order.
func (f *fakeOrchd) Sent() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.sent...)
}

// Close stops listening and closes every connection the fake accepted.
func (f *fakeOrchd) Close() {
	_ = f.listener.Close()
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, conn := range f.conns {
		_ = conn.Close()
	}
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

// scenarioArg is the case a socket parity call runs in, as the TypeScript script records it: the orch dir it names
// with the <dir> placeholder, the fake it serves, and the files it starts with.
type scenarioArg struct {
	Dir       string            `json:"dir"`
	Serve     *string           `json:"serve"`
	Transport string            `json:"transport"`
	Files     map[string]string `json:"files"`
}

// setUp makes the case's orch dir with its files and starts the fake the case serves, if any. It returns the orch dir.
func setUp(t *testing.T, base string, call parity.Call) (string, *fakeOrchd) {
	t.Helper()
	arg := parity.Arg[scenarioArg](t, call, 0)
	dir := inBase(arg.Dir, base)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range arg.Files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if arg.Serve == nil {
		return dir, nil
	}
	return dir, serveFake(t, dir, fakeMode(*arg.Serve), arg.Transport)
}

// sentOf returns the request lines a fake was sent, then closes it. A case with no fake was sent none.
func sentOf(fake *fakeOrchd) []string {
	if fake == nil {
		return []string{}
	}
	sent := fake.Sent()
	fake.Close()
	return sent
}

// withSent is one async case's recorded result: what the call returned, and the request lines the fake was sent.
type withSent struct {
	Value any      `json:"value"`
	Sent  []string `json:"sent"`
}

// outcome is what a call that returns undefined in TypeScript records: nothing when the call found no answer, else its
// value.
func outcome[T any](value T, err error) any {
	if errors.Is(err, ErrNoAnswer) {
		return nil
	}
	if err != nil {
		return map[string]string{"error": err.Error()}
	}
	return value
}

// inBase puts the temporary directory back where the <dir> placeholder stands in a recorded value.
func inBase(value string, base string) string {
	return strings.ReplaceAll(value, "<dir>", base)
}

// sameScrubbed checks got against the recorded result after the temporary directory's path is replaced with <dir>,
// the placeholder the TypeScript script wrote in its place.
func sameScrubbed(t *testing.T, call parity.Call, base string, got any) {
	t.Helper()
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("%s: marshal the Go result: %v", call.Fn, err)
	}
	parity.Same(t, call, json.RawMessage(strings.ReplaceAll(string(raw), base, "<dir>")))
}
