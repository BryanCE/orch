package link

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// farSide stands in for the far orchd: a process whose pipes the test holds. Its goroutine reads the
// requests the link writes and answers each one, in order, from the test's own table.
type farSide struct {
	stdinR  *io.PipeReader
	stdinW  *io.PipeWriter
	stdoutR *io.PipeReader
	stdoutW *io.PipeWriter
	stderrR *io.PipeReader
	stderrW *io.PipeWriter
	exit    chan *int64
	once    sync.Once
	// hold makes peer-alive requests arrive on arrived without an answer.
	hold    atomic.Bool
	arrived chan int64
}

func newFarSide() *farSide {
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	stderrR, stderrW := io.Pipe()
	return &farSide{
		stdinR:  stdinR,
		stdinW:  stdinW,
		stdoutR: stdoutR,
		stdoutW: stdoutW,
		stderrR: stderrR,
		stderrW: stderrW,
		exit:    make(chan *int64, 1),
		arrived: make(chan int64, 64),
	}
}

func (f *farSide) Stdin() io.Writer      { return f.stdinW }
func (f *farSide) Stdout() io.Reader     { return f.stdoutR }
func (f *farSide) Stderr() io.Reader     { return f.stderrR }
func (f *farSide) Exited() <-chan *int64 { return f.exit }
func (f *farSide) Kill()                 { f.stop(nil) }

// stop ends the process once, with its exit code, or nil for a signal.
func (f *farSide) stop(code *int64) {
	f.once.Do(func() {
		f.exit <- code
		close(f.exit)
	})
}

// closeMidCall drops the link under every request still waiting: the stream ends, and the process is gone.
func (f *farSide) closeMidCall() {
	_ = f.stdoutW.Close()
	f.stop(nil)
}

// run writes the greeting, then answers each request the link sends.
func (f *farSide) run(hostID string) {
	go func() {
		greeting := fmt.Sprintf(`{"kind":"reply","id":0,"result":{"version":"test","commit":null,"host":{"id":%q,"name":"far","os":"linux"}}}`+"\n", hostID)
		if _, err := io.WriteString(f.stdoutW, greeting); err != nil {
			return
		}
		scanner := bufio.NewScanner(f.stdinR)
		for scanner.Scan() {
			var request struct {
				ID     int64           `json:"id"`
				Method string          `json:"method"`
				Params json.RawMessage `json:"params"`
			}
			if json.Unmarshal(scanner.Bytes(), &request) != nil {
				continue
			}
			f.answer(request.ID, request.Method, request.Params)
		}
	}()
}

func (f *farSide) answer(id int64, method string, params json.RawMessage) {
	switch method {
	case "subscribe-events":
		f.reply(id, `{"subscribed":true,"place":{"log":"log-1","seq":0}}`)
	case "peer-status":
		f.reply(id, `{"names":{"agents":{},"spaces":{}},"place":{"log":"log-1","seq":0},"rows":[]}`)
	case "peer-alive":
		if f.hold.Load() {
			f.arrived <- id
			return
		}
		var body struct {
			Processes []json.RawMessage `json:"processes"`
		}
		if json.Unmarshal(params, &body) != nil {
			f.fail(id, "peer-alive params do not read")
			return
		}
		alive := make([]bool, len(body.Processes))
		for index := range alive {
			alive[index] = true
		}
		data, err := json.Marshal(map[string]any{"alive": alive})
		if err != nil {
			f.fail(id, err.Error())
			return
		}
		f.reply(id, string(data))
	default:
		f.fail(id, "the test far side has no answer for "+method)
	}
}

func (f *farSide) reply(id int64, result string) {
	_, _ = io.WriteString(f.stdoutW, fmt.Sprintf(`{"kind":"reply","id":%d,"result":%s}`+"\n", id, result))
}

func (f *farSide) fail(id int64, message string) {
	_, _ = io.WriteString(f.stdoutW, fmt.Sprintf(`{"kind":"error","id":%d,"error":{"code":"HANDLER_ERROR","message":%q}}`+"\n", id, message))
}

// quietLogger drops every line: the tests read the results, not the log.
type quietLogger struct{}

func (quietLogger) SetLevel(types.LogLevel)                                    {}
func (quietLogger) Error(string, map[string]types.LogValue, *types.LogContext) {}
func (quietLogger) Warn(string, map[string]types.LogValue, *types.LogContext)  {}
func (quietLogger) Info(string, map[string]types.LogValue, *types.LogContext)  {}
func (quietLogger) Debug(string, map[string]types.LogValue, *types.LogContext) {}
func (quietLogger) Trace(string, map[string]types.LogValue, *types.LogContext) {}
func (q quietLogger) ForCorrelation(string) types.Logger                       { return q }
func (q quietLogger) ForAgent(string) types.Logger                             { return q }

// testSettings gives one host and link timers long enough that no test sees a ping, a silence or a
// redial it did not ask for.
func testSettings() types.GlobalSettings {
	return types.GlobalSettings{
		Hosts: map[string]types.HostSettings{"far": {Dest: "far.example"}},
		Links: types.OrchSettingsLinks{
			RequestTimeoutMS:  5000,
			DeliverTimeoutMS:  5000,
			PingIntervalMS:    60000,
			SilenceTimeoutMS:  60000,
			ResumeMaxAgeMS:    60000,
			RetryFloorMS:      60000,
			RetryCapMS:        60000,
			RetryAfterLossMS:  60000,
			RetryResetAfterMS: 60000,
		},
	}
}

// startFar makes the links of a test orchd, and brings the link to "far" up over a fake far side.
func startFar(t *testing.T) (*HostLinks, *HostLink, *farSide) {
	t.Helper()
	ctx := t.Context()
	st, err := store.Open(ctx, t.TempDir(), 5*time.Second)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	far := newFarSide()
	far.run("h-far")
	links := NewHostLinks(ctx, HostLinkDeps{
		OrchDir:  "test-orch",
		Store:    st,
		Settings: testSettings,
		Logger:   quietLogger{},
		Events:   func(types.LinkedHost, types.NotifyEvent) {},
		Agents:   func(types.LinkedHost, []orchd.StatusRow, int64) {},
		Changed:  func(string) {},
		Spawn: func(types.OrchDir, types.HostSettings, types.OrchSettingsLinks, []string) (LinkProcess, error) {
			return far, nil
		},
	})
	t.Cleanup(links.CloseAll)
	link, err := links.Link("far")
	if err != nil {
		t.Fatalf("link far: %v", err)
	}
	if _, err := link.Connect(ctx); err != nil {
		t.Fatalf("connect: %v", err)
	}
	return links, link, far
}

func TestFiftyCallersOnOneConnectionEachGetTheirOwnReply(t *testing.T) {
	_, link, _ := startFar(t)
	const callers = 50
	var wg sync.WaitGroup
	problems := make(chan error, callers)
	for n := 1; n <= callers; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			processes := make([]orchd.HostedProcess, n)
			for index := range processes {
				processes[index] = orchd.HostedProcess{Host: "h-far", Pid: int64(index + 1)}
			}
			alive, err := link.Alive(t.Context(), processes)
			if err != nil {
				problems <- fmt.Errorf("call with %d processes: %w", n, err)
				return
			}
			if len(alive) != n {
				problems <- fmt.Errorf("call with %d processes got %d answers", n, len(alive))
			}
		}(n)
	}
	wg.Wait()
	close(problems)
	for err := range problems {
		t.Error(err)
	}
}

func TestServerClosingMidCallFailsEveryWaitingCall(t *testing.T) {
	links, link, far := startFar(t)
	far.hold.Store(true)
	const callers = 10
	results := make(chan error, callers)
	for range callers {
		go func() {
			_, err := link.Alive(t.Context(), []orchd.HostedProcess{{Host: "h-far", Pid: 1}})
			results <- err
		}()
	}
	for arrived := range callers {
		select {
		case <-far.arrived:
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d of %d calls reached the far side", arrived, callers)
		}
	}
	far.closeMidCall()
	for index := range callers {
		select {
		case err := <-results:
			var unanswered *LinkUnanswered
			if !errors.As(err, &unanswered) {
				t.Errorf("call %d: want a LinkUnanswered, got %v", index, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("call %d still waiting after the server closed", index)
		}
	}
	links.CloseAll()
}
