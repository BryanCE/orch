// Package link holds the links orchd keeps to the hosts settings.hosts names: one ssh process per
// host running `orch host serve` there, which pipes the link into that host's orchd. Over it this
// orchd speaks the daemon RPC to the other orchd, one owner of each link's retries. A link is up
// only once this orchd has caught up on the host's agents, and synchronizing until then. Whether
// the link is up is this package's answer. What an agent on that host is doing is that host's
// orchd's answer, carried by the events it sends; with the link down it is unknown, never dead.
//
// Each process has one reader goroutine for its lines. A request registers a channel under its id,
// and the reader hands each reply to the channel of the call that waits for it. Every call takes a
// context and ends when the context does.
package link

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	mathrand "math/rand"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// LinkProcess is the far side as a process: its pipes, and how it ended.
type LinkProcess interface {
	// Stdin takes the requests this side sends.
	Stdin() io.Writer
	// Stdout carries the lines the far side sends.
	Stdout() io.Reader
	// Stderr carries what the far side writes to its standard error.
	Stderr() io.Reader
	// Exited receives once when the process is gone: its exit code, or nil when a signal ended it.
	Exited() <-chan *int64
	// Kill ends the process.
	Kill()
}

// LinkSpawner starts the far process of a link with the arguments the far verb takes.
type LinkSpawner func(orchDir types.OrchDir, host types.HostSettings, links types.OrchSettingsLinks, args []string) (LinkProcess, error)

// HostEventSink receives an event a linked host's orchd sent about one of this host's agents.
type HostEventSink func(host types.LinkedHost, event types.NotifyEvent)

// HostAgentsSink receives a linked host's own rows for the agents this host asked it to run, read as
// its link came up. askedAt is when they were asked for: an agent made here since is not in them.
type HostAgentsSink func(host types.LinkedHost, rows []orchd.StatusRow, askedAt int64)

// HostLinkDeps is what every link of this orchd is given.
type HostLinkDeps struct {
	// OrchDir is this orchd's orch dir, which the ssh command is built for.
	OrchDir types.OrchDir
	// Store holds the host rows and the agents' rows.
	Store *store.Store
	// Settings reads the settings as they are now.
	Settings func() types.InstallSettings
	Logger   types.Logger
	Events   HostEventSink
	Agents   HostAgentsSink
	// Changed is called after the store records that a host's link opened or closed, so what orchd
	// holds of its agents is re-read.
	Changed func(host string)
	// Spawn starts the far process. Nil starts ssh.
	Spawn LinkSpawner
	// Now is the wall clock in milliseconds. Nil reads the system clock.
	Now func() int64
}

// LinkState is where a link stands. Greeting is set while synchronizing and up, Since once up,
// Reason while backing off, down or blocked, At when that state began, RetryAt while backing off,
// and Attempt while connecting, synchronizing or backing off.
type LinkState struct {
	Kind     orchd.HostLinkState
	Greeting *orchd.HostGreeting
	Since    int64
	Reason   string
	At       int64
	RetryAt  int64
	Attempt  int64
}

// LinkUnanswered is a request the far orchd may or may not have taken: the link was not up,
// dropped under it, or got no answer in time. Its outcome is not known here.
type LinkUnanswered struct {
	Message string
}

func (e *LinkUnanswered) Error() string { return e.Message }

// SERVE_ARGS, the far verb a link runs. The host's forced command decides the words that actually
// run, pinning which host this link speaks for.
var serveArgs = []string{"host", "serve"}

// helloID is the id of the `peer-hello` `orch host serve` sends for this link; the far orchd's reply
// to it is the greeting. Every request this side sends counts up from the next one.
const helloID int64 = 0

// commandNotFound is the exit code a POSIX shell gives a command it cannot find.
const commandNotFound = 127

var orchNotFound = regexp.MustCompile(`orch: (?:command )?not found|'orch' is not recognized`)

// HostLink is the link to one configured host.
type HostLink struct {
	name string
	deps *HostLinkDeps
	ctx  context.Context

	mu         sync.Mutex
	host       types.HostSettings
	state      LinkState
	process    LinkProcess
	dial       *dial
	pending    map[int64]chan pendingOutcome
	nextID     int64
	failures   int64
	wanted     bool
	retryTimer *time.Timer
	pingStop   chan struct{}
	lastHeard  int64
	far        *orchd.HostGreeting
	heldEvents []heldEvent
	place      *orchd.EventLogPlace
	screens    map[string]*linkedScreen
	nextViewer int64
	writeMu    sync.Mutex
}

// dial is one attempt to bring a link up: one process, and the outcome its greeting and sync reach.
type dial struct {
	proc     LinkProcess
	done     chan struct{}
	mu       sync.Mutex
	settled  bool
	greeted  bool
	ended    string
	stderr   []string
	greeting *orchd.HostGreeting
	err      error
}

type pendingOutcome struct {
	value json.RawMessage
	err   error
}

type heldEvent struct {
	event types.NotifyEvent
	seq   *int64
}

type viewerEntry struct {
	id int64
	fn func(chunk orchd.ScreenChunk)
}

// linkedScreen is one agent's screen streamed over a link, shared by every viewer here that follows it.
type linkedScreen struct {
	viewers []viewerEntry
	// cols and rows are the size the far terminal was last asked for.
	cols int64
	rows int64
}

// newHostLink makes the link to one configured host.
func newHostLink(ctx context.Context, name string, host types.HostSettings, deps *HostLinkDeps) *HostLink {
	return &HostLink{
		name:    name,
		deps:    deps,
		ctx:     ctx,
		host:    host,
		state:   LinkState{Kind: orchd.HostLinkStateIdle},
		pending: map[int64]chan pendingOutcome{},
		nextID:  1,
		screens: map[string]*linkedScreen{},
	}
}

func ms(value int64) time.Duration { return time.Duration(value) * time.Millisecond }

func (l *HostLink) now() int64 {
	if l.deps.Now != nil {
		return l.deps.Now()
	}
	return time.Now().UnixMilli()
}

func logFields(fields map[string]any) map[string]types.LogValue {
	out := make(map[string]types.LogValue, len(fields))
	for key, value := range fields {
		data, _ := json.Marshal(value) // Strings and numbers always marshal.
		out[key] = types.LogValue(data)
	}
	return out
}

// Current returns where the link stands.
func (l *HostLink) Current() LinkState {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state
}

// IsUp reports whether the link is up.
func (l *HostLink) IsUp() bool {
	return l.Current().Kind == orchd.HostLinkStateUp
}

// Retarget makes the link reach host as settings now say. A changed destination drops the link.
func (l *HostLink) Retarget(host types.HostSettings) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if host.Dest == l.host.Dest && ptrEqual(host.OrchDir, l.host.OrchDir) {
		return
	}
	l.host = host
	if l.process != nil {
		l.process.Kill()
	}
}

func ptrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// Connect brings the link up, or joins the attempt already running. It fails with why the link is down.
func (l *HostLink) Connect(ctx context.Context) (orchd.HostGreeting, error) {
	d, greeting := l.joinOrStart()
	if greeting != nil {
		return *greeting, nil
	}
	select {
	case <-d.done:
		if d.err != nil {
			return orchd.HostGreeting{}, d.err
		}
		return *d.greeting, nil
	case <-ctx.Done():
		return orchd.HostGreeting{}, ctx.Err()
	}
}

// joinOrStart returns the attempt running, starting one when none runs. It returns the greeting
// instead when the link is already up.
func (l *HostLink) joinOrStart() (*dial, *orchd.HostGreeting) {
	l.mu.Lock()
	l.wanted = true
	if l.state.Kind == orchd.HostLinkStateUp {
		greeting := *l.state.Greeting
		l.mu.Unlock()
		return nil, &greeting
	}
	if l.dial != nil {
		d := l.dial
		l.mu.Unlock()
		return d, nil
	}
	d := &dial{done: make(chan struct{})}
	l.dial = d
	if l.retryTimer != nil {
		l.retryTimer.Stop()
		l.retryTimer = nil
	}
	l.state = LinkState{Kind: orchd.HostLinkStateConnecting, Attempt: l.failures + 1}
	host := l.host
	l.mu.Unlock()
	l.startProcess(d, host, l.deps.Settings().Links)
	return d, nil
}

// RequireUp returns the greeting of an up link, or a refusal that says the host is offline, why,
// and when it was last seen.
func (l *HostLink) RequireUp(ctx context.Context) (orchd.HostGreeting, error) {
	greeting, err := l.Connect(ctx)
	if err == nil {
		return greeting, nil
	}
	seen, serr := l.lastSeen(ctx)
	if serr != nil {
		return orchd.HostGreeting{}, serr
	}
	tail := "orch has never reached it."
	if seen != nil {
		tail = fmt.Sprintf("Last seen %s ago.", format.FormatAge(float64(*seen)))
	}
	return orchd.HostGreeting{}, fmt.Errorf("%s is offline: %s. %s", l.name, err, tail)
}

// Ping proves the far orchd answers.
func (l *HostLink) Ping(ctx context.Context) (orchd.DaemonStatusResult, error) {
	return ask[orchd.DaemonStatusResult](ctx, l, "daemon-status", nil)
}

// Alive reports whether each process is alive on this host, in order: a caller on this host proving
// its process. It fails while the link is down: the answer is unknown.
func (l *HostLink) Alive(ctx context.Context, processes []orchd.HostedProcess) ([]bool, error) {
	if processes == nil {
		processes = []orchd.HostedProcess{}
	}
	for _, process := range processes {
		if err := l.requireHere(ctx, process); err != nil {
			return nil, err
		}
	}
	result, err := call[orchd.PeerAliveResult](ctx, l, "peer-alive", orchd.PeerAliveBody{Processes: processes}, 0)
	if err != nil {
		return nil, err
	}
	if len(result.Alive) != len(processes) {
		return nil, fmt.Errorf("%s answered for %d processes, asked about %d", l.name, len(result.Alive), len(processes))
	}
	return result.Alive, nil
}

// Close stops wanting the link and ends it.
func (l *HostLink) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.wanted = false
	if l.retryTimer != nil {
		l.retryTimer.Stop()
		l.retryTimer = nil
	}
	if l.process != nil {
		l.process.Kill()
	} else if l.state.Kind == orchd.HostLinkStateBackoff {
		l.state = LinkState{Kind: orchd.HostLinkStateDown, Reason: l.state.Reason, At: l.state.At}
	}
}

// View is the link as the views of linked hosts show it.
func (l *HostLink) View(ctx context.Context) (orchd.HostLinkView, error) {
	l.mu.Lock()
	state := l.state
	dest := l.host.Dest
	l.mu.Unlock()
	hostID, err := l.hostID(ctx)
	if err != nil {
		return orchd.HostLinkView{}, err
	}
	seen, err := l.lastSeen(ctx)
	if err != nil {
		return orchd.HostLinkView{}, err
	}
	view := orchd.HostLinkView{
		Name:     l.name,
		Dest:     dest,
		State:    state.Kind,
		HostId:   hostID,
		Greeting: state.Greeting,
	}
	if state.Kind != orchd.HostLinkStateUp {
		view.Greeting = nil
	}
	if seen != nil {
		value := float64(*seen)
		view.LastSeen = &value
	}
	if state.Kind == orchd.HostLinkStateBackoff || state.Kind == orchd.HostLinkStateDown || state.Kind == orchd.HostLinkStateBlocked {
		reason := state.Reason
		view.Reason = &reason
	}
	if state.Kind == orchd.HostLinkStateBackoff {
		retryAt := float64(state.RetryAt)
		view.RetryAt = &retryAt
	}
	if state.Kind == orchd.HostLinkStateConnecting || state.Kind == orchd.HostLinkStateSynchronizing || state.Kind == orchd.HostLinkStateBackoff {
		attempt := state.Attempt
		view.Attempt = &attempt
	}
	return view, nil
}

func (l *HostLink) hostID(ctx context.Context) (*orchd.HostId, error) {
	return l.deps.Store.HostIDOfName(ctx, l.name)
}

func (l *HostLink) lastSeen(ctx context.Context) (*int64, error) {
	hostID, err := l.hostID(ctx)
	if err != nil || hostID == nil {
		return nil, err
	}
	link, err := l.deps.Store.LatestHostLink(ctx, *hostID)
	if err != nil || link == nil {
		return nil, err
	}
	if link.Until == nil && l.IsUp() {
		now := l.now()
		return &now, nil
	}
	seen := link.LastSeen
	return &seen, nil
}

// Call asks the host's orchd once the link is up. It fails while the link is down, or with the far
// orchd's refusal. waitMs is how long the far orchd may take on top of the link's own request time:
// a verb that waits on its agent there answers only once that wait ends.
func call[T any](ctx context.Context, l *HostLink, method string, params any, waitMs int64) (T, error) {
	var zero T
	if !l.IsUp() {
		return zero, fmt.Errorf("%s is not linked, so orch cannot ask it", l.name)
	}
	raw, err := l.request(ctx, method, params, waitMs, nil)
	if err != nil {
		return zero, err
	}
	return parseResult[T](method, raw)
}

// ask asks the host's orchd whatever the link state is.
func ask[T any](ctx context.Context, l *HostLink, method string, params any) (T, error) {
	var zero T
	raw, err := l.request(ctx, method, params, 0, nil)
	if err != nil {
		return zero, err
	}
	return parseResult[T](method, raw)
}

// Deliver asks the host's orchd to do something once. A request the link dropped under, or that got
// no answer in time, may or may not have been taken, so it is sent again under the same id once the
// link is back: the far orchd answers a request it already took with what it answered then. It gives
// up links.deliver_timeout_ms after the first send.
func Deliver[T any](ctx context.Context, l *HostLink, method string, params any, waitMs int64) (T, error) {
	var zero T
	once, err := newOnce()
	if err != nil {
		return zero, err
	}
	links := l.deps.Settings().Links
	// Nil until the first send: nothing sent yet means nothing to wait for.
	var deadline *int64
	for {
		if _, err := l.Connect(ctx); err != nil {
			// Nothing was sent: the host is simply offline.
			if deadline == nil {
				return zero, err
			}
			if l.now() >= *deadline {
				return zero, fmt.Errorf("%s went offline before it answered %s, so whether it was done is not known: %w", l.name, method, err)
			}
			if err := sleep(ctx, ms(links.RetryFloorMS)); err != nil {
				return zero, err
			}
			continue
		}
		if deadline == nil {
			limit := l.now() + links.DeliverTimeoutMS + waitMs
			deadline = &limit
		}
		raw, err := l.request(ctx, method, params, waitMs, &once)
		if err == nil {
			return parseResult[T](method, raw)
		}
		var unanswered *LinkUnanswered
		if !errors.As(err, &unanswered) || l.now() >= *deadline {
			return zero, err
		}
	}
}

func parseResult[T any](method string, raw json.RawMessage) (T, error) {
	var zero T
	checked, err := wire.DaemonResult(method, raw, wire.Protocol())
	if err != nil {
		return zero, err
	}
	var out T
	if err := json.Unmarshal(checked, &out); err != nil {
		return zero, fmt.Errorf("%s: orchd answered a result this orch cannot read: %w", method, err)
	}
	return out, nil
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func newOnce() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	data[6] = data[6]&0x0f | 0x40
	data[8] = data[8]&0x3f | 0x80
	encoded := hex.EncodeToString(data[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

// request sends one request and waits for its reply, which the reader goroutine hands over on a
// channel. A call that is not answered in time, or whose link ends under it, fails as unanswered.
func (l *HostLink) request(ctx context.Context, method string, params any, waitMs int64, once *string) (json.RawMessage, error) {
	var raw json.RawMessage
	if params != nil {
		encoded, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		raw = encoded
	}
	l.mu.Lock()
	process := l.process
	if process == nil {
		l.mu.Unlock()
		return nil, &LinkUnanswered{Message: fmt.Sprintf("%s is not linked, so orch cannot ask it", l.name)}
	}
	id := l.nextID
	l.nextID++
	reply := make(chan pendingOutcome, 1)
	l.pending[id] = reply
	timeoutMs := l.deps.Settings().Links.RequestTimeoutMS + waitMs
	l.mu.Unlock()

	l.writeMu.Lock()
	_, writeErr := io.WriteString(process.Stdin(), wire.EncodeRequest(id, method, raw, once))
	l.writeMu.Unlock()
	if writeErr != nil {
		l.forget(id)
		return nil, &LinkUnanswered{Message: fmt.Sprintf("%s went offline: %s", l.name, writeErr)}
	}

	timer := time.NewTimer(ms(timeoutMs))
	defer timer.Stop()
	select {
	case outcome := <-reply:
		return outcome.value, outcome.err
	case <-timer.C:
		l.forget(id)
		return nil, &LinkUnanswered{Message: fmt.Sprintf("%s did not answer %s within %dms", l.name, method, timeoutMs)}
	case <-ctx.Done():
		l.forget(id)
		return nil, ctx.Err()
	}
}

func (l *HostLink) forget(id int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.pending, id)
}

func (l *HostLink) settlePending(id int64, outcome pendingOutcome) {
	l.mu.Lock()
	reply, ok := l.pending[id]
	if ok {
		delete(l.pending, id)
	}
	l.mu.Unlock()
	if !ok {
		return
	}
	if outcome.err != nil {
		outcome.err = fmt.Errorf("%s: %w", l.name, outcome.err)
	}
	reply <- outcome
}

// screenSource is the types.ScreenSource of one viewer here following an agent's screen.
type screenSource struct {
	link     *HostLink
	ctx      context.Context
	key      string
	viewerID int64
}

// Input sends keystrokes to the screen on the far host.
func (s *screenSource) Input(data string) <-chan error {
	out := make(chan error, 1)
	go func() {
		_, err := call[json.RawMessage](s.ctx, s.link, "screen-input", map[string]any{"key": s.key, "data": data}, 0)
		out <- err
	}()
	return out
}

// Resize asks the far terminal for a new size.
func (s *screenSource) Resize(cols int64, rows int64) <-chan error {
	s.link.mu.Lock()
	if current := s.link.screens[s.key]; current != nil {
		current.cols = cols
		current.rows = rows
	}
	s.link.mu.Unlock()
	out := make(chan error, 1)
	go func() {
		_, err := call[json.RawMessage](s.ctx, s.link, "screen-resize", map[string]any{"key": s.key, "cols": cols, "rows": rows}, 0)
		out <- err
	}()
	return out
}

// Refresh asks the far orchd to stream the screen again, which starts with a fresh snapshot.
func (s *screenSource) Refresh() {
	s.link.restreamScreen(s.ctx, s.key)
}

// Release lets this viewer go; the last one stops the stream over the link.
func (s *screenSource) Release() {
	s.link.releaseScreen(s.ctx, s.key, s.viewerID)
}

// AttachScreen follows an agent's screen on this host: viewer gets every piece of it from now on,
// and the far orchd sends a fresh snapshot. The channel receives once the far orchd streams it.
func (l *HostLink) AttachScreen(ctx context.Context, key string, cols int64, rows int64, viewer func(chunk orchd.ScreenChunk)) (types.ScreenSource, <-chan error) {
	l.mu.Lock()
	screen := l.screens[key]
	if screen == nil {
		screen = &linkedScreen{cols: cols, rows: rows}
		l.screens[key] = screen
	}
	l.nextViewer++
	viewerID := l.nextViewer
	screen.viewers = append(screen.viewers, viewerEntry{id: viewerID, fn: viewer})
	screen.cols = cols
	screen.rows = rows
	l.mu.Unlock()

	source := &screenSource{link: l, ctx: ctx, key: key, viewerID: viewerID}
	started := make(chan error, 1)
	go func() {
		_, err := call[json.RawMessage](ctx, l, "peer-attach-screen", map[string]any{"key": key, "cols": cols, "rows": rows}, 0)
		started <- err
	}()
	return source, started
}

// restreamScreen asks the far orchd to stream a screen again.
func (l *HostLink) restreamScreen(ctx context.Context, key string) {
	l.mu.Lock()
	screen := l.screens[key]
	if screen == nil {
		l.mu.Unlock()
		return
	}
	cols, rows := screen.cols, screen.rows
	l.mu.Unlock()
	go func() {
		if _, err := call[json.RawMessage](ctx, l, "peer-attach-screen", map[string]any{"key": key, "cols": cols, "rows": rows}, 0); err != nil {
			l.logWarn("host.screen-refresh-failed", map[string]any{"host": l.name, "key": key, "error": err.Error()})
		}
	}()
}

// releaseScreen removes one viewer. The last one stops the stream over the link.
func (l *HostLink) releaseScreen(ctx context.Context, key string, viewerID int64) {
	l.mu.Lock()
	screen := l.screens[key]
	if screen == nil || !removeViewer(screen, viewerID) || len(screen.viewers) > 0 {
		l.mu.Unlock()
		return
	}
	delete(l.screens, key)
	up := l.state.Kind == orchd.HostLinkStateUp
	l.mu.Unlock()
	if !up {
		return
	}
	go func() {
		if _, err := call[json.RawMessage](ctx, l, "screen-detach", map[string]any{"key": key}, 0); err != nil {
			l.logDebug("host.screen-detach-failed", map[string]any{"host": l.name, "key": key, "error": err.Error()})
		}
	}()
}

func removeViewer(screen *linkedScreen, viewerID int64) bool {
	for index, viewer := range screen.viewers {
		if viewer.id == viewerID {
			screen.viewers = append(screen.viewers[:index], screen.viewers[index+1:]...)
			return true
		}
	}
	return false
}

// endScreen ends every viewer here of an agent's screen: the agent ended, or its host no longer has
// it. Each viewer's `orch attach` exits with reason, and its pane goes with it.
func (l *HostLink) endScreen(key string, reason string) {
	l.takeScreen(key, endChunk(reason))
}

// reattachScreens runs when the link comes back: the far orchd streams each screen viewers here
// still follow. A screen whose agent is gone there ends here, so no pane waits on a stream that never comes.
func (l *HostLink) reattachScreens() {
	type reattach struct {
		key        string
		cols, rows int64
	}
	l.mu.Lock()
	list := make([]reattach, 0, len(l.screens))
	for key, screen := range l.screens {
		list = append(list, reattach{key: key, cols: screen.cols, rows: screen.rows})
	}
	l.mu.Unlock()
	for _, item := range list {
		go func(item reattach) {
			_, err := call[json.RawMessage](l.ctx, l, "peer-attach-screen", map[string]any{"key": item.key, "cols": item.cols, "rows": item.rows}, 0)
			if err != nil {
				l.endScreen(item.key, fmt.Sprintf("%s no longer streams %s: %s", l.name, item.key, err))
			}
		}(item)
	}
}

// takeScreen hands a piece of a screen from the far orchd to every viewer here following it.
func (l *HostLink) takeScreen(key string, chunk orchd.ScreenChunk) {
	l.mu.Lock()
	screen := l.screens[key]
	if screen == nil {
		l.mu.Unlock()
		return
	}
	if chunkKind(chunk) == "end" {
		delete(l.screens, key)
	}
	viewers := make([]func(orchd.ScreenChunk), 0, len(screen.viewers))
	for _, viewer := range screen.viewers {
		viewers = append(viewers, viewer.fn)
	}
	l.mu.Unlock()
	for _, viewer := range viewers {
		viewer(chunk)
	}
}

// dataChunk is a piece of screen output, carried as the screen's data chunk.
func dataChunk(data string) orchd.ScreenChunk {
	var chunk orchd.ScreenChunk
	// The union's From helper fails only on a value it cannot hold; this one is always a data piece.
	_ = chunk.FromScreenChunk1(orchd.ScreenChunk1{Kind: orchd.Data, Data: data})
	return chunk
}

// endChunk is the piece that ends a screen stream, with the reason it ended.
func endChunk(reason string) orchd.ScreenChunk {
	var chunk orchd.ScreenChunk
	// The union's From helper fails only on a value it cannot hold; this one is always an end piece.
	_ = chunk.FromScreenChunk2(orchd.ScreenChunk2{Kind: orchd.End, Reason: reason})
	return chunk
}

// chunkKind reads the kind a screen piece carries.
func chunkKind(chunk orchd.ScreenChunk) string {
	data, err := json.Marshal(chunk)
	if err != nil {
		return ""
	}
	var envelope struct {
		Kind string `json:"kind"`
	}
	if json.Unmarshal(data, &envelope) != nil {
		return ""
	}
	return envelope.Kind
}

// requireHere refuses to ask this host about a process recorded on another one.
func (l *HostLink) requireHere(ctx context.Context, process orchd.HostedProcess) error {
	bound, err := l.hostID(ctx)
	if err != nil {
		return err
	}
	if bound == nil || *bound != process.Host {
		return fmt.Errorf("process %d is recorded on host %s, not on %s", process.Pid, process.Host, l.name)
	}
	return nil
}

// greetingAnswer is the far orchd's answer to peer-hello: its greeting, or why it could not be read.
type greetingAnswer struct {
	greeting *orchd.HostGreeting
	reason   string
}

// greetingOf reads a line as the far orchd's answer to peer-hello. It returns nil for any other line.
func greetingOf(line any) *greetingAnswer {
	switch typed := line.(type) {
	case orchd.ErrorLine:
		if typed.Id != nil && *typed.Id == helloID {
			return &greetingAnswer{reason: typed.Error.Message}
		}
	case orchd.ReplyLine:
		if typed.Id == nil || *typed.Id != helloID {
			return nil
		}
		data, err := json.Marshal(typed.Result)
		if err != nil {
			return &greetingAnswer{reason: "unreadable"}
		}
		var greeting orchd.HostGreeting
		if json.Unmarshal(data, &greeting) != nil {
			return &greetingAnswer{reason: "unreadable"}
		}
		return &greetingAnswer{greeting: &greeting}
	}
	return nil
}

// failureReason says why a link that never sent its greeting, or stopped answering, is down. The two
// refusals a new host gives are named with the step that clears them.
func failureReason(name string, code *int64, stderr []string) string {
	var lastStderr *string
	if len(stderr) > 0 {
		last := stderr[len(stderr)-1]
		lastStderr = &last
	}
	// sh says `orch: not found`, cmd `'orch' is not recognized`, PowerShell `The term 'orch' is not recognized`.
	notFound := code != nil && *code == commandNotFound
	for _, line := range stderr {
		if orchNotFound.MatchString(line) {
			notFound = true
		}
	}
	if notFound {
		return fmt.Sprintf("orch is not installed on %s, or is not on the PATH that account's shell sets. Run orch host add %s again to see which orch it finds", name, name)
	}
	if lastStderr != nil && strings.Contains(*lastStderr, "Permission denied (publickey") {
		return fmt.Sprintf("%s refused orch's key. Put the line 'orch host key %s' prints into ~/.ssh/authorized_keys there", name, name)
	}
	if lastStderr != nil && (strings.Contains(*lastStderr, "Host key verification failed") || strings.Contains(*lastStderr, "REMOTE HOST IDENTIFICATION HAS CHANGED")) {
		return fmt.Sprintf("%s presented a host key orch does not trust. Run orch host add %s again to review it", name, name)
	}
	if lastStderr != nil {
		return fmt.Sprintf("%s said:\n%s", name, strings.Join(stderr, "\n"))
	}
	if code == nil {
		return "ssh was stopped by a signal"
	}
	return fmt.Sprintf("ssh exited with code %d", *code)
}

// startProcess starts the far process of one dial and the goroutines that read it.
func (l *HostLink) startProcess(d *dial, host types.HostSettings, links types.OrchSettingsLinks) {
	spawn := l.deps.Spawn
	if spawn == nil {
		spawn = sshSpawner
	}
	proc, err := spawn(l.deps.OrchDir, host, links, serveArgs)
	if err != nil {
		l.settle(d, nil, err)
		return
	}
	d.proc = proc
	l.mu.Lock()
	l.process = proc
	l.mu.Unlock()

	// It says which host it is: the timer ends the dial if it does not say so in time.
	greetingTimer := time.AfterFunc(ms(links.RequestTimeoutMS), func() {
		d.mu.Lock()
		if d.greeted || d.settled {
			d.mu.Unlock()
			return
		}
		d.mu.Unlock()
		l.endDial(d, fmt.Sprintf("%s did not say which host it is within %dms", l.name, links.RequestTimeoutMS))
	})

	client.FramedLineReader(proc.Stderr(), func(line string) {
		text := strings.TrimSpace(line)
		if text == "" {
			return
		}
		d.mu.Lock()
		d.stderr = append(d.stderr, text)
		d.mu.Unlock()
	})

	client.FramedLineReader(proc.Stdout(), func(raw string) {
		now := l.now()
		l.mu.Lock()
		l.lastHeard = now
		l.mu.Unlock()
		line := wire.DecodeLine(raw)
		if line == nil {
			return
		}
		answer := greetingOf(line)
		if answer == nil {
			l.receive(line)
			return
		}
		if d.isSettled() {
			return
		}
		greetingTimer.Stop()
		if answer.greeting == nil {
			if answer.reason == "unreadable" {
				l.endDial(d, fmt.Sprintf("%s answered with a greeting this orch cannot read, so it runs orch built from another commit. Build this machine's commit there", l.name))
			} else {
				l.endDial(d, fmt.Sprintf("%s refused the link: %s", l.name, answer.reason))
			}
			return
		}
		d.mu.Lock()
		d.greeted = true
		d.stderr = nil
		d.mu.Unlock()
		outcome, err := l.greeted(*answer.greeting, func(reason string) { l.endDial(d, reason) })
		if err != nil {
			l.endDial(d, err.Error())
			return
		}
		if outcome.refused {
			// Another machine answered on this route. Redialing reaches it again, so the link waits for a person.
			l.mu.Lock()
			l.wanted = false
			l.state = LinkState{Kind: orchd.HostLinkStateBlocked, Reason: outcome.reason, At: l.now()}
			l.mu.Unlock()
			l.endDial(d, outcome.reason)
			return
		}
		go l.finishDial(d, *answer.greeting, outcome.synced)
	})

	go func() {
		code := <-proc.Exited()
		d.mu.Lock()
		reason := d.ended
		stderr := append([]string(nil), d.stderr...)
		d.mu.Unlock()
		if reason == "" {
			reason = failureReason(l.name, code, stderr)
		}
		l.settle(d, nil, errors.New(reason))
		l.linkDown(proc, reason)
	}()
}

// sshSpawner starts the far orchd over ssh, with its three pipes held here.
func sshSpawner(orchDir types.OrchDir, host types.HostSettings, links types.OrchSettingsLinks, args []string) (LinkProcess, error) {
	argv, err := hosts.SshArgv(orchDir, hostSettingsOf(host), sshLinksOf(links), args)
	if err != nil {
		return nil, err
	}
	command := exec.Command(argv[0], argv[1:]...)
	stdinRead, stdinWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	stdoutRead, stdoutWrite, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, stdinRead.Close(), stdinWrite.Close())
	}
	stderrRead, stderrWrite, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, stdinRead.Close(), stdinWrite.Close(), stdoutRead.Close(), stdoutWrite.Close())
	}
	command.Stdin = stdinRead
	command.Stdout = stdoutWrite
	command.Stderr = stderrWrite
	if err := command.Start(); err != nil {
		return nil, errors.Join(err, stdinRead.Close(), stdinWrite.Close(), stdoutRead.Close(), stdoutWrite.Close(), stderrRead.Close(), stderrWrite.Close())
	}
	// The child holds its own ends now; the parent keeps the ends it reads and writes.
	if err := errors.Join(stdinRead.Close(), stdoutWrite.Close(), stderrWrite.Close()); err != nil {
		return nil, errors.Join(err, command.Process.Kill(), stdinWrite.Close(), stdoutRead.Close(), stderrRead.Close())
	}
	process := &sshProcess{stdin: stdinWrite, stdout: stdoutRead, stderr: stderrRead, exited: make(chan *int64, 1), command: command}
	go func() {
		process.exited <- exitCodeOf(command.Wait())
		close(process.exited)
		// Nothing writes to a process that has gone; the read ends stay open until their readers reach the end.
		_ = stdinWrite.Close()
	}()
	return process, nil
}

// sshProcess is an ssh process whose pipes this orchd holds.
type sshProcess struct {
	stdin   *os.File
	stdout  *os.File
	stderr  *os.File
	exited  chan *int64
	command *exec.Cmd
}

func (p *sshProcess) Stdin() io.Writer      { return p.stdin }
func (p *sshProcess) Stdout() io.Reader     { return p.stdout }
func (p *sshProcess) Stderr() io.Reader     { return p.stderr }
func (p *sshProcess) Exited() <-chan *int64 { return p.exited }

// Kill ends the process. A process that already ended cannot be killed, and Exited says so.
func (p *sshProcess) Kill() {
	_ = p.command.Process.Kill()
}

// exitCodeOf is the exit code of a process that ended: nil when a signal ended it or it failed to end cleanly.
func exitCodeOf(err error) *int64 {
	if err == nil {
		zero := int64(0)
		return &zero
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() >= 0 {
		code := int64(exitErr.ExitCode())
		return &code
	}
	return nil
}

func hostSettingsOf(host types.HostSettings) hosts.HostSettings {
	out := hosts.HostSettings{Dest: host.Dest, Port: host.Port, OrchDir: host.OrchDir}
	if host.Shell != nil {
		shell := types.HostShell(*host.Shell)
		out.Shell = &shell
	}
	return out
}

func sshLinksOf(links types.OrchSettingsLinks) hosts.LinkSshSettings {
	return hosts.LinkSshSettings{
		SshCommand:         links.SSHCommand,
		ConnectTimeoutS:    links.ConnectTimeoutS,
		KeepaliveIntervalS: links.KeepaliveIntervalS,
		KeepaliveCount:     links.KeepaliveCount,
	}
}

func (d *dial) isSettled() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.settled
}

// settle ends a dial's attempt with its outcome, once. The first outcome is the one that stands.
func (l *HostLink) settle(d *dial, greeting *orchd.HostGreeting, err error) {
	d.mu.Lock()
	if d.settled {
		d.mu.Unlock()
		return
	}
	d.settled = true
	d.greeting = greeting
	d.err = err
	d.mu.Unlock()
	close(d.done)
	l.mu.Lock()
	if l.dial == d {
		l.dial = nil
	}
	l.mu.Unlock()
}

// endDial records why a dial ends, ends its attempt with that reason, and ends its process.
func (l *HostLink) endDial(d *dial, reason string) {
	d.mu.Lock()
	d.ended = reason
	d.mu.Unlock()
	l.settle(d, nil, errors.New(reason))
	if d.proc != nil {
		d.proc.Kill()
	}
}

type greetOutcome struct {
	refused bool
	reason  string
	synced  <-chan error
}

// greeted runs when the far side says which host it is: it binds the name to that host, or refuses a
// different machine. A bound host's link is recorded open, its heartbeat starts, and this orchd
// catches up on its agents there, reported on synced.
func (l *HostLink) greeted(greeting orchd.HostGreeting, drop func(reason string)) (greetOutcome, error) {
	ctx := l.ctx
	now := l.now()
	binding, err := l.deps.Store.BindHostName(ctx, l.name, greeting.Host, now)
	if err != nil {
		return greetOutcome{}, err
	}
	if binding.Kind == "mismatch" {
		l.mu.Lock()
		dest := l.host.Dest
		l.mu.Unlock()
		return greetOutcome{refused: true, reason: fmt.Sprintf("%s answered as host %s, id %s, but %s is bound to host id %s. A different machine answered; run 'orch host forget %s' if it replaced the old one", dest, greeting.Host.Name, greeting.Host.Id, l.name, binding.BoundID, l.name)}, nil
	}
	// When this host last answered, read before this link's own row says "now".
	last, err := l.deps.Store.LatestHostLink(ctx, greeting.Host.Id)
	if err != nil {
		return greetOutcome{}, err
	}
	var lastSeen *int64
	if last != nil {
		seen := last.LastSeen
		lastSeen = &seen
	}
	if err := l.deps.Store.OpenHostLink(ctx, greeting.Host.Id, now); err != nil {
		return greetOutcome{}, err
	}
	l.mu.Lock()
	l.far = &greeting
	l.state = LinkState{Kind: orchd.HostLinkStateSynchronizing, Greeting: &greeting, Attempt: l.failures + 1}
	l.mu.Unlock()
	l.deps.Changed(l.name)
	l.startPinging(greeting.Host.Id, drop)
	synced := make(chan error, 1)
	go func() { synced <- l.subscribe(ctx, greeting.Host.Id, lastSeen) }()
	return greetOutcome{synced: synced}, nil
}

// finishDial waits for the catch-up of a greeted far side, then makes the link up, or ends the dial.
func (l *HostLink) finishDial(d *dial, greeting orchd.HostGreeting, synced <-chan error) {
	err := <-synced
	l.mu.Lock()
	current := l.process == d.proc
	l.mu.Unlock()
	if !current {
		return
	}
	if err != nil {
		l.endDial(d, fmt.Sprintf("%s did not send the state of its agents: %s", l.name, err))
		return
	}
	l.linkUp(greeting)
	l.settle(d, &greeting, nil)
}

// linkUp makes the link up: this orchd is in step with the far one.
func (l *HostLink) linkUp(greeting orchd.HostGreeting) {
	l.mu.Lock()
	l.state = LinkState{Kind: orchd.HostLinkStateUp, Greeting: &greeting, Since: l.now()}
	l.mu.Unlock()
	l.reattachScreens()
	l.logInfo("host.link-up", map[string]any{"host": l.name, "hostId": greeting.Host.Id, "version": greeting.Version, "commit": greeting.Commit})
}

// subscribe follows the far orchd's events about the agents this host asked it to run. A place held in
// its log resumes right after the last event taken, so nothing a dropped link missed is lost or taken
// twice, while the far orchd last answered within links.resume_max_age_ms and still writes that log.
// Otherwise the place is dropped: this orchd reloads what the far orchd holds of those agents now, and
// follows from the place that state was read at. The link is up only once this settles.
func (l *HostLink) subscribe(ctx context.Context, hostID orchd.HostId, lastSeen *int64) error {
	store := l.deps.Store
	held, err := store.HostEventCursor(ctx, hostID)
	if err != nil {
		return err
	}
	fresh := lastSeen != nil && l.now()-*lastSeen <= l.deps.Settings().Links.ResumeMaxAgeMS
	var place *orchd.EventLogPlace
	if fresh {
		place = held
	}
	l.mu.Lock()
	l.place = place
	l.heldEvents = nil
	l.mu.Unlock()
	if held != nil && !fresh {
		if err := store.ForgetHostEventCursor(ctx, hostID); err != nil {
			return err
		}
	}
	askedAt := l.now()
	if _, err := ask[json.RawMessage](ctx, l, "subscribe-events", orchd.SubscribeEventsBody{Place: place}); err != nil {
		return err
	}
	// By now the far orchd has replayed what was missed, or said the place does not continue.
	l.mu.Lock()
	noPlace := l.place == nil
	l.mu.Unlock()
	if noPlace {
		return l.reload(ctx, hostID, askedAt)
	}
	return nil
}

// reload reads what the far orchd holds now of the agents this host asked it to run, hands it on, and
// holds the place in its log that state was read at. askedAt is when the state was asked for.
func (l *HostLink) reload(ctx context.Context, hostID orchd.HostId, askedAt int64) error {
	status, err := ask[orchd.PeerFleetStatus](ctx, l, "peer-status", struct{}{})
	if err != nil {
		return err
	}
	l.mu.Lock()
	still := l.far != nil && l.far.Host.Id == hostID
	l.mu.Unlock()
	if !still {
		return nil
	}
	l.deps.Agents(types.LinkedHost{ID: types.HostId(hostID), Name: l.name}, status.Rows, askedAt)
	place := status.Place
	l.mu.Lock()
	l.place = &place
	held := l.heldEvents
	l.heldEvents = nil
	l.mu.Unlock()
	if err := l.deps.Store.SetHostEventCursor(ctx, hostID, place); err != nil {
		return err
	}
	for _, item := range held {
		l.take(item.event, item.seq)
	}
	return nil
}

// dropPlace runs when the far orchd says its log no longer keeps the events this orchd follows: the
// place is dropped, and the state reloaded next gives one to follow from.
func (l *HostLink) dropPlace() {
	l.mu.Lock()
	far := l.far
	if far == nil {
		l.mu.Unlock()
		return
	}
	l.place = nil
	l.mu.Unlock()
	if err := l.deps.Store.ForgetHostEventCursor(l.ctx, far.Host.Id); err != nil {
		l.logWarn("host.cursor-forget-failed", map[string]any{"host": l.name, "error": err.Error()})
	}
}

// take handles one event from the far orchd. With no place held it waits for the state being reloaded,
// which gives one. An event at or below the place is already in the state this orchd holds, so it is
// dropped. Any other is handed on, and the place moves to it.
func (l *HostLink) take(event types.NotifyEvent, seq *int64) {
	l.mu.Lock()
	far := l.far
	if far == nil {
		l.mu.Unlock()
		return
	}
	if l.place == nil {
		l.heldEvents = append(l.heldEvents, heldEvent{event: event, seq: seq})
		l.mu.Unlock()
		return
	}
	if seq != nil && *seq <= l.place.Seq {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	l.deps.Events(types.LinkedHost{ID: types.HostId(far.Host.Id), Name: l.name}, event)
	if seq == nil {
		return
	}
	l.mu.Lock()
	if l.place == nil {
		l.mu.Unlock()
		return
	}
	place := orchd.EventLogPlace{Log: l.place.Log, Seq: *seq}
	l.place = &place
	l.mu.Unlock()
	if err := l.deps.Store.SetHostEventCursor(l.ctx, far.Host.Id, place); err != nil {
		l.logWarn("host.cursor-set-failed", map[string]any{"host": l.name, "error": err.Error()})
	}
}

// receive handles a line from the far orchd that is not the greeting.
func (l *HostLink) receive(line any) {
	switch typed := line.(type) {
	case orchd.ReplyLine:
		if typed.Id == nil {
			return
		}
		data, err := json.Marshal(typed.Result)
		if err != nil {
			l.settlePending(*typed.Id, pendingOutcome{err: err})
			return
		}
		l.settlePending(*typed.Id, pendingOutcome{value: data})
	case orchd.ErrorLine:
		if typed.Id == nil {
			return
		}
		l.settlePending(*typed.Id, pendingOutcome{err: client.ResponseError(typed)})
	case orchd.EventLine:
		event, err := notifyEventOf(typed.Event)
		if err != nil {
			l.logWarn("host.event-unreadable", map[string]any{"host": l.name, "error": err.Error()})
			return
		}
		l.take(event, typed.Seq)
	case orchd.SnapshotRequiredLine:
		l.dropPlace()
	case orchd.MonitorLine, orchd.DeliveryLine:
		// No bridge or monitor watch attaches over a host link.
	case orchd.ScreenLine:
		l.takeScreen(typed.Key, typed.Chunk)
	default:
		l.logWarn("host.unknown-line", map[string]any{"host": l.name})
	}
}

// notifyEventOf reads an event the far orchd sent, in the shape its schema gives it.
func notifyEventOf(value any) (types.NotifyEvent, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return types.NotifyEvent{}, err
	}
	var event types.NotifyEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return types.NotifyEvent{}, err
	}
	return event, nil
}

// startPinging proves the link carries traffic. Each tick: a far side that sent nothing for
// links.silence_timeout_ms is dropped, and otherwise it is asked to answer.
func (l *HostLink) startPinging(hostID orchd.HostId, drop func(reason string)) {
	links := l.deps.Settings().Links
	stop := make(chan struct{})
	l.mu.Lock()
	l.pingStop = stop
	l.mu.Unlock()
	tick := func() {
		l.mu.Lock()
		silent := l.now() - l.lastHeard
		l.mu.Unlock()
		if silent > links.SilenceTimeoutMS {
			drop(fmt.Sprintf("%s sent nothing for %dms, past the %dms links.silence_timeout_ms allows", l.name, silent, links.SilenceTimeoutMS))
			return
		}
		if _, err := l.Ping(l.ctx); err != nil {
			l.logWarn("host.ping-failed", map[string]any{"host": l.name, "error": err.Error()})
			return
		}
		if err := l.deps.Store.TouchHostLink(l.ctx, hostID, l.now()); err != nil {
			l.logWarn("host.touch-failed", map[string]any{"host": l.name, "error": err.Error()})
		}
	}
	go func() {
		tick()
		ticker := time.NewTicker(ms(links.PingIntervalMS))
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				tick()
			}
		}
	}()
}

// linkDown runs when the far process ended: the link is down, everything waiting on it fails, and a
// link still wanted redials after a backoff.
func (l *HostLink) linkDown(proc LinkProcess, reason string) {
	now := l.now()
	l.mu.Lock()
	if l.process != proc {
		l.mu.Unlock()
		return
	}
	l.process = nil
	if l.pingStop != nil {
		close(l.pingStop)
		l.pingStop = nil
	}
	was := l.state
	established := was.Kind == orchd.HostLinkStateUp
	l.far = nil
	l.place = nil
	l.heldEvents = nil
	if was.Kind == orchd.HostLinkStateUp && now-was.Since >= l.deps.Settings().Links.RetryResetAfterMS {
		l.failures = 0
	}
	pending := l.pending
	l.pending = map[int64]chan pendingOutcome{}
	screenKeys := make([]string, 0, len(l.screens))
	for key := range l.screens {
		screenKeys = append(screenKeys, key)
	}
	if !l.wanted {
		// A blocked link keeps saying why; any other is simply down.
		if l.state.Kind != orchd.HostLinkStateBlocked {
			l.state = LinkState{Kind: orchd.HostLinkStateDown, Reason: reason, At: now}
		}
	} else {
		l.scheduleRetryLocked(reason, now, established)
	}
	wanted := l.wanted
	l.mu.Unlock()

	if was.Greeting != nil && (was.Kind == orchd.HostLinkStateUp || was.Kind == orchd.HostLinkStateSynchronizing) {
		if err := l.deps.Store.CloseHostLink(l.ctx, was.Greeting.Host.Id, now); err != nil {
			l.logWarn("host.link-close-failed", map[string]any{"host": l.name, "error": err.Error()})
		}
		l.deps.Changed(l.name)
		l.logWarn("host.link-down", map[string]any{"host": l.name, "reason": reason})
	}
	for _, reply := range pending {
		reply <- pendingOutcome{err: &LinkUnanswered{Message: fmt.Sprintf("%s went offline: %s", l.name, reason)}}
	}
	if !wanted {
		for _, key := range screenKeys {
			l.takeScreen(key, endChunk(fmt.Sprintf("%s went offline", l.name)))
		}
		return
	}
	if established {
		for _, key := range screenKeys {
			l.takeScreen(key, dataChunk(fmt.Sprintf("\r\n[orch] %s went offline: %s. Reconnecting.\r\n", l.name, reason)))
		}
	}
}

// scheduleRetryLocked sets the wait before the next dial, which doubles with each failed dial, capped,
// each one a random time between half of it and all of it: hosts that drop together never redial
// together. A working link that just dropped redials after the short links.retry_after_loss_ms first.
// The caller holds l.mu.
func (l *HostLink) scheduleRetryLocked(reason string, now int64, established bool) {
	links := l.deps.Settings().Links
	var ceiling float64
	if established && l.failures == 0 {
		ceiling = float64(links.RetryAfterLossMS)
	} else {
		ceiling = math.Min(float64(links.RetryCapMS), float64(links.RetryFloorMS)*math.Pow(2, float64(l.failures)))
	}
	waitMs := int64(math.Ceil(ceiling * (0.5 + mathrand.Float64()/2)))
	l.failures++
	l.state = LinkState{Kind: orchd.HostLinkStateBackoff, Reason: reason, At: now, RetryAt: now + waitMs, Attempt: l.failures}
	l.retryTimer = time.AfterFunc(ms(waitMs), l.redial)
}

// redial dials again when the backoff ends, while the link is still wanted and still backing off.
func (l *HostLink) redial() {
	l.mu.Lock()
	l.retryTimer = nil
	if !l.wanted || l.state.Kind != orchd.HostLinkStateBackoff {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	// A failed redial lands in linkDown, which schedules the next one.
	if _, err := l.Connect(l.ctx); err != nil {
		l.logDebug("host.redial-failed", map[string]any{"host": l.name, "error": err.Error()})
	}
}

func (l *HostLink) logInfo(event string, fields map[string]any) {
	l.deps.Logger.Info(event, logFields(fields), nil)
}

func (l *HostLink) logWarn(event string, fields map[string]any) {
	l.deps.Logger.Warn(event, logFields(fields), nil)
}

func (l *HostLink) logDebug(event string, fields map[string]any) {
	l.deps.Logger.Debug(event, logFields(fields), nil)
}

// HostLinks keeps every configured host's link in step with settings.hosts.
type HostLinks struct {
	ctx   context.Context
	deps  *HostLinkDeps
	mu    sync.Mutex
	links map[string]*HostLink
}

// NewHostLinks makes the links of this orchd. ctx ends the background work of every link.
func NewHostLinks(ctx context.Context, deps HostLinkDeps) *HostLinks {
	return &HostLinks{ctx: ctx, deps: &deps, links: map[string]*HostLink{}}
}

func sortedNames[V any](values map[string]V) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Link returns the link for a configured host. It refuses a name settings does not give a host.
func (h *HostLinks) Link(name string) (*HostLink, error) {
	configured := h.deps.Settings().Hosts
	host, ok := configured[name]
	if !ok {
		names := sortedNames(configured)
		if len(names) == 0 {
			return nil, fmt.Errorf("no host named %s in settings.hosts; none are configured", name)
		}
		return nil, fmt.Errorf("no host named %s in settings.hosts; configured: %s", name, strings.Join(names, ", "))
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	link := h.links[name]
	if link == nil {
		link = newHostLink(h.ctx, name, host, h.deps)
		h.links[name] = link
	} else {
		link.Retarget(host)
	}
	return link, nil
}

// ProcessIsLive asks, over its link, whether a process instance runs on a linked host. A host with no
// configured name answers no; one that cannot be reached fails.
func (h *HostLinks) ProcessIsLive(ctx context.Context, host types.LinkedHost, process orchd.HostedProcess) (bool, error) {
	if _, ok := h.deps.Settings().Hosts[host.Name]; !ok {
		return false, nil
	}
	link, err := h.Link(host.Name)
	if err != nil {
		return false, err
	}
	if _, err := link.RequireUp(ctx); err != nil {
		return false, err
	}
	alive, err := link.Alive(ctx, []orchd.HostedProcess{process})
	if err != nil {
		return false, err
	}
	return len(alive) > 0 && alive[0], nil
}

// Follow brings up the link to every configured host that runs an agent this orchd holds a row for
// and has not seen end, so its events reach this orchd from the moment it starts.
func (h *HostLinks) Follow(ctx context.Context) error {
	self, err := hosts.HostIdentity()
	if err != nil {
		return err
	}
	running, err := h.deps.Store.HostsRunningLiveAgents(ctx, self.Id)
	if err != nil {
		return err
	}
	runningSet := make(map[orchd.HostId]bool, len(running))
	for _, id := range running {
		runningSet[id] = true
	}
	for _, name := range sortedNames(h.deps.Settings().Hosts) {
		hostID, err := h.deps.Store.HostIDOfName(ctx, name)
		if err != nil {
			return err
		}
		if hostID == nil || !runningSet[*hostID] {
			continue
		}
		link, err := h.Link(name)
		if err != nil {
			return err
		}
		go func(name string, link *HostLink) {
			if _, err := link.Connect(h.ctx); err != nil {
				h.deps.Logger.Warn("host.follow-failed", logFields(map[string]any{"host": name, "error": err.Error()}), nil)
			}
		}(name, link)
	}
	return nil
}

// EndScreen ends every viewer here of an agent's screen, on whichever link streams it: the agent ended.
func (h *HostLinks) EndScreen(key string, reason string) {
	h.mu.Lock()
	links := make([]*HostLink, 0, len(h.links))
	for _, link := range h.links {
		links = append(links, link)
	}
	h.mu.Unlock()
	for _, link := range links {
		link.endScreen(key, reason)
	}
}

// Views is every configured host's link, linked or not, in name order.
func (h *HostLinks) Views(ctx context.Context) ([]orchd.HostLinkView, error) {
	names := sortedNames(h.deps.Settings().Hosts)
	views := make([]orchd.HostLinkView, 0, len(names))
	for _, name := range names {
		link, err := h.Link(name)
		if err != nil {
			return nil, err
		}
		view, err := link.View(ctx)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

// Reconcile drops links to hosts settings no longer names, and retargets the rest.
func (h *HostLinks) Reconcile(settings types.InstallSettings) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for name, link := range h.links {
		host, ok := settings.Hosts[name]
		if !ok {
			link.Close()
			delete(h.links, name)
			continue
		}
		link.Retarget(host)
	}
}

// CloseAll ends every link.
func (h *HostLinks) CloseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, link := range h.links {
		link.Close()
	}
	h.links = map[string]*HostLink{}
}
