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
	"maps"
	"math"
	mathrand "math/rand"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// linkProcess is the far side as a process: its pipes, and how it ended.
type linkProcess interface {
	// Stdin takes the requests this side sends.
	Stdin() io.Writer
	// Stdout carries the lines the far side sends.
	Stdout() io.Reader
	// Stderr carries what the far side writes to its standard error.
	Stderr() io.Reader
	// Exited receives once when the process is gone: its exit code, or nil when a signal ended it.
	Exited() <-chan *int64
	// Kill ends the process. A process that already ended is not an error.
	Kill() error
}

// linkSpawner starts the far process of a link with the arguments the far verb takes.
type linkSpawner func(orchDir types.OrchDir, host types.HostSettings, links types.OrchSettingsLinks, args []string) (linkProcess, error)

// hostEventSink receives an event a linked host's orchd sent about one of this host's agents.
type hostEventSink func(host types.LinkedHost, event types.NotifyEvent)

// hostAgentsSink receives a linked host's own rows for the agents this host asked it to run, read as
// its link came up. askedAt is when they were asked for: an agent made here since is not in them.
type hostAgentsSink func(host types.LinkedHost, rows []orchd.StatusRow, askedAt int64)

// linkState is where a link stands. Greeting is set while synchronizing and up, since once up,
// Reason while backing off, down or blocked, at when that state began, retryAt while backing off,
// and attempt while connecting, synchronizing or backing off.
type linkState struct {
	Kind     orchd.HostLinkState
	Greeting *orchd.HostGreeting
	since    int64
	Reason   string
	at       int64
	retryAt  int64
	attempt  int64
}

// linkUnanswered is a request the far orchd may or may not have taken: the link was not up,
// dropped under it, or got no answer in time. Its outcome is not known here.
type linkUnanswered struct {
	Message string
}

func (e *linkUnanswered) Error() string { return e.Message }

// helloID is the id of the `peer-hello` `orch host serve` sends for this link; the far orchd's reply
// to it is the greeting. Every request this side sends counts up from the next one.
const helloID int64 = 0

// commandNotFound is the exit code a POSIX shell gives a command it cannot find.
const commandNotFound = 127

var orchNotFound = regexp.MustCompile(`orch: (?:command )?not found|'orch' is not recognized`)

// HostLink is the link to one configured host.
type HostLink struct {
	name  string
	links *HostLinks
	ctx   context.Context

	mu         sync.Mutex
	host       types.HostSettings
	state      linkState
	process    linkProcess
	dial       *dial
	pending    map[int64]chan pendingOutcome
	nextID     int64
	failures   int64
	wanted     bool
	redials    int64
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
	proc     linkProcess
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
	seq   orchd.Optional[int64]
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
func newHostLink(ctx context.Context, name string, host types.HostSettings, links *HostLinks) *HostLink {
	return &HostLink{
		name:    name,
		links:   links,
		ctx:     ctx,
		host:    host,
		state:   linkState{Kind: orchd.HostLinkStateIdle},
		pending: map[int64]chan pendingOutcome{},
		nextID:  1,
		screens: map[string]*linkedScreen{},
	}
}

func ms(value int64) time.Duration { return time.Duration(value) * time.Millisecond }

func (l *HostLink) now() int64 {
	return l.links.now().UnixMilli()
}

// Current returns where the link stands.
func (l *HostLink) Current() linkState {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state
}

// isUp reports whether the link is up.
func (l *HostLink) isUp() bool {
	return l.Current().Kind == orchd.HostLinkStateUp
}

// retarget makes the link reach host as settings now say. A changed destination drops the link.
func (l *HostLink) retarget(host types.HostSettings) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if host.Dest == l.host.Dest && host.OrchDir == l.host.OrchDir {
		return
	}
	l.host = host
	if l.process != nil {
		l.killProcess(l.process)
	}
}

// killProcess ends a far process. Nothing waits on the kill, so a failure goes to the link's logger.
func (l *HostLink) killProcess(process linkProcess) {
	if err := process.Kill(); err != nil {
		l.links.logger.Warn("link.kill-failed", orchlog.Text("host", l.name), orchlog.Err(err))
	}
}

// connect brings the link up, or joins the attempt already running. It fails with why the link is down.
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
	l.redials++
	l.state = linkState{Kind: orchd.HostLinkStateConnecting, attempt: l.failures + 1}
	host := l.host
	l.mu.Unlock()
	l.startProcess(d, host, l.links.settings().Links)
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
		tail = fmt.Sprintf("Last seen %s ago.", format.FormatAgeAt(float64(*seen), float64(l.now())))
	}
	return orchd.HostGreeting{}, fmt.Errorf("%s is offline: %s. %s", l.name, err, tail)
}

// ping proves the far orchd answers.
func (l *HostLink) ping(ctx context.Context) (orchd.DaemonStatusResult, error) {
	return ask(ctx, l, wire.DaemonStatusCall(), 0)
}

// alive reports whether each process is alive on this host, in order: a caller on this host proving
// its process. It fails while the link is down: the answer is unknown.
func (l *HostLink) alive(ctx context.Context, processes []orchd.HostedProcess) ([]bool, error) {
	if processes == nil {
		processes = []orchd.HostedProcess{}
	}
	for _, process := range processes {
		if err := l.requireHere(ctx, process); err != nil {
			return nil, err
		}
	}
	result, err := Call(ctx, l, wire.PeerAliveCall(orchd.PeerAliveRequest{Processes: processes}), 0)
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
	l.redials++
	if l.process != nil {
		l.killProcess(l.process)
	} else if l.state.Kind == orchd.HostLinkStateBackoff {
		l.state = linkState{Kind: orchd.HostLinkStateDown, Reason: l.state.Reason, at: l.state.at}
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
		view.LastSeen = orchd.Some(value)
	}
	if state.Kind == orchd.HostLinkStateBackoff || state.Kind == orchd.HostLinkStateDown || state.Kind == orchd.HostLinkStateBlocked {
		reason := state.Reason
		view.Reason = orchd.Some(reason)
	}
	if state.Kind == orchd.HostLinkStateBackoff {
		retryAt := float64(state.retryAt)
		view.RetryAt = orchd.Some(retryAt)
	}
	if state.Kind == orchd.HostLinkStateConnecting || state.Kind == orchd.HostLinkStateSynchronizing || state.Kind == orchd.HostLinkStateBackoff {
		attempt := state.attempt
		view.Attempt = orchd.Some(attempt)
	}
	return view, nil
}

func (l *HostLink) hostID(ctx context.Context) (orchd.Optional[orchd.HostId], error) {
	return l.links.store.HostIDOfName(ctx, l.name)
}

func (l *HostLink) lastSeen(ctx context.Context) (*int64, error) {
	hostID, err := l.hostID(ctx)
	if err != nil || !hostID.Set {
		return nil, err
	}
	link, err := l.links.store.LatestHostLink(ctx, hostID.Value)
	if err != nil || link == nil {
		return nil, err
	}
	if !link.Until.Set && l.isUp() {
		now := l.now()
		return &now, nil
	}
	seen := link.LastSeen
	return &seen, nil
}

// Call asks the host's orchd once the link is up. It fails while the link is down, or with the far
// orchd's refusal. waitMs is how long the far orchd may take on top of the link's own request time:
// a verb that waits on its agent there answers only once that wait ends.
func Call[R any](ctx context.Context, l *HostLink, call wire.Call[R], waitMs int64) (R, error) {
	if !l.isUp() {
		var zero R
		return zero, fmt.Errorf("%s is not linked, so orch cannot ask it", l.name)
	}
	return ask(ctx, l, call, waitMs)
}

// ask asks the host's orchd whatever the link state is.
func ask[R any](ctx context.Context, l *HostLink, call wire.Call[R], waitMs int64) (R, error) {
	var zero R
	params, err := wire.CallParams(call)
	if err != nil {
		return zero, err
	}
	raw, err := l.request(ctx, call.Method(), params, waitMs, orchd.Optional[string]{})
	if err != nil {
		return zero, err
	}
	return wire.DecodeResult[R](call.Method(), raw)
}

// Deliver asks the host's orchd to do something once. A request the link dropped under, or that got
// no answer in time, may or may not have been taken, so it is sent again under the same id once the
// link is back: the far orchd answers a request it already took with what it answered then. It gives
// up links.deliver_timeout_ms after the first send.
func Deliver[R any](ctx context.Context, l *HostLink, call wire.Call[R], waitMs int64) (R, error) {
	var zero R
	method := call.Method()
	params, err := wire.CallParams(call)
	if err != nil {
		return zero, err
	}
	once, err := newOnce()
	if err != nil {
		return zero, err
	}
	links := l.links.settings().Links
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
		raw, err := l.request(ctx, method, params, waitMs, orchd.Some(once))
		if err == nil {
			return wire.DecodeResult[R](method, raw)
		}
		var unanswered *linkUnanswered
		if !errors.As(err, &unanswered) || l.now() >= *deadline {
			return zero, err
		}
	}
}

// sleep waits for wait, or until ctx ends. Every reconnect wait of a link is one of these.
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
func (l *HostLink) request(ctx context.Context, method string, params json.RawMessage, waitMs int64, once orchd.Optional[string]) (json.RawMessage, error) {
	l.mu.Lock()
	process := l.process
	if process == nil {
		l.mu.Unlock()
		return nil, &linkUnanswered{Message: fmt.Sprintf("%s is not linked, so orch cannot ask it", l.name)}
	}
	id := l.nextID
	l.nextID++
	reply := make(chan pendingOutcome, 1)
	l.pending[id] = reply
	timeoutMs := l.links.settings().Links.RequestTimeoutMS + waitMs
	l.mu.Unlock()

	l.writeMu.Lock()
	_, writeErr := io.WriteString(process.Stdin(), wire.EncodeRequest(id, method, params, once))
	l.writeMu.Unlock()
	if writeErr != nil {
		l.forget(id)
		return nil, &linkUnanswered{Message: fmt.Sprintf("%s went offline: %s", l.name, writeErr)}
	}

	timer := time.NewTimer(ms(timeoutMs))
	defer timer.Stop()
	select {
	case outcome := <-reply:
		return outcome.value, outcome.err
	case <-timer.C:
		l.forget(id)
		return nil, &linkUnanswered{Message: fmt.Sprintf("%s did not answer %s within %dms", l.name, method, timeoutMs)}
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

func sendScreenCall[R any](s *screenSource, call wire.Call[R]) <-chan error {
	out := make(chan error, 1)
	go func() {
		_, err := Call(s.ctx, s.link, call, 0)
		out <- err
	}()
	return out
}

// Input sends keystrokes to the screen on the far host.
func (s *screenSource) Input(data string) <-chan error {
	return sendScreenCall(s, wire.ScreenInputCall(wire.ScreenInputParams{Key: s.key, Data: data}))
}

// Resize asks the far terminal for a new size.
func (s *screenSource) Resize(cols int64, rows int64) <-chan error {
	s.link.mu.Lock()
	if current := s.link.screens[s.key]; current != nil {
		current.cols = cols
		current.rows = rows
	}
	s.link.mu.Unlock()
	return sendScreenCall(s, wire.ScreenResizeCall(wire.ScreenResizeParams{Key: s.key, Cols: cols, Rows: rows}))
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
func (l *HostLink) AttachScreen(ctx context.Context, key string, cols int64, rows int64, viewer func(chunk orchd.ScreenChunk)) (*screenSource, <-chan error) {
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
		_, err := Call(ctx, l, wire.PeerAttachScreenCall(wire.PeerAttachScreenParams{Key: key, Cols: cols, Rows: rows}), 0)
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
		if _, err := Call(ctx, l, wire.PeerAttachScreenCall(wire.PeerAttachScreenParams{Key: key, Cols: cols, Rows: rows}), 0); err != nil {
			l.links.logger.Warn("host.screen-refresh-failed", orchlog.Text("host", l.name), orchlog.Text("key", key), orchlog.Text("error", err.Error()))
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
		if _, err := Call(ctx, l, wire.ScreenDetachCall(wire.ScreenDetachParams{Key: key}), 0); err != nil {
			l.links.logger.Debug("host.screen-detach-failed", orchlog.Text("host", l.name), orchlog.Text("key", key), orchlog.Text("error", err.Error()))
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
			if _, err := Call(l.ctx, l, wire.PeerAttachScreenCall(wire.PeerAttachScreenParams{Key: item.key, Cols: item.cols, Rows: item.rows}), 0); err != nil {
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
	if kind, err := chunk.Kind(); err == nil && kind == orchd.ScreenChunkKindEnd {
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
	// The constructor fails only on a value it cannot hold; this one is always a data piece.
	chunk, _ := orchd.NewScreenChunkData(orchd.ScreenChunkData{Kind: orchd.Data, Data: data})
	return chunk
}

// endChunk is the piece that ends a screen stream, with the reason it ended.
func endChunk(reason string) orchd.ScreenChunk {
	// The constructor fails only on a value it cannot hold; this one is always an end piece.
	chunk, _ := orchd.NewScreenChunkEnd(orchd.ScreenChunkEnd{Kind: orchd.End, Reason: reason})
	return chunk
}

// requireHere refuses to ask this host about a process recorded on another one.
func (l *HostLink) requireHere(ctx context.Context, process orchd.HostedProcess) error {
	bound, err := l.hostID(ctx)
	if err != nil {
		return err
	}
	if !bound.Set || bound.Value != process.Host {
		return fmt.Errorf("process %d is recorded on host %s, not on %s", process.Pid, process.Host, l.name)
	}
	return nil
}

// greetingAnswer is the far orchd's answer to peer-hello: its greeting, or why it could not be read.
type greetingAnswer struct {
	greeting *orchd.HostGreeting
	reason   string
}

// greetingOf reads a line as the far orchd's answer to peer-hello. It returns nil for any other line,
// which the caller hands to receive.
func greetingOf(line wire.Line) *greetingAnswer {
	switch typed := line.(type) {
	case wire.ErrorLine:
		if typed.Id.Set && typed.Id.Value == helloID {
			return &greetingAnswer{reason: typed.Error.Message}
		}
		return nil
	case wire.ReplyLine:
		if !typed.Id.Set || typed.Id.Value != helloID {
			return nil
		}
		greeting, err := wire.Parsed[orchd.HostGreeting]("HostGreeting", typed.Result)
		if err != nil {
			return &greetingAnswer{reason: "unreadable"}
		}
		return &greetingAnswer{greeting: &greeting}
	case wire.DeliveryLine, wire.EventLine, wire.MonitorLine, wire.ScreenLine, wire.SnapshotRequiredLine:
		return nil
	}
	return nil
}

// failureReason says why a link that never sent its greeting, or stopped answering, is down. The two
// refusals a new host gives are named with the step that clears them.
func failureReason(name string, code *int64, stderr []string) string {
	if isNotFoundFailure(code, stderr) {
		return fmt.Sprintf("orch is not installed on %s, or is not on the PATH that account's shell sets. Run orch host add %s again to see which orch it finds", name, name)
	}
	if len(stderr) > 0 {
		return stderrFailureReason(name, stderr)
	}
	if code == nil {
		return "ssh was stopped by a signal"
	}
	return fmt.Sprintf("ssh exited with code %d", *code)
}

// isNotFoundFailure is whether the far shell could not find orch: by its exit code, or by any stderr line naming it.
func isNotFoundFailure(code *int64, stderr []string) bool {
	// sh says `orch: not found`, cmd `'orch' is not recognized`, PowerShell `The term 'orch' is not recognized`.
	if code != nil && *code == commandNotFound {
		return true
	}
	return slices.ContainsFunc(stderr, orchNotFound.MatchString)
}

// stderrFailureReason names the refusal the last stderr line shows, or else quotes all of stderr. The caller
// holds at least one stderr line.
func stderrFailureReason(name string, stderr []string) string {
	last := stderr[len(stderr)-1]
	if strings.Contains(last, "Permission denied (publickey") {
		return fmt.Sprintf("%s refused orch's key. Put the line 'orch host key %s' prints into ~/.ssh/authorized_keys there", name, name)
	}
	if strings.Contains(last, "Host key verification failed") || strings.Contains(last, "REMOTE HOST IDENTIFICATION HAS CHANGED") {
		return fmt.Sprintf("%s presented a host key orch does not trust. Run orch host add %s again to review it", name, name)
	}
	return fmt.Sprintf("%s said:\n%s", name, strings.Join(stderr, "\n"))
}

// startProcess starts the far process of one dial and the goroutines that read it.
func (l *HostLink) startProcess(d *dial, host types.HostSettings, links types.OrchSettingsLinks) {
	// The far verb a link runs. The host's forced command decides the words that actually run, pinning
	// which host this link speaks for.
	proc, err := l.links.spawn(l.links.orchDir, host, links, []string{"host", "serve"})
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
		text := js.Trim(line)
		if text == "" {
			return
		}
		d.mu.Lock()
		d.stderr = append(d.stderr, text)
		d.mu.Unlock()
	})

	client.FramedLineReader(proc.Stdout(), func(raw string) {
		l.acceptFarLine(d, greetingTimer, raw)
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

// acceptFarLine handles one line the far process wrote to stdout: the greeting that starts the dial's link,
// or else a line the link receives. The greeting timer stops once any line arrives.
func (l *HostLink) acceptFarLine(d *dial, greetingTimer *time.Timer, raw string) {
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
		l.state = linkState{Kind: orchd.HostLinkStateBlocked, Reason: outcome.reason, at: l.now()}
		l.mu.Unlock()
		l.endDial(d, outcome.reason)
		return
	}
	go l.finishDial(d, *answer.greeting, outcome.synced)
}

// sshSpawner starts the far orchd over ssh, with its three pipes held here. A pipe that fails to close
// after the process ends goes to logger.
func sshSpawner(logger types.Logger) linkSpawner {
	return func(orchDir types.OrchDir, host types.HostSettings, links types.OrchSettingsLinks, args []string) (linkProcess, error) {
		remote, err := hosts.SpawnRemoteOrch(exec.CommandContext, orchDir, host, sshLinksOf(links), args)
		if err != nil {
			return nil, err
		}
		return linkProcessOf(remote, logger), nil
	}
}

// linkProcessOf is a started ssh process as the far side of a link: its pipes, and how it ended.
func linkProcessOf(remote *hosts.RemoteOrch, logger types.Logger) *sshProcess {
	process := &sshProcess{stdin: remote.Stdin, stdout: remote.Stdout, stderr: remote.Stderr, exited: make(chan *int64, 1), command: remote.Command}
	go func() {
		process.exited <- exitCodeOf(remote.Command.Wait())
		close(process.exited)
		// Nothing writes to a process that has gone; the read ends stay open until their readers reach the end.
		if err := remote.Stdin.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			logger.Warn("link.stdin-close-failed", orchlog.Err(err))
		}
	}()
	return process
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
func (p *sshProcess) Kill() error {
	if err := p.command.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("kill ssh process: %w", err)
	}
	return nil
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
		l.killProcess(d.proc)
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
	binding, err := l.links.store.BindHostName(ctx, l.name, greeting.Host, now)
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
	last, err := l.links.store.LatestHostLink(ctx, greeting.Host.Id)
	if err != nil {
		return greetOutcome{}, err
	}
	var lastSeen *int64
	if last != nil {
		seen := last.LastSeen
		lastSeen = &seen
	}
	if err := l.links.store.OpenHostLink(ctx, greeting.Host.Id, now); err != nil {
		return greetOutcome{}, err
	}
	l.mu.Lock()
	l.far = &greeting
	l.state = linkState{Kind: orchd.HostLinkStateSynchronizing, Greeting: &greeting, attempt: l.failures + 1}
	l.mu.Unlock()
	l.links.changed(l.name)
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
	l.state = linkState{Kind: orchd.HostLinkStateUp, Greeting: &greeting, since: l.now()}
	l.mu.Unlock()
	l.reattachScreens()
	l.links.logger.Info("host.link-up", orchlog.Text("host", l.name), orchlog.Text("hostId", string(greeting.Host.Id)), orchlog.Text("version", greeting.Version), orchlog.TextOrNull("commit", greeting.Commit))
}

// subscribe follows the far orchd's events about the agents this host asked it to run. A place held in
// its log resumes right after the last event taken, so nothing a dropped link missed is lost or taken
// twice, while the far orchd last answered within links.resume_max_age_ms and still writes that log.
// Otherwise the place is dropped: this orchd reloads what the far orchd holds of those agents now, and
// follows from the place that state was read at. The link is up only once this settles.
func (l *HostLink) subscribe(ctx context.Context, hostID orchd.HostId, lastSeen *int64) error {
	store := l.links.store
	held, err := store.HostEventCursor(ctx, hostID)
	if err != nil {
		return err
	}
	fresh := lastSeen != nil && l.now()-*lastSeen <= l.links.settings().Links.ResumeMaxAgeMS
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
	if _, err := ask(ctx, l, wire.SubscribeEventsCall(wire.SubscribeEventsParams{Place: place}), 0); err != nil {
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
	status, err := ask(ctx, l, wire.PeerStatusCall(wire.PeerStatusParams{}), 0)
	if err != nil {
		return err
	}
	l.mu.Lock()
	still := l.far != nil && l.far.Host.Id == hostID
	l.mu.Unlock()
	if !still {
		return nil
	}
	l.links.agents(types.LinkedHost{ID: orchd.HostId(hostID), Name: l.name}, status.Rows, askedAt)
	place := status.Place
	l.mu.Lock()
	l.place = &place
	held := l.heldEvents
	l.heldEvents = nil
	l.mu.Unlock()
	if err := l.links.store.SetHostEventCursor(ctx, hostID, place); err != nil {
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
	if err := l.links.store.ForgetHostEventCursor(l.ctx, far.Host.Id); err != nil {
		l.links.logger.Warn("host.cursor-forget-failed", orchlog.Text("host", l.name), orchlog.Text("error", err.Error()))
	}
}

// take handles one event from the far orchd. With no place held it waits for the state being reloaded,
// which gives one. An event at or below the place is already in the state this orchd holds, so it is
// dropped. Any other is handed on, and the place moves to it.
func (l *HostLink) take(event types.NotifyEvent, seq orchd.Optional[int64]) {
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
	if seq.Set && seq.Value <= l.place.Seq {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	l.links.events(types.LinkedHost{ID: orchd.HostId(far.Host.Id), Name: l.name}, event)
	if !seq.Set {
		return
	}
	l.mu.Lock()
	if l.place == nil {
		l.mu.Unlock()
		return
	}
	place := orchd.EventLogPlace{Log: l.place.Log, Seq: seq.Value}
	l.place = &place
	l.mu.Unlock()
	if err := l.links.store.SetHostEventCursor(l.ctx, far.Host.Id, place); err != nil {
		l.links.logger.Warn("host.cursor-set-failed", orchlog.Text("host", l.name), orchlog.Text("error", err.Error()))
	}
}

// receive handles a line from the far orchd that is not the greeting.
func (l *HostLink) receive(line wire.Line) {
	switch typed := line.(type) {
	case wire.ReplyLine:
		if !typed.Id.Set {
			return
		}
		l.settlePending(typed.Id.Value, pendingOutcome{value: typed.Result})
	case wire.ErrorLine:
		if !typed.Id.Set {
			return
		}
		l.settlePending(typed.Id.Value, pendingOutcome{err: client.ResponseError(orchd.ServerLineError(typed))})
	case wire.EventLine:
		l.take(typed.Event, typed.Seq)
	case wire.SnapshotRequiredLine:
		l.dropPlace()
	case wire.MonitorLine, wire.DeliveryLine:
		// No bridge or monitor watch attaches over a host link.
	case wire.ScreenLine:
		l.takeScreen(typed.Key, typed.Chunk)
	default:
		l.links.logger.Warn("host.unknown-line", orchlog.Text("host", l.name), orchlog.Text("line", fmt.Sprintf("%T", line)))
	}
}

// startPinging proves the link carries traffic. Each tick: a far side that sent nothing for
// links.silence_timeout_ms is dropped, and otherwise it is asked to answer.
func (l *HostLink) startPinging(hostID orchd.HostId, drop func(reason string)) {
	links := l.links.settings().Links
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
		if _, err := l.ping(l.ctx); err != nil {
			l.links.logger.Warn("host.ping-failed", orchlog.Text("host", l.name), orchlog.Text("error", err.Error()))
			return
		}
		if err := l.links.store.TouchHostLink(l.ctx, hostID, l.now()); err != nil {
			l.links.logger.Warn("host.touch-failed", orchlog.Text("host", l.name), orchlog.Text("error", err.Error()))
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
func (l *HostLink) linkDown(proc linkProcess, reason string) {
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
	if was.Kind == orchd.HostLinkStateUp && now-was.since >= l.links.settings().Links.RetryResetAfterMS {
		l.failures = 0
	}
	pending := l.pending
	l.pending = map[int64]chan pendingOutcome{}
	screenKeys := l.screenKeysLocked()
	wanted := l.wanted
	l.settleDownLocked(reason, now, established)
	l.mu.Unlock()

	l.announceLinkDown(was, now, reason)
	l.failPendingReplies(pending, reason)
	l.endScreensOnDown(screenKeys, wanted, established, reason)
}

// settleDownLocked sets what a link that just went down says about itself: a link still wanted schedules its
// redial, a blocked link keeps saying why, and any other is simply down. The caller holds l.mu.
func (l *HostLink) settleDownLocked(reason string, now int64, established bool) {
	if l.wanted {
		l.scheduleRetryLocked(reason, now, established)
		return
	}
	if l.state.Kind != orchd.HostLinkStateBlocked {
		l.state = linkState{Kind: orchd.HostLinkStateDown, Reason: reason, at: now}
	}
}

// screenKeysLocked lists the keys of the screens open on this link. The caller holds l.mu.
func (l *HostLink) screenKeysLocked() []string {
	keys := make([]string, 0, len(l.screens))
	for key := range l.screens {
		keys = append(keys, key)
	}
	return keys
}

// announceLinkDown records a link that was up or synchronizing as closed, and logs why it went down.
func (l *HostLink) announceLinkDown(was linkState, now int64, reason string) {
	if was.Greeting == nil || (was.Kind != orchd.HostLinkStateUp && was.Kind != orchd.HostLinkStateSynchronizing) {
		return
	}
	if err := l.links.store.CloseHostLink(l.ctx, was.Greeting.Host.Id, now); err != nil {
		l.links.logger.Warn("host.link-close-failed", orchlog.Text("host", l.name), orchlog.Text("error", err.Error()))
	}
	l.links.changed(l.name)
	l.links.logger.Warn("host.link-down", orchlog.Text("host", l.name), orchlog.Text("reason", reason))
}

// failPendingReplies answers every request still waiting on this link with the link going offline.
func (l *HostLink) failPendingReplies(pending map[int64]chan pendingOutcome, reason string) {
	for _, reply := range pending {
		reply <- pendingOutcome{err: &linkUnanswered{Message: fmt.Sprintf("%s went offline: %s", l.name, reason)}}
	}
}

// endScreensOnDown ends the open screens when the link is no longer wanted, and tells them it is reconnecting
// when it was established and will redial.
func (l *HostLink) endScreensOnDown(screenKeys []string, wanted, established bool, reason string) {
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
	links := l.links.settings().Links
	var ceiling float64
	if established && l.failures == 0 {
		ceiling = float64(links.RetryAfterLossMS)
	} else {
		ceiling = math.Min(float64(links.RetryCapMS), float64(links.RetryFloorMS)*math.Pow(2, float64(l.failures)))
	}
	waitMs := int64(math.Ceil(ceiling * (0.5 + mathrand.Float64()/2)))
	l.failures++
	l.state = linkState{Kind: orchd.HostLinkStateBackoff, Reason: reason, at: now, retryAt: now + waitMs, attempt: l.failures}
	go l.redialAfter(l.redials, ms(waitMs))
}

// redialAfter waits, then dials again while the link is still wanted and still backing off. A
// redial cancelled since it was scheduled, by a dial begun or a close, does nothing.
func (l *HostLink) redialAfter(redial int64, wait time.Duration) {
	if err := sleep(l.ctx, wait); err != nil {
		return
	}
	l.mu.Lock()
	if redial != l.redials || !l.wanted || l.state.Kind != orchd.HostLinkStateBackoff {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	// A failed redial lands in linkDown, which schedules the next one.
	if _, err := l.Connect(l.ctx); err != nil {
		l.links.logger.Debug("host.redial-failed", orchlog.Text("host", l.name), orchlog.Text("error", err.Error()))
	}
}

// HostLinks keeps every configured host's link in step with settings.hosts.
type HostLinks struct {
	ctx      context.Context
	thisHost hosts.Here
	// orchDir is this orchd's orch dir, which the ssh command is built for.
	orchDir types.OrchDir
	// store holds the host rows and the agents' rows.
	store *store.Store
	// settings reads the settings as they are now.
	settings func() types.GlobalSettings
	logger   types.Logger
	now      func() time.Time
	events   hostEventSink
	agents   hostAgentsSink
	// changed is called after the store records that a host's link opened or closed, so what orchd
	// holds of its agents is re-read.
	changed func(host string)
	// spawn starts the far process.
	spawn linkSpawner
	mu    sync.Mutex
	links map[string]*HostLink
}

// NewHostLinks makes the links of this orchd. ctx ends the background work of every link.
// The links read the hosts from settings as they are now, keep their rows in store, stamp them by now,
// and hand each host's events to events, its agents' rows to agents, and the name of a host whose link
// opened or closed to changed. The far process is started over ssh.
func NewHostLinks(ctx context.Context, thisHost hosts.Here, orchDir types.OrchDir, store *store.Store, settings func() types.GlobalSettings, logger types.Logger, now func() time.Time, events hostEventSink, agents hostAgentsSink, changed func(host string)) *HostLinks {
	return &HostLinks{ctx: ctx, thisHost: thisHost, orchDir: orchDir, store: store, settings: settings, logger: logger, now: now, events: events, agents: agents, changed: changed, spawn: sshSpawner(logger), links: map[string]*HostLink{}}
}

// Link returns the link for a configured host. It refuses a name settings does not give a host.
func (h *HostLinks) Link(name string) (*HostLink, error) {
	configured := h.settings().Hosts
	host, ok := configured[name]
	if !ok {
		names := slices.Sorted(maps.Keys(configured))
		if len(names) == 0 {
			return nil, fmt.Errorf("no host named %s in settings.hosts; none are configured", name)
		}
		return nil, fmt.Errorf("no host named %s in settings.hosts; configured: %s", name, strings.Join(names, ", "))
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	link := h.links[name]
	if link == nil {
		link = newHostLink(h.ctx, name, host, h)
		h.links[name] = link
	} else {
		link.retarget(host)
	}
	return link, nil
}

// Follow brings up the link to every configured host that runs an agent this orchd holds a row for
// and has not seen end, so its events reach this orchd from the moment it starts.
func (h *HostLinks) Follow(ctx context.Context) error {
	self, err := h.thisHost.Identity()
	if err != nil {
		return err
	}
	running, err := h.store.HostsRunningLiveAgents(ctx, self.Id)
	if err != nil {
		return err
	}
	runningSet := make(map[orchd.HostId]bool, len(running))
	for _, id := range running {
		runningSet[id] = true
	}
	for _, name := range slices.Sorted(maps.Keys(h.settings().Hosts)) {
		hostID, err := h.store.HostIDOfName(ctx, name)
		if err != nil {
			return err
		}
		if !hostID.Set || !runningSet[hostID.Value] {
			continue
		}
		link, err := h.Link(name)
		if err != nil {
			return err
		}
		go func(name string, link *HostLink) {
			if _, err := link.Connect(h.ctx); err != nil {
				h.logger.Warn("host.follow-failed", orchlog.Text("host", name), orchlog.Text("error", err.Error()))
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
	names := slices.Sorted(maps.Keys(h.settings().Hosts))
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
func (h *HostLinks) Reconcile(settings types.GlobalSettings) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for name, link := range h.links {
		host, ok := settings.Hosts[name]
		if !ok {
			link.Close()
			delete(h.links, name)
			continue
		}
		link.retarget(host)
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
