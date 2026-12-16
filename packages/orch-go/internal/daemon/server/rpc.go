// Package server serves the daemon's RPC lines on a unix socket, with a loopback TCP endpoint beside it or in its place.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	selfhandler "github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// tokenBytes is the entropy in the daemon bearer token.
const tokenBytes = 32

// socketHighWater is the queued byte count at which a socket write reports back-pressure, as node's default socket buffer does.
const socketHighWater = 16 * 1024

// readChunkBytes is the size of one read from a connection.
const readChunkBytes = 64 * 1024

// connectionState is what one connection holds: the identity it registered, the bridge it attached,
// the watch it runs, the host it speaks for, its screens and the HTTP exchange it carries.
type connectionState struct {
	mu       sync.Mutex
	bridge   *bridgeAttachment
	watch    *watchState
	peer     orchd.Optional[orchd.HostId]
	screens  types.ScreenConnection
	exchange *httpExchange
	closers  []func()
}

// bridgeAttachment is the bridge a connection holds for one agent.
type bridgeAttachment struct {
	key  string
	link types.AgentLink
}

// peerHost returns the host whose orchd holds the connection, absent for no peer.
func (state *connectionState) peerHost() orchd.Optional[orchd.HostId] {
	state.mu.Lock()
	defer state.mu.Unlock()
	return state.peer
}

// onClose registers a function to run when the connection closes.
func (state *connectionState) onClose(fn func()) {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.closers = append(state.closers, fn)
}

// cliStream is a CLI stream: its process on this machine, and the agent watching through it, when known.
type cliStream struct {
	pid     int64
	verb    orchd.StreamVerb
	watcher types.AgentId
}

// watchState is a connection's watch: the caller it watches for, and the push of each event it sees.
type watchState struct {
	caller orchd.Caller
	push   func(types.BufferedEvent)
}

// serverShared is what every connection on this server shares.
type serverShared struct {
	mu            sync.Mutex
	subscriptions map[*socketWriter]struct{}
	replayBuffer  *replayBuffer
	// peers holds every peer connection, with the host it speaks for.
	peers map[*socketWriter]orchd.HostId
	// streams holds every subscription a CLI stream holds.
	streams map[*socketWriter]cliStream
	watches map[*socketWriter]*watchState
	// connections holds every open connection, with the cleanup that detaches it.
	connections map[*socketWriter]func()
	monitor     func() types.OrchSettingsMonitor
	greeting    func() (types.HostGreeting, error)
}

// rpcServer is the RPC endpoint orchd serves; it implements types.rpcServer.
type rpcServer struct {
	ctx                 context.Context
	cancel              context.CancelFunc
	state               *DaemonState
	orchDir             types.OrchDir
	logger              types.Logger
	paths               types.EndpointPaths
	transport           string
	tcpEndpoint         string
	listeners           []net.Listener
	bus                 *eventBus
	unsubscribe         func()
	subscriberQueueSize func() int64
	shared              *serverShared
	// routing is the route table every connection's REST calls are matched against.
	routing envelopeRouting
}

// database is the store orchd holds now: a reset or rebuild replaces the connection under the handle.
func (s *rpcServer) database() *store.Store {
	return s.state.Store.Get()
}

// subscriberTarget is one subscribed connection, with the host it speaks for when it is a peer.
type subscriberTarget struct {
	w    *socketWriter
	peer orchd.Optional[orchd.HostId]
}

// pendingPushes is one await-pushes request until it settles.
type pendingPushes struct {
	mu        sync.Mutex
	setup     bool
	requested bool
	settled   bool
	timer     *time.Timer
	cleanups  []func()
	result    orchd.AwaitPushesResult
}

// queuedWrite is one chunk of a connection's output, and the work to run once its bytes have left.
type queuedWrite struct {
	data    string
	written func()
}

// socketWriter queues what one connection writes, so a subscriber's backlog can be measured and a slow reader dropped.
type socketWriter struct {
	conn      net.Conn
	logger    types.Logger
	mu        sync.Mutex
	cond      *sync.Cond
	queue     []queuedWrite
	queued    int64
	ended     bool
	destroyed bool
	blocked   bool
	drain     func()
}

// serverLink is the link a connection holds for one agent: each delivery is written down the connection.
type serverLink struct {
	takes   []types.BridgeAction
	push    func(orchd.BridgeDelivery)
	closeFn func()
}

// newSocketWriter starts the writer of one connection.
func newSocketWriter(conn net.Conn, logger types.Logger) *socketWriter {
	w := &socketWriter{conn: conn, logger: logger}
	w.cond = sync.NewCond(&w.mu)
	go w.run()
	return w
}

// run writes the queue in order until the connection is destroyed or ended and drained.
func (w *socketWriter) run() {
	for {
		item, ok := w.takeQueuedWrite()
		if !ok {
			return
		}
		_, err := w.conn.Write([]byte(item.data))
		if !w.completeQueuedWrite(item, err) {
			return
		}
	}
}

// takeQueuedWrite waits for the next queued write. It reports false once the connection is destroyed, or has ended and drained, and closes it then.
func (w *socketWriter) takeQueuedWrite() (queuedWrite, bool) {
	w.mu.Lock()
	for len(w.queue) == 0 && !w.ended && !w.destroyed {
		w.cond.Wait()
	}
	if w.destroyed {
		w.mu.Unlock()
		return queuedWrite{}, false
	}
	if len(w.queue) == 0 {
		w.destroyed = true
		w.mu.Unlock()
		w.closeConn()
		return queuedWrite{}, false
	}
	item := w.queue[0]
	w.queue = w.queue[1:]
	w.mu.Unlock()
	return item, true
}

// completeQueuedWrite records the outcome of a write, then runs its callback and any drain. It reports false, after closing the connection, when the write failed.
func (w *socketWriter) completeQueuedWrite(item queuedWrite, err error) bool {
	w.mu.Lock()
	w.queued -= int64(len(item.data))
	var drain func()
	if err == nil && w.blocked && len(w.queue) == 0 && w.queued == 0 {
		w.blocked = false
		drain = w.drain
	}
	if err != nil {
		w.destroyed = true
		w.queue = nil
		w.queued = 0
	}
	w.mu.Unlock()
	if err != nil {
		w.logger.Debug("rpc.write-failed", orchlog.Err(err))
		w.closeConn()
		return false
	}
	item.written()
	if drain != nil {
		drain()
	}
	return true
}

// ignoreWritten is the written callback of a write nothing waits on.
func ignoreWritten() {}

// Write queues data and reports whether the connection is below its back-pressure mark.
func (w *socketWriter) Write(data string) bool {
	return w.writeThen(data, ignoreWritten)
}

// writeThen queues data, and runs written once the connection has taken its bytes without error. It
// reports whether the connection is below its back-pressure mark, and queues nothing once it has ended.
func (w *socketWriter) writeThen(data string, written func()) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.destroyed || w.ended {
		return false
	}
	w.queue = append(w.queue, queuedWrite{data: data, written: written})
	w.queued += int64(len(data))
	w.cond.Signal()
	if w.queued >= socketHighWater {
		w.blocked = true
		return false
	}
	return true
}

// line queues one encoded line.
func (w *socketWriter) line(line wire.Line) {
	w.Write(wire.EncodeLine(line))
}

// End ends the connection once its queue is written.
func (w *socketWriter) End() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.destroyed {
		w.ended = true
	}
	w.cond.Signal()
}

// destroy drops the queue and closes the connection.
func (w *socketWriter) destroy() {
	w.mu.Lock()
	w.destroyed = true
	w.queue = nil
	w.queued = 0
	w.cond.Broadcast()
	w.mu.Unlock()
	w.closeConn()
}

// closeConn closes the connection. The writer has no caller to return to, so a failed close goes to its logger.
func (w *socketWriter) closeConn() {
	if err := w.conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		w.logger.Debug("rpc.close-failed", orchlog.Err(err))
	}
}

// Destroyed reports whether the connection is destroyed.
func (w *socketWriter) Destroyed() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.destroyed
}

// WritableEnded reports whether the connection was ended.
func (w *socketWriter) WritableEnded() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.ended
}

// OnDrain sets the handler that runs once the queue has drained after back-pressure.
func (w *socketWriter) OnDrain(handler func()) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.drain = handler
}

// Queued returns the bytes queued and not yet written.
func (w *socketWriter) Queued() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.queued
}

// Close closes the link: the connection it was attached on is closed.
func (l *serverLink) Close() {
	if l.closeFn != nil {
		l.closeFn()
	}
}

// Takes lists the actions the agent's bridge takes.
func (l *serverLink) Takes() []types.BridgeAction {
	return l.takes
}

// Push writes one delivery down the link.
func (l *serverLink) Push(delivery orchd.BridgeDelivery) {
	l.push(delivery)
}

// Abort returns the abort of the agent's current turn, or nil when the bridge cannot abort.
func (l *serverLink) Abort() func() {
	if !slices.Contains(l.takes, "abort") {
		return nil
	}
	return func() {
		id := util.RandomUUID()
		var message orchd.BridgeMessage
		if err := message.FromBridgeMessageAbort(orchd.BridgeMessageAbort{Action: orchd.BridgeMessageAbortActionAbort}); err != nil {
			return
		}
		l.push(orchd.BridgeDelivery{Id: id, Message: message})
	}
}

// Reset returns nil: the bridge cannot start a fresh conversation.
func (l *serverLink) Reset() func() error {
	return nil
}

// paramsOf decodes a request's params into the method's params type.
func paramsOf[T any](raw json.RawMessage) (T, error) {
	var params T
	if len(raw) == 0 {
		return params, nil
	}
	err := json.Unmarshal(raw, &params)
	return params, err
}

// callResponseOf turns one reply or error line into the response a one-reply call answers with.
func callResponseOf(line wire.Line) (callResponse, error) {
	switch value := line.(type) {
	case wire.ErrorLine:
		reply := orchd.ServerLineError(value)
		return callResponse{Kind: "error", Error: &reply.Error}, nil
	case wire.ReplyLine:
		reply := orchd.ReplyLine(value)
		return callResponse{Kind: "reply", Result: reply.Result}, nil
	case wire.EventLine:
		return callResponse{}, fmt.Errorf("unsupported reply line %T", line)
	case wire.DeliveryLine:
		return callResponse{}, fmt.Errorf("unsupported reply line %T", line)
	case wire.MonitorLine:
		return callResponse{}, fmt.Errorf("unsupported reply line %T", line)
	case wire.SnapshotRequiredLine:
		return callResponse{}, fmt.Errorf("unsupported reply line %T", line)
	case wire.ScreenLine:
		return callResponse{}, fmt.Errorf("unsupported reply line %T", line)
	}
	return callResponse{}, fmt.Errorf("unsupported reply line %T", line)
}

// answerResult writes the reply that carries a handler's result, once its bytes have left the connection when written is set.
func answerResult[R any](w *socketWriter, state *connectionState, id orchd.Optional[int64], result R, written func()) error {
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	answerWritten(w, state, wire.ReplyLine(orchd.ReplyLine{Kind: orchd.Reply, Id: id, Result: encoded}), written)
	return nil
}

// answer writes one reply or error line. An HTTP exchange that owes one answer gets the whole HTTP response, then its end.
func answer(w *socketWriter, state *connectionState, line orchd.ServerLineError) {
	answerWritten(w, state, wire.ErrorLine(line), ignoreWritten)
}

// answerWritten is answer, and runs written once the reply's bytes have left the connection. A reply
// whose HTTP answer could not be built is not written, so written does not run for it.
func answerWritten(w *socketWriter, state *connectionState, line wire.Line, written func()) {
	state.mu.Lock()
	exchange := state.exchange
	state.mu.Unlock()
	if exchange == nil || wire.IsStreamMethod(exchange.Call.Match.Method) {
		w.writeThen(wire.EncodeLine(line), written)
		return
	}
	response, err := callResponseOf(line)
	if err == nil {
		if text, callErr := callAnswer(response); callErr == nil {
			w.writeThen(text, written)
		}
	}
	w.End()
}

// logRpc logs one finished request through the same boundary as every other request.
func (s *rpcServer) logRpc(method string, id orchd.Optional[int64], transport string, startedAt time.Time, err error) {
	fields := []types.LogField{
		orchlog.Text("method", method),
		rpcIDField(id),
		orchlog.Text("transport", transport),
		orchlog.Bool("ok", err == nil),
		orchlog.Int("elapsedMs", time.Since(startedAt).Milliseconds()),
	}
	if err != nil {
		fields = append(fields, orchlog.Text("error", err.Error()))
	}
	s.logger.Trace("rpc", fields...)
}

// failRequest answers and logs a failed request through the same boundary as a successful one.
func (s *rpcServer) failRequest(w *socketWriter, state *connectionState, id orchd.Optional[int64], method string, err error, transport string, startedAt time.Time, written func()) {
	code := orchd.ErrorCode("HANDLER_ERROR")
	var rpcErr *client.RpcError
	if errors.As(err, &rpcErr) {
		code = rpcErr.Code
	}
	answerWritten(w, state, wire.ErrorLine(wire.ErrorResponse(id, code, err.Error())), written)
	s.logRpc(method, id, transport, startedAt, err)
}

// invoke calls the handler of a request's method and returns its result and error.
func (s *rpcServer) invoke(ctx context.Context, handlers types.RpcHandlers, request wire.Request, emit types.RpcEventEmitter, requestContext types.RpcRequestContext) (json.RawMessage, error) {
	handler := handlers[request.Method]
	if handler == nil {
		return nil, errors.New("handlers[method] is not a function")
	}
	return handler(ctx, request.Params, emit, requestContext)
}

// dispatchRequest runs a request's handler on its own goroutine, then answers it and runs afterReply.
func (s *rpcServer) dispatchRequest(w *socketWriter, state *connectionState, request wire.Request, handlers types.RpcHandlers, emit types.RpcEventEmitter, transport string, afterReply func()) {
	startedAt := time.Now()
	state.mu.Lock()
	requestContext := types.RpcRequestContext{Transport: transport, Peer: state.peer, Screens: state.screens, Once: request.Once}
	state.mu.Unlock()
	record := &afterReplyRecord{}
	go func() {
		result, err := s.invoke(withAfterReply(s.ctx, record), handlers, request, emit, requestContext)
		if err == nil {
			err = answerResult(w, state, request.ID, result, record.run)
		}
		if err != nil {
			s.failRequest(w, state, request.ID, request.Method, err, transport, startedAt, record.run)
		} else {
			s.logRpc(request.Method, request.ID, transport, startedAt, nil)
		}
		if afterReply != nil {
			afterReply()
		}
	}()
}

// peerHello binds a connection to the host whose orchd holds it. Only `orch host serve` on this host
// can send `peer-hello`: it holds this orchd's token, and it reads the origin from the forced command
// that host's key is pinned to, so a peer cannot claim to be another host.
func (s *rpcServer) peerHello(w *socketWriter, state *connectionState, request wire.Request, daemonToken string) {
	params, err := paramsOf[wire.PeerHelloParams](request.Params)
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "INVALID_PARAMS", err.Error()))
		return
	}
	if params.Token != daemonToken {
		answer(w, state, wire.ErrorResponse(request.ID, "IDENTITY_REQUIRED", "peer-hello requires this orchd's token"))
		return
	}
	origin := orchd.HostId(params.Origin)
	state.mu.Lock()
	state.peer = orchd.Some(origin)
	state.mu.Unlock()
	s.shared.mu.Lock()
	s.shared.peers[w] = origin
	s.shared.mu.Unlock()
	s.logger.Info("peer.linked", orchlog.Text("origin", string(origin)))
	greeting, err := s.shared.greeting()
	if err == nil {
		err = answerResult(w, state, request.ID, greeting, ignoreWritten)
	}
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "HANDLER_ERROR", err.Error()))
	}
}

// detachConnectionBridge drops the bridge a connection holds, if any.
func (s *rpcServer) detachConnectionBridge(state *connectionState) {
	if state.bridge == nil {
		return
	}
	s.detachLink(state.bridge.key, state.bridge.link)
	state.bridge = nil
}

// bridgeLink builds the link for one agent: its bridge takes what the agent's harness extension takes.
func (s *rpcServer) bridgeLink(key string, push func(orchd.BridgeDelivery), closeFn func()) (*serverLink, error) {
	canonical, err := links.NormalizeControlTarget(s.ctx, s.database(), s.state.Presence, key)
	if err != nil {
		return nil, err
	}
	agentID, err := shared.AgentIdFromRow(canonical)
	if err != nil {
		return nil, err
	}
	adapter, err := dispatch.ResolveTargetAdapter(s.ctx, s.database(), s.state.Presence, s.state.PackageRoot(), types.AgentId(agentID))
	if err != nil {
		return nil, err
	}
	takes := []types.BridgeAction{}
	if adapter != nil {
		role, err := s.database().AgentExtension(s.ctx, types.AgentId(agentID), *adapter)
		if err != nil {
			return nil, err
		}
		if role.Bridge != nil {
			takes = role.Bridge.Takes
		}
	}
	return &serverLink{takes: takes, push: push, closeFn: closeFn}, nil
}

// attachLink holds the link for a key on this orchd, and wakes the waiters on the agent's status.
func (s *rpcServer) attachLink(key string, link types.AgentLink) error {
	attached, err := s.state.Links.AttachLink(s.ctx, s.database(), s.state.Presence, key, link)
	if err != nil {
		return err
	}
	AgentStatusChanged(s.state, attached)
	return nil
}

// detachLink drops the link for a key this orchd holds, and wakes the waiters on the agent's status
// when a link was released.
func (s *rpcServer) detachLink(key string, link types.AgentLink) {
	if released := s.state.Links.DetachLink(s.ctx, s.database(), s.state.Presence, key, link); released != nil {
		AgentStatusChanged(s.state, *released)
	}
}

// attachRequest attaches a connection to an agent's bridge. It returns the notify to run after the
// request is answered, and whether the attach was refused. A refused attach is answered on its socket here.
func (s *rpcServer) attachRequest(w *socketWriter, state *connectionState, request wire.Request, transport string, onBridgeAttached func(string)) (func(), bool) {
	startedAt := time.Now()
	params, err := paramsOf[wire.AttachParams](request.Params)
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "INVALID_PARAMS", err.Error()))
		return nil, true
	}
	s.detachConnectionBridge(state)
	push := func(delivery orchd.BridgeDelivery) {
		w.line(wire.DeliveryLine(orchd.ServerLineDelivery{Kind: "delivery", Delivery: delivery}))
	}
	// A bridge for an agent this store does not know is refused on its own socket; it never ends the daemon.
	link, err := s.bridgeLink(params.Key, push, w.destroy)
	if err == nil {
		err = s.attachLink(params.Key, link)
	}
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "UNKNOWN_AGENT", err.Error()))
		s.logRpc(request.Method, request.ID, transport, startedAt, err)
		s.logger.Info("bridge.refused", orchlog.Text("key", params.Key), orchlog.Text("reason", err.Error()))
		return nil, true
	}
	s.logger.Info("bridge.attached", orchlog.Text("key", params.Key))
	state.bridge = &bridgeAttachment{key: params.Key, link: link}
	return func() {
		if onBridgeAttached != nil {
			onBridgeAttached(params.Key)
		}
	}, false
}

// monitorEntry is the monitor line an event renders for this watcher, or false when its scope or monitor
// states leave it out. Scope is resolved anew for every event, including replay: a caller can register or move while watching.
func (s *rpcServer) monitorEntry(caller orchd.Caller, buffered types.BufferedEvent) (orchd.MonitorEntry, bool) {
	callerSelf, err := selfhandler.CallerSelf(s.ctx, s.database(), s.state.Presence, struct {
		Caller orchd.Caller `json:"caller"`
	}{Caller: caller})
	if err != nil {
		s.logger.Warn("rpc.monitor-failed", orchlog.Text("error", err.Error()))
		return orchd.MonitorEntry{}, false
	}
	if !callerSelf.Id.Set || callerSelf.View == nil {
		return orchd.MonitorEntry{}, false
	}
	event, err := notify.ViewOf(buffered.Event)
	if err != nil {
		s.logger.Warn("rpc.monitor-failed", orchlog.Text("error", err.Error()))
		return orchd.MonitorEntry{}, false
	}
	monitorSettings := s.shared.monitor()
	resolved := policy.ResolveCallerScopeOf(policy.CallerScopeMine, struct {
		ID orchd.Optional[string] `json:"id"`
	}{ID: callerSelf.Id})
	scope := types.ResolvedCallerScope{Mine: resolved.Mine, Address: resolved.Address}
	if !notify.InWatcherScope(event, scope, callerSelf.Space) || !notify.OnMonitor(monitorSettings.On)(event) {
		return orchd.MonitorEntry{}, false
	}
	return orchd.MonitorEntry{Seq: buffered.Seq, Line: notify.RenderEventLine(event, event.Space.Value, int(monitorSettings.SummaryChars))}, true
}

// pushMonitor writes the monitor line of one event to a watching connection.
func (s *rpcServer) pushMonitor(w *socketWriter, caller orchd.Caller, buffered types.BufferedEvent) {
	if w.WritableEnded() {
		return
	}
	entry, ok := s.monitorEntry(caller, buffered)
	if !ok {
		return
	}
	w.line(wire.MonitorLine(orchd.WatchLineMonitor{Kind: "monitor", Seq: entry.Seq, Line: entry.Line}))
}

// startWatch makes watch the connection's watch and registers it with the server, so pushes reach it.
func (s *rpcServer) startWatch(w *socketWriter, state *connectionState, watch *watchState) {
	state.mu.Lock()
	state.watch = watch
	state.mu.Unlock()
	s.shared.mu.Lock()
	s.shared.watches[w] = watch
	s.shared.mu.Unlock()
}

// missedSince is the buffered events after place, from origin's view (absent for this host's own). ok
// is false when there is nothing to replay: the read failed and is logged, or place is older than
// the buffer and the connection has been told to take a snapshot.
func (s *rpcServer) missedSince(w *socketWriter, place orchd.EventLogPlace, origin orchd.Optional[orchd.HostId]) ([]types.BufferedEvent, bool) {
	missed, ok, err := s.shared.replayBuffer.resume(s.ctx, place, origin)
	if err != nil {
		s.logger.Warn("rpc.replay-failed", orchlog.Text("error", err.Error()))
		return nil, false
	}
	if !ok {
		w.line(wire.SnapshotRequiredLine(orchd.WatchLineSnapshotRequired{Kind: "snapshot-required"}))
		return nil, false
	}
	return missed, true
}

func (s *rpcServer) replayPlace(w *socketWriter, state *connectionState, request wire.Request) (orchd.EventLogPlace, bool) {
	place, err := s.shared.replayBuffer.place(s.ctx)
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "HANDLER_ERROR", err.Error()))
		return orchd.EventLogPlace{}, false
	}
	return place, true
}

// watchRequest starts a connection's watch, then replays the events it missed when it names a place.
func (s *rpcServer) watchRequest(w *socketWriter, state *connectionState, request wire.Request) {
	params, err := paramsOf[orchd.WatchRequest](request.Params)
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "INVALID_PARAMS", err.Error()))
		return
	}
	place, ok := s.replayPlace(w, state, request)
	if !ok {
		return
	}
	watch := &watchState{caller: params.Caller}
	watch.push = func(buffered types.BufferedEvent) {
		s.pushMonitor(w, params.Caller, buffered)
	}
	s.startWatch(w, state, watch)
	if err := answerResult(w, state, request.ID, orchd.WatchResult{Watching: true, Place: place}, ignoreWritten); err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "HANDLER_ERROR", err.Error()))
		return
	}
	if params.Place == nil || w.WritableEnded() {
		return
	}
	replay, ok := s.missedSince(w, *params.Place, orchd.Optional[orchd.HostId]{})
	if !ok {
		return
	}
	for _, buffered := range replay {
		watch.push(buffered)
	}
}

// afterReplyRecord is the work one request queued to run once its reply has been written.
type afterReplyRecord struct {
	mu   sync.Mutex
	work []func()
}

// afterReplyKey keys the afterReplyRecord of a request in the context its handler runs with.
type afterReplyKey struct{}

// withAfterReply returns parent carrying record, the work list of one request.
func withAfterReply(parent context.Context, record *afterReplyRecord) context.Context {
	return context.WithValue(parent, afterReplyKey{}, record)
}

// AfterReply runs work once the reply to the request ctx belongs to has been written to its socket.
// A ctx that belongs to no request runs nothing and reports false; otherwise it reports true.
func AfterReply(ctx context.Context, work func()) bool {
	switch record := ctx.Value(afterReplyKey{}).(type) {
	case *afterReplyRecord:
		record.add(work)
		return true
	}
	return false
}

// add queues work behind the reply.
func (r *afterReplyRecord) add(work func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.work = append(r.work, work)
}

// run is the callback of a written reply: it takes the queued work, empties the record, and runs each function outside the lock.
func (r *afterReplyRecord) run() {
	r.mu.Lock()
	work := r.work
	r.work = nil
	r.mu.Unlock()
	runAll(work)
}

// runAll runs each function in order.
func runAll(fns []func()) {
	for _, fn := range fns {
		fn()
	}
}

// appendMonitor adds a monitor entry to a request that has not settled, and reports whether it did.
func (p *pendingPushes) appendMonitor(entry orchd.MonitorEntry) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.settled {
		return false
	}
	p.result.Monitor = append(p.result.Monitor, entry)
	return true
}

// appendDelivery adds a delivery to a request that has not settled, and reports whether it did.
func (p *pendingPushes) appendDelivery(delivery orchd.BridgeDelivery) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.settled {
		return false
	}
	p.result.Deliveries = append(p.result.Deliveries, delivery)
	return true
}

// onSettle registers a cleanup that runs when the request settles; a cleanup registered after it settled runs now.
func (p *pendingPushes) onSettle(fn func()) {
	p.mu.Lock()
	if p.settled {
		p.mu.Unlock()
		fn()
		return
	}
	p.cleanups = append(p.cleanups, fn)
	p.mu.Unlock()
}

// runCleanups runs and clears the cleanups of a request that is refused before it settles.
func (p *pendingPushes) runCleanups() {
	p.mu.Lock()
	cleanups := p.cleanups
	p.cleanups = nil
	p.mu.Unlock()
	runAll(cleanups)
}

// wantSettle reports whether a settle may run now. During setup it waits until setup finishes.
func (p *pendingPushes) wantSettle() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.setup {
		p.requested = true
		return false
	}
	return true
}

// close marks the request settled, stops its timer and returns its cleanups and result. It reports false when already settled.
func (p *pendingPushes) close() ([]func(), orchd.AwaitPushesResult, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.settled {
		return nil, orchd.AwaitPushesResult{}, false
	}
	p.settled = true
	if p.timer != nil {
		p.timer.Stop()
	}
	cleanups := p.cleanups
	p.cleanups = nil
	return cleanups, p.result, true
}

// start ends the setup: the wait timer runs, and a settle that came during setup runs now.
func (p *pendingPushes) start(waitMs int64, settle func()) {
	p.mu.Lock()
	p.setup = false
	p.timer = time.AfterFunc(time.Duration(waitMs)*time.Millisecond, settle)
	requested := p.requested
	p.mu.Unlock()
	if requested {
		go settle()
	}
}

// awaitPushesRequest answers with what the connection's watch and attach collected, once the wait ends or a push arrives.
func (s *rpcServer) awaitPushesRequest(w *socketWriter, state *connectionState, request wire.Request, onBridgeAttached func(string)) {
	params, err := paramsOf[wire.AwaitPushesParams](request.Params)
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "INVALID_PARAMS", err.Error()))
		return
	}
	pending := &pendingPushes{
		setup:  true,
		result: orchd.AwaitPushesResult{Deliveries: []orchd.BridgeDelivery{}, Monitor: []orchd.MonitorEntry{}},
	}
	if params.Watch != nil {
		place, ok := s.replayPlace(w, state, request)
		if !ok {
			return
		}
		pending.result.Place = &place
	}
	settle, queueSettle := s.makePushSettlers(w, state, request, pending)
	if watch := params.Watch; watch != nil {
		s.watchAwaitedPushes(w, state, pending, watch, queueSettle)
	}
	if attach := params.Attach; attach != nil {
		if !s.attachAwaitedLink(w, state, request, pending, attach.Key, queueSettle, onBridgeAttached) {
			return
		}
	}
	pending.start(params.WaitMs, settle)
	state.onClose(func() {
		if cleanups, _, ok := pending.close(); ok {
			runAll(cleanups)
		}
	})
}

// makePushSettlers returns the settle that answers an await-pushes request, and the queue of a settle that a push asks for.
func (s *rpcServer) makePushSettlers(w *socketWriter, state *connectionState, request wire.Request, pending *pendingPushes) (func(), func()) {
	settle := func() {
		cleanups, result, ok := pending.close()
		if !ok {
			return
		}
		runAll(cleanups)
		if err := answerResult(w, state, request.ID, result, ignoreWritten); err != nil {
			answer(w, state, wire.ErrorResponse(request.ID, "HANDLER_ERROR", err.Error()))
		}
	}
	queueSettle := func() {
		if pending.wantSettle() {
			go settle()
		}
	}
	return settle, queueSettle
}

// watchAwaitedPushes starts the watch of an await-pushes request, so each monitor entry it sees lands in the pending result.
func (s *rpcServer) watchAwaitedPushes(w *socketWriter, state *connectionState, pending *pendingPushes, watch *orchd.WatchRequest, queueSettle func()) {
	watcher := &watchState{caller: watch.Caller}
	watcher.push = func(buffered types.BufferedEvent) {
		entry, ok := s.monitorEntry(watch.Caller, buffered)
		if ok && pending.appendMonitor(entry) {
			queueSettle()
		}
	}
	s.startWatch(w, state, watcher)
	pending.onSettle(func() {
		s.shared.mu.Lock()
		delete(s.shared.watches, w)
		s.shared.mu.Unlock()
		state.mu.Lock()
		if state.watch == watcher {
			state.watch = nil
		}
		state.mu.Unlock()
	})
	if watch.Place != nil {
		if replay, ok, err := s.shared.replayBuffer.resume(s.ctx, *watch.Place, orchd.Optional[orchd.HostId]{}); err != nil {
			s.logger.Warn("rpc.replay-failed", orchlog.Text("error", err.Error()))
		} else if ok {
			for _, buffered := range replay {
				watcher.push(buffered)
			}
		}
	}
}

// attachAwaitedLink attaches the agent link an await-pushes request awaits. It reports false once it has answered the refusal.
func (s *rpcServer) attachAwaitedLink(w *socketWriter, state *connectionState, request wire.Request, pending *pendingPushes, key string, queueSettle func(), onBridgeAttached func(string)) bool {
	link, linkErr := s.bridgeLink(key, func(delivery orchd.BridgeDelivery) {
		if pending.appendDelivery(delivery) {
			queueSettle()
		}
	}, w.destroy)
	if linkErr == nil {
		pending.onSettle(func() { s.detachLink(key, link) })
		linkErr = s.attachLink(key, link)
	}
	if linkErr != nil {
		pending.runCleanups()
		answer(w, state, wire.ErrorResponse(request.ID, "UNKNOWN_AGENT", linkErr.Error()))
		s.logger.Info("bridge.refused", orchlog.Text("key", key), orchlog.Text("reason", linkErr.Error()))
		return false
	}
	if onBridgeAttached != nil {
		onBridgeAttached(key)
	}
	return true
}

// replaySubscription sends the events a subscriber missed since the place it holds.
func (s *rpcServer) replaySubscription(w *socketWriter, state *connectionState, params wire.SubscribeEventsParams) {
	if params.Place == nil {
		return
	}
	missed, ok := s.missedSince(w, *params.Place, state.peerHost())
	if !ok {
		return
	}
	for _, buffered := range missed {
		seq := buffered.Seq
		w.line(wire.EventLine(orchd.EventLine{Kind: orchd.Event, Seq: orchd.Some(seq), Event: buffered.Event}))
	}
}

// armedMonitor returns the live `orch monitor` this watcher already holds, if any.
func (s *rpcServer) armedMonitor(watcher types.AgentId) (cliStream, bool) {
	s.shared.mu.Lock()
	defer s.shared.mu.Unlock()
	for _, stream := range s.shared.streams {
		if stream.verb == "monitor" && stream.watcher == watcher && util.PIDAlive(int(stream.pid)) {
			return stream, true
		}
	}
	return cliStream{}, false
}

// subscribeRequest subscribes a connection to events. A caller holds one `orch monitor`: a second one is refused.
// It reports whether the request goes on to its handler.
func (s *rpcServer) subscribeRequest(w *socketWriter, state *connectionState, request wire.Request) bool {
	params, err := paramsOf[wire.SubscribeEventsParams](request.Params)
	if err != nil {
		answer(w, state, wire.ErrorResponse(request.ID, "INVALID_PARAMS", err.Error()))
		return false
	}
	var watcher types.AgentId
	if params.Caller != nil {
		selfIdentity, err := selfid.SelfIdentityOf(s.ctx, s.database(), *params.Caller)
		if err != nil {
			answer(w, state, wire.ErrorResponse(request.ID, "HANDLER_ERROR", err.Error()))
			return false
		}
		if selfIdentity != nil {
			watcher = selfIdentity.ID
		}
	}
	if params.Verb != "" && params.Verb == "monitor" && watcher != "" {
		if armed, ok := s.armedMonitor(watcher); ok {
			answer(w, state, wire.ErrorResponse(request.ID, "MONITOR_ARMED", fmt.Sprintf("orch monitor: already armed for you (pid %d); its events reach you there.", armed.pid)))
			return false
		}
	}
	s.replaySubscription(w, state, params)
	s.shared.mu.Lock()
	s.shared.subscriptions[w] = struct{}{}
	if params.Stream.Set {
		s.shared.streams[w] = cliStream{pid: params.Stream.Value, verb: params.Verb, watcher: watcher}
	}
	s.shared.mu.Unlock()
	return true
}

// identityRequest registers a session or claims an identity on its own goroutine, then answers it.
func (s *rpcServer) identityRequest(w *socketWriter, state *connectionState, request wire.Request, transport string, daemonToken string) {
	startedAt := time.Now()
	go func() {
		err := s.answerIdentity(w, state, request, daemonToken)
		if err != nil {
			s.failRequest(w, state, request.ID, request.Method, err, transport, startedAt, ignoreWritten)
			return
		}
		s.logRpc(request.Method, request.ID, transport, startedAt, nil)
	}()
}

// answerIdentity does the register-session or claim-identity work of a request and answers it. A
// registered session is the identity its connection keeps; a claim keeps none.
func (s *rpcServer) answerIdentity(w *socketWriter, state *connectionState, request wire.Request, daemonToken string) error {
	if request.Method == "register-session" {
		params, err := paramsOf[wire.RegisterSessionParams](request.Params)
		if err != nil {
			return err
		}
		registered, err := registerSession(s.ctx, s.state, params, daemonToken, s.logger)
		if err != nil {
			return err
		}
		state.mu.Lock()
		state.mu.Unlock()
		return answerResult(w, state, request.ID, registered, ignoreWritten)
	}
	params, err := paramsOf[wire.ClaimIdentityParams](request.Params)
	if err != nil {
		return err
	}
	claimed, err := claimIdentity(s.ctx, s.state, params, daemonToken)
	if err != nil {
		return err
	}
	return answerResult(w, state, request.ID, claimed, ignoreWritten)
}

// handleLine handles one request line from a connection: the connection-level methods here, the rest through their handlers.
func (s *rpcServer) handleLine(w *socketWriter, state *connectionState, line string, handlers types.RpcHandlers, transport string, daemonToken string, onBridgeAttached func(string)) {
	request, refusal := wire.ParseRequest(line, wire.Protocol())
	if refusal != nil {
		answer(w, state, *refusal)
		return
	}
	switch request.Method {
	case "peer-hello":
		s.peerHello(w, state, request, daemonToken)
		return
	case "register-session", "claim-identity":
		s.identityRequest(w, state, request, transport, daemonToken)
		return
	case "watch":
		s.watchRequest(w, state, request)
		return
	case "await-pushes":
		s.awaitPushesRequest(w, state, request, onBridgeAttached)
		return
	}
	if request.Method == "subscribe-events" && !s.subscribeRequest(w, state, request) {
		return
	}
	var afterReply func()
	if request.Method == "attach" {
		var refused bool
		afterReply, refused = s.attachRequest(w, state, request, transport, onBridgeAttached)
		if refused {
			return
		}
	}
	emit := func(event types.NotifyEvent) {
		w.line(wire.EventLine(orchd.EventLine{Kind: orchd.Event, Event: event}))
	}
	s.dispatchRequest(w, state, request, handlers, emit, transport, afterReply)
}

// readConnection reads a connection until it fails or closes, handing each chunk to reader.
func readConnection(conn net.Conn, reader func([]byte) error) error {
	buffer := make([]byte, readChunkBytes)
	for {
		n, err := conn.Read(buffer)
		if n > 0 {
			if readErr := reader(append([]byte(nil), buffer[:n]...)); readErr != nil {
				return readErr
			}
		}
		if err != nil {
			return nil
		}
	}
}

// attachConnection wires one connection to the server. It returns the detach that undoes it and the begin that starts reading.
func (s *rpcServer) attachConnection(w *socketWriter, conn net.Conn, handlers types.RpcHandlers, transport string, daemonToken string, onBridgeAttached func(string)) (func(), func()) {
	state := &connectionState{screens: screenConnection(w)}
	var once sync.Once
	detach := func() {
		once.Do(func() {
			s.shared.mu.Lock()
			delete(s.shared.subscriptions, w)
			delete(s.shared.streams, w)
			delete(s.shared.watches, w)
			delete(s.shared.peers, w)
			delete(s.shared.connections, w)
			s.shared.mu.Unlock()
			s.detachConnectionBridge(state)
			state.mu.Lock()
			closers := state.closers
			state.closers = nil
			state.mu.Unlock()
			runAll(closers)
			state.screens.CloseAll()
		})
	}
	var token orchd.Optional[string]
	if transport == "tcp" {
		token = orchd.Some(daemonToken)
	}
	reader := EnvelopeReader(w, envelopeOptions{
		Token:   token,
		Routing: s.routing,
		OnExchange: func(exchange httpExchange) {
			state.mu.Lock()
			state.exchange = &exchange
			state.mu.Unlock()
		},
		OnLine: func(line string) {
			s.handleLine(w, state, strings.TrimSuffix(line, "\r"), handlers, transport, daemonToken, onBridgeAttached)
		},
	})
	begin := func() {
		go func() {
			if err := readConnection(conn, reader); err != nil {
				s.logger.Error("rpc.envelope-failed", orchlog.Text("error", err.Error()))
			}
			detach()
			w.destroy()
		}()
	}
	return detach, begin
}

// accept takes one new connection: it is registered before it starts reading, so its detach cannot run first.
func (s *rpcServer) accept(conn net.Conn, transport string, handlers types.RpcHandlers, daemonToken string, onBridgeAttached func(string)) {
	w := newSocketWriter(conn, s.logger)
	detach, begin := s.attachConnection(w, conn, handlers, transport, daemonToken, onBridgeAttached)
	s.shared.mu.Lock()
	s.shared.connections[w] = detach
	s.shared.mu.Unlock()
	begin()
}

// publish sends one event to every watch and to every subscriber it belongs to.
func (s *rpcServer) publish(raw json.RawMessage, subscriberQueueBytes func() int64) {
	var event types.NotifyEvent
	if json.Unmarshal(raw, &event) != nil {
		return
	}
	buffered, err := s.shared.replayBuffer.Push(s.ctx, event)
	if err != nil {
		s.logger.Warn("rpc.publish-failed", orchlog.Text("error", err.Error()))
		return
	}
	watches, targets := s.snapshotPushAudience()
	for _, watch := range watches {
		watch.push(buffered)
	}
	seq := buffered.Seq
	encoded := wire.EncodeLine(wire.EventLine(orchd.EventLine{Kind: orchd.Event, Seq: orchd.Some(seq), Event: buffered.Event}))
	s.deliverPublishedEvent(targets, event, encoded, readSubscriberLimit(subscriberQueueBytes))
}

// snapshotPushAudience copies the watches and the subscribed connections, with the host each peer speaks for.
func (s *rpcServer) snapshotPushAudience() ([]*watchState, []subscriberTarget) {
	s.shared.mu.Lock()
	defer s.shared.mu.Unlock()
	watches := make([]*watchState, 0, len(s.shared.watches))
	for _, watch := range s.shared.watches {
		watches = append(watches, watch)
	}
	targets := make([]subscriberTarget, 0, len(s.shared.subscriptions))
	for w := range s.shared.subscriptions {
		target := subscriberTarget{w: w}
		if peer, ok := s.shared.peers[w]; ok {
			target.peer = orchd.Some(peer)
		}
		targets = append(targets, target)
	}
	return watches, targets
}

// readSubscriberLimit returns the subscriber queue limit in bytes, or nil when none is set.
func readSubscriberLimit(subscriberQueueBytes func() int64) *int64 {
	if subscriberQueueBytes == nil {
		return nil
	}
	limit := subscriberQueueBytes()
	return &limit
}

// deliverPublishedEvent writes the encoded event to each target it belongs to, and drops a subscriber that has fallen too far behind.
func (s *rpcServer) deliverPublishedEvent(targets []subscriberTarget, event types.NotifyEvent, encoded string, limitBytes *int64) {
	var origin *orchd.HostId
	originKnown := false
	for _, target := range targets {
		if target.peer.Set {
			if !originKnown {
				originKnown = true
				origin = s.originHost(event)
			}
			if origin == nil || *origin != target.peer.Value {
				continue
			}
		}
		queued := target.w.Queued()
		if subscriberBehind(queued, limitBytes) {
			// It resumes from the last event it took when it connects again; orchd keeps no backlog for it.
			s.logger.Warn("rpc.subscriber-dropped", orchlog.Int("queuedBytes", int64(queued)), orchlog.IntOrNull("limitBytes", limitBytes), peerField(target.peer))
			s.shared.mu.Lock()
			delete(s.shared.subscriptions, target.w)
			s.shared.mu.Unlock()
			target.w.destroy()
			continue
		}
		target.w.Write(encoded)
	}
}

// originHost returns the host that asked for the agent an event is about, or nil when none is known.
func (s *rpcServer) originHost(event types.NotifyEvent) *orchd.HostId {
	head, err := headOf(event)
	if err != nil {
		return nil
	}
	origin, err := s.database().OriginOf(s.ctx, types.AgentId(head.Key))
	if err != nil || origin == nil {
		return nil
	}
	askedBy := origin.AskedBy
	return &askedBy
}

// subscriberBehind reports whether a subscriber has fallen further behind than orchd queues for one.
func subscriberBehind(queuedBytes int64, limitBytes *int64) bool {
	return limitBytes != nil && queuedBytes > *limitBytes
}

// StartRpcServer starts the local RPC endpoint, preferring a unix socket and falling back to loopback TCP.
func StartRpcServer(ctx context.Context, state *DaemonState, handlers types.RpcHandlers, options types.RpcServerOptions) (*rpcServer, error) {
	orchDir := state.Directory
	if err := util.EnsurePrivateDir(string(orchDir), units.PrivateDirMode); err != nil {
		return nil, err
	}
	paths := client.EndpointPaths(os.Getenv, runtime.GOOS, os.TempDir(), os.Getenv("HOME"), orchDir)
	routing, err := envelopeRoutingOf(orchd.Routes)
	if err != nil {
		return nil, err
	}
	serverCtx, cancel := context.WithCancel(ctx)
	s := &rpcServer{
		routing:             routing,
		ctx:                 serverCtx,
		cancel:              cancel,
		state:               state,
		orchDir:             orchDir,
		logger:              options.Logger,
		paths:               paths,
		subscriberQueueSize: options.SubscriberQueueBytes,
		shared: &serverShared{
			subscriptions: make(map[*socketWriter]struct{}),
			replayBuffer:  newReplayBuffer(state.Store.Get(), state.Boot.CodeHash, state.Clock),
			peers:         make(map[*socketWriter]orchd.HostId),
			streams:       make(map[*socketWriter]cliStream),
			watches:       make(map[*socketWriter]*watchState),
			connections:   make(map[*socketWriter]func()),
			monitor:       monitorOf(state, options),
			greeting:      greetingOf(options),
		},
	}
	s.bus = createEventBus()
	s.unsubscribe = s.bus.On(func(raw json.RawMessage) {
		s.publish(raw, s.subscriberQueueSize)
	})
	started := false
	defer func() {
		if !started {
			s.unsubscribe()
			cancel()
		}
	}()
	daemonToken, err := writeDaemonToken(paths.Token)
	if err != nil {
		return nil, err
	}
	acceptFor := func(transport string) func(net.Conn) {
		return func(conn net.Conn) {
			s.accept(conn, transport, handlers, daemonToken, options.OnBridgeAttached)
		}
	}
	unixListener, err := bindUnix(paths, reclaimableSocket(orchDir, options))
	if err != nil {
		return nil, err
	}
	if unixListener != nil {
		serve(unixListener, acceptFor("unix"))
		s.listeners = append(s.listeners, unixListener)
		s.transport = "unix"
		if tcpListener := startTcpServer(acceptFor("tcp"), options, paths); tcpListener != nil {
			s.listeners = append(s.listeners, tcpListener)
			s.tcpEndpoint = tcpEndpointOf(tcpListener)
		}
	} else {
		port := int64(0)
		if options.TcpPort.Set {
			port = options.TcpPort.Value
		}
		tcpListener, err := bindTcp(port, paths)
		if err != nil {
			return nil, err
		}
		serve(tcpListener, acceptFor("tcp"))
		s.listeners = append(s.listeners, tcpListener)
		s.transport = "tcp"
		s.tcpEndpoint = tcpEndpointOf(tcpListener)
	}
	started = true
	return s, nil
}

// Close ends every connection, stops listening, and removes the endpoint files.
func (s *rpcServer) Close() error {
	s.shared.mu.Lock()
	cleanups := make([]func(), 0, len(s.shared.connections))
	sockets := make([]*socketWriter, 0, len(s.shared.connections))
	for w, cleanup := range s.shared.connections {
		cleanups = append(cleanups, cleanup)
		sockets = append(sockets, w)
	}
	s.shared.mu.Unlock()
	runAll(cleanups)
	for _, w := range sockets {
		w.destroy()
	}
	var closeErr error
	for _, listener := range s.listeners {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			closeErr = errors.Join(closeErr, fmt.Errorf("close rpc listener: %w", err))
		}
	}
	for _, path := range []string{s.paths.Socket, s.paths.Port, s.paths.Token} {
		closeErr = errors.Join(closeErr, removeEndpointFile(path))
	}
	s.unsubscribe()
	s.cancel()
	s.shared.mu.Lock()
	clear(s.shared.subscriptions)
	clear(s.shared.peers)
	clear(s.shared.streams)
	clear(s.shared.watches)
	s.shared.mu.Unlock()
	return closeErr
}

// removeEndpointFile removes one endpoint file. A file that is already gone is the state removal wants.
func removeEndpointFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove endpoint file: %w", err)
	}
	return nil
}

// Emit publishes one event to the bus.
func (s *rpcServer) Emit(event types.NotifyEvent) {
	encoded, err := json.Marshal(event)
	if err != nil {
		return
	}
	s.bus.Emit(encoded)
}

// SubscriberCount counts the connections subscribed to events.
func (s *rpcServer) SubscriberCount() int64 {
	s.shared.mu.Lock()
	defer s.shared.mu.Unlock()
	return int64(len(s.shared.subscriptions))
}

// StreamPids lists the distinct processes of the CLI streams subscribed now.
func (s *rpcServer) StreamPids() []int64 {
	s.shared.mu.Lock()
	defer s.shared.mu.Unlock()
	seen := make(map[int64]bool)
	pids := []int64{}
	for _, stream := range s.shared.streams {
		if !seen[stream.pid] {
			seen[stream.pid] = true
			pids = append(pids, stream.pid)
		}
	}
	return pids
}

// Watching reports whether an agent is watching events: through a CLI stream, or through a watch.
func (s *rpcServer) Watching(agentID types.AgentId) bool {
	s.shared.mu.Lock()
	for _, stream := range s.shared.streams {
		if stream.watcher == agentID {
			s.shared.mu.Unlock()
			return true
		}
	}
	watches := make([]*watchState, 0, len(s.shared.watches))
	for _, watch := range s.shared.watches {
		watches = append(watches, watch)
	}
	s.shared.mu.Unlock()
	for _, watch := range watches {
		callerSelf, err := selfhandler.CallerSelf(s.ctx, s.database(), s.state.Presence, struct {
			Caller orchd.Caller `json:"caller"`
		}{Caller: watch.caller})
		if err == nil && callerSelf.Id.Set && callerSelf.Id.Value == string(agentID) {
			return true
		}
	}
	return false
}

// AttachedBridgeCount counts the bridges this orchd holds.
func (s *rpcServer) AttachedBridgeCount() int64 {
	return int64(len(s.state.Links.AttachedBridgeKeys()))
}

// Transport names the endpoint the server listens on: unix or tcp.
func (s *rpcServer) Transport() string {
	return s.transport
}

// SocketPath is the unix socket path of the endpoint.
func (s *rpcServer) SocketPath() string {
	return s.paths.Socket
}

// PortFile is the file that holds the loopback port.
func (s *rpcServer) PortFile() string {
	return s.paths.Port
}

// TcpEndpoint is the loopback TCP endpoint, or "" when the server has none.
func (s *rpcServer) TcpEndpoint() string {
	return s.tcpEndpoint
}

// monitorOf reads the monitor filters for each watched event: the option's, else the settings defaults.
func monitorOf(state *DaemonState, options types.RpcServerOptions) func() types.OrchSettingsMonitor {
	if options.Monitor != nil {
		return options.Monitor
	}
	return func() types.OrchSettingsMonitor {
		return types.OrchSettingsMonitor(state.Registry.Defaults().Monitor)
	}
}

// greetingOf reads the greeting this host answers a peer's peer-hello with: the option's, else this host's own.
func greetingOf(options types.RpcServerOptions) func() (types.HostGreeting, error) {
	if options.Greeting == nil {
		return hosts.HostGreeting
	}
	return func() (types.HostGreeting, error) {
		return options.Greeting(), nil
	}
}

// reclaimableSocket says which bind refusals this process may clear: the address is taken and the lock on it
// is ours, so the path is a corpse of our own previous instance. A caller that sets HoldsDaemonLock holds the lock;
// otherwise the lock decides.
func reclaimableSocket(orchDir types.OrchDir, options types.RpcServerOptions) func(error) bool {
	return func(err error) bool {
		if !errors.Is(err, syscall.EADDRINUSE) {
			return false
		}
		if options.HoldsDaemonLock {
			return true
		}
		lock := client.ReadDaemonLock(orchDir)
		return lock != nil && lock.Pid == int64(os.Getpid())
	}
}

// bindUnix claims the unix endpoint: bind it, mark the path so a client can find it, and drop the port file a
// previous TCP fallback left behind. A nil listener with no error means the path is not ours to take and the caller
// falls back to loopback TCP. An error is a bound socket that could not be marked or cleared, and it is closed.
// The whole claim lives here because it is made twice, once outright and once after clearing a stale path.
func bindUnix(paths types.EndpointPaths, reclaimable func(error) bool) (net.Listener, error) {
	listener, err := net.Listen("unix", paths.Socket)
	if err != nil && reclaimable(err) {
		// Our own corpse: clear the path and take the address back. A live endpoint or an unremovable path still requires the TCP fallback.
		if removeErr := os.Remove(paths.Socket); removeErr != nil {
			return nil, nil
		}
		listener, err = net.Listen("unix", paths.Socket)
	}
	if err != nil {
		return nil, nil
	}
	if err := errors.Join(markSocketBound(paths.Socket), removeEndpointFile(paths.Port)); err != nil {
		return nil, errors.Join(err, listener.Close())
	}
	return listener, nil
}

// markSocketBound marks the socket path on disk after binding. A POSIX bind creates that entry itself; a Windows
// named pipe never does, so a client probing the path would call a live daemon absent.
func markSocketBound(socketPath string) error {
	if host.HostOsCurrent() != types.HostOsWindows {
		return nil
	}
	if err := os.WriteFile(socketPath, nil, units.PrivateFileMode); err != nil {
		return fmt.Errorf("mark socket bound: %w", err)
	}
	return nil
}

// companionTcpPort is the loopback port bound beside the unix socket: the configured one, else an ephemeral one on
// Windows, where a client cannot stat an AF_UNIX socket path and needs the port file as its fallback dial to a live daemon.
func companionTcpPort(options types.RpcServerOptions) (int64, bool) {
	if options.TcpPort.Set {
		return options.TcpPort.Value, true
	}
	if host.HostOsCurrent() == types.HostOsWindows {
		return 0, true
	}
	return 0, false
}

// startTcpServer binds the companion TCP endpoint beside the unix socket. A failure goes to OnTcpError and the server runs without it.
func startTcpServer(accept func(net.Conn), options types.RpcServerOptions, paths types.EndpointPaths) net.Listener {
	port, ok := companionTcpPort(options)
	if !ok {
		return nil
	}
	listener, err := bindTcp(port, paths)
	if err != nil {
		if options.OnTcpError != nil {
			options.OnTcpError(err, port)
		}
		return nil
	}
	serve(listener, accept)
	return listener
}

// bindTcp binds a loopback TCP listener on the port and writes the port the OS assigned to the port file.
func bindTcp(port int64, paths types.EndpointPaths) (net.Listener, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(orchd.NetworkLoopbackHost, strconv.FormatInt(port, 10)))
	if err != nil {
		return nil, err
	}
	boundPort, err := boundTcpPort(listener)
	if err == nil {
		err = writePortFile(paths.Port, boundPort)
	}
	if err != nil {
		return nil, errors.Join(err, listener.Close())
	}
	return listener, nil
}

// serve accepts connections on a listener until it closes, handing each one to accept.
func serve(listener net.Listener, accept func(net.Conn)) {
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			accept(conn)
		}
	}()
}

// writeDaemonToken mints this daemon instance's credential and writes it private. The mode is applied again
// because a write does not change the mode of a file it truncates.
func writeDaemonToken(path string) (string, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	if err := os.WriteFile(path, []byte(token+"\n"), units.PrivateFileMode); err != nil {
		return "", err
	}
	if err := os.Chmod(path, units.PrivateFileMode); err != nil {
		return "", err
	}
	return token, nil
}

// boundTcpPort returns the port a TCP listener was assigned, failing instead of guessing.
func boundTcpPort(listener net.Listener) (int64, error) {
	addr, err := netip.ParseAddrPort(listener.Addr().String())
	if err != nil {
		return 0, fmt.Errorf("TCP listener did not report an address: %w", err)
	}
	return int64(addr.Port()), nil
}

// tcpEndpoint is the TCP endpoint orchd reports for a bound loopback port.
func tcpEndpoint(port int64) string {
	return "tcp://" + orchd.NetworkLoopbackHost + ":" + strconv.FormatInt(port, 10)
}

// tcpEndpointOf is the TCP endpoint of a bound listener, or "" when it has none.
func tcpEndpointOf(listener net.Listener) string {
	if listener == nil {
		return ""
	}
	port, err := boundTcpPort(listener)
	if err != nil {
		return ""
	}
	return tcpEndpoint(port)
}

// writePortFile writes the port file clients read to dial the loopback port.
func writePortFile(file string, port int64) error {
	return os.WriteFile(file, []byte(strconv.FormatInt(port, 10)+"\n"), units.PrivateFileMode)
}

// rpcIDField is the request id as a log field: null for a request that carries none.
func rpcIDField(id orchd.Optional[int64]) types.LogField {
	if !id.Set {
		return orchlog.Null("id")
	}
	return orchlog.Int("id", id.Value)
}

// peerField is the peer host as a log field: null for a connection that is not a peer.
func peerField(peer orchd.Optional[orchd.HostId]) types.LogField {
	if !peer.Set {
		return orchlog.Null("peer")
	}
	return orchlog.Text("peer", string(peer.Value))
}
