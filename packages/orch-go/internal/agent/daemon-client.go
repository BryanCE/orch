package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type bridgeAnswer struct {
	result  json.RawMessage
	refused orchd.Optional[orchd.ErrorCode]
}

type pendingBridgeRequest struct {
	result chan bridgeAnswer
}

// daemonLink is the running agent's connection to orchd. It knows no plexer and no store.
type daemonLink struct {
	mu           sync.Mutex
	getenv       func(string) string
	environ      func() []string
	orchDir      types.OrchDir
	settings     types.SettingsManager
	acked        map[string]struct{}
	pending      map[int64]pendingBridgeRequest
	nextID       int64
	link         client.JsonLineLink
	attachWanted bool
	attachedKey  orchd.Optional[string]
	unknownKey   func()
	onDelivery   func(orchd.BridgeDelivery)
	attached     bool
	launchClaim  *json.RawMessage
	closed       bool
	retrying     bool
	lines        chan wire.Line
	closeCh      chan struct{}
	cancel       context.CancelFunc
	attachCtx    context.Context
	endpoints    func() []client.Endpoint
	openLink     func(context.Context, client.Endpoint, client.LineHandlers) (client.JsonLineLink, error)
	waitRetry    func(context.Context, int64) error
	logger       types.Logger
}

// CreateDaemonLink creates the agent's link to orchd.
func CreateDaemonLink(orchDir types.OrchDir, settings types.SettingsManager, logger types.Logger, getenv func(string) string, environ func() []string) *daemonLink {
	return &daemonLink{
		orchDir:  orchDir,
		getenv:   getenv,
		environ:  environ,
		settings: settings,
		logger:   logger,
		acked:    make(map[string]struct{}),
		pending:  make(map[int64]pendingBridgeRequest),
		nextID:   1,
		lines:    make(chan wire.Line),
		closeCh:  make(chan struct{}),
	}
}

// IsAcked reports whether the message id has already been acknowledged.
func (d *daemonLink) IsAcked(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, ok := d.acked[id]
	return ok
}

// MarkAcked marks a message id as acknowledged.
func (d *daemonLink) MarkAcked(id string) {
	d.mu.Lock()
	d.acked[id] = struct{}{}
	d.mu.Unlock()
}

// Ask sends one request and returns nil when orchd does not answer.
func (d *daemonLink) Ask(ctx context.Context, method types.RpcMethod, params json.RawMessage) (json.RawMessage, error) {
	settings, err := d.settings.Current()
	if err != nil {
		return nil, err
	}
	result, err := client.RelayOnce(ctx, d.orchDir, method, params, settings.Daemon.RequestTimeoutMS)
	if errors.Is(err, client.ErrNoAnswer) {
		return nil, nil
	}
	return result, err
}

// Identify identifies the harness session to orchd.
func (d *daemonLink) Identify(ctx context.Context, harness string, sessionToken orchd.Optional[string]) (orchd.Optional[string], error) {
	token := orchd.NonEmpty(sessionToken.Value)
	credential, err := launch.LaunchCredentialValue(d.getenv)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	session := &client.HarnessSession{Harness: harness, SessionToken: token, Pid: os.Getpid()}
	if !credential.Set {
		return d.registerHarnessSession(ctx, session)
	}
	if token.Set {
		if err := d.stageLaunchClaim(ctx, session, credential, token); err != nil {
			return orchd.Optional[string]{}, err
		}
	}
	return credential, nil
}

// registerHarnessSession asks orchd to register the session and returns the id it assigns.
func (d *daemonLink) registerHarnessSession(ctx context.Context, session *client.HarnessSession) (orchd.Optional[string], error) {
	claim, err := client.SessionClaim(ctx, d.getenv, d.environ, d.orchDir, "", session)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	params, err := json.Marshal(claim)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	result, err := d.Ask(ctx, types.RpcMethod("register-session"), params)
	if err != nil || len(result) == 0 {
		return orchd.Optional[string]{}, err
	}
	var registered struct {
		ID types.AgentId `json:"id"`
	}
	if err := json.Unmarshal(result, &registered); err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(string(registered.ID)), nil
}

// stageLaunchClaim keeps the session claim, carrying the launch credential and session token, for attach.
func (d *daemonLink) stageLaunchClaim(ctx context.Context, session *client.HarnessSession, credential orchd.Optional[string], token orchd.Optional[string]) error {
	claim, err := client.SessionClaim(ctx, d.getenv, d.environ, d.orchDir, "", session)
	if err != nil {
		return err
	}
	data, err := json.Marshal(claim)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields["id"], err = json.Marshal(credential.Value); err != nil {
		return err
	}
	if fields["sessionToken"], err = json.Marshal(token); err != nil {
		return err
	}
	data, err = json.Marshal(fields)
	if err != nil {
		return err
	}
	raw := json.RawMessage(data)
	d.mu.Lock()
	d.launchClaim = &raw
	d.mu.Unlock()
	return nil
}

// Attach opens the persistent link and announces this agent. Deliveries arrive until Detach.
func (d *daemonLink) Attach(ctx context.Context, key string, onDelivery func(orchd.BridgeDelivery), onUnknownKey func()) {
	d.Detach()
	ctx, cancel := context.WithCancel(ctx)
	d.mu.Lock()
	d.attachWanted = true
	d.attachedKey = orchd.Some(key)
	d.onDelivery = onDelivery
	d.unknownKey = onUnknownKey
	d.closed = false
	d.cancel = cancel
	d.attachCtx = ctx
	d.closeCh = make(chan struct{})
	closeCh := d.closeCh
	d.mu.Unlock()
	go d.readLines(closeCh)
	go d.dial(ctx, closeCh)
}

func (d *daemonLink) dial(ctx context.Context, closeCh <-chan struct{}) {
	d.mu.Lock()
	endpointSource := d.endpoints
	openLink := d.openLink
	d.mu.Unlock()
	endpoints := client.DaemonEndpoints(d.orchDir)
	if endpointSource != nil {
		endpoints = endpointSource()
	}
	for _, endpoint := range endpoints {
		var link client.JsonLineLink
		err := openEndpointLink(ctx, endpoint, d.endpointHandlers(closeCh, &link), openLink, &link)
		if err != nil || link == nil {
			continue
		}
		d.mu.Lock()
		if !d.attachWanted || d.closed {
			d.mu.Unlock()
			if err := link.Close(); err != nil {
				d.logger.Debug("daemon-link.close-failed", orchlog.Err(err))
			}
			return
		}
		d.link = link
		key := d.attachedKey
		d.mu.Unlock()
		if key.Set {
			params, err := json.Marshal(struct {
				Key string `json:"key"`
			}{Key: key.Value})
			if err != nil {
				d.logger.Warn("daemon-link.attach-encode-failed", orchlog.Err(err))
				return
			}
			go d.sendAttach(ctx, link, params)
		}
		return
	}
	d.scheduleReconnect(ctx, closeCh)
}

// endpointHandlers builds the line handlers for one link. Its close handler reports a disconnect only while the link is still current.
func (d *daemonLink) endpointHandlers(closeCh <-chan struct{}, link *client.JsonLineLink) client.LineHandlers {
	return client.LineHandlers{
		OnLine: func(line wire.Line) {
			select {
			case d.lines <- line:
			case <-closeCh:
			}
		},
		OnClose: func(closeErr error) {
			if closeErr != nil {
				d.logger.Debug("daemon-link.close-failed", orchlog.Err(closeErr))
			}
			d.mu.Lock()
			current := d.link == *link
			d.mu.Unlock()
			if current {
				d.disconnected()
			}
		},
	}
}

// openEndpointLink opens a line link to one endpoint and stores it in link.
func openEndpointLink(ctx context.Context, endpoint client.Endpoint, handlers client.LineHandlers, openLink func(context.Context, client.Endpoint, client.LineHandlers) (client.JsonLineLink, error), link *client.JsonLineLink) error {
	if openLink != nil {
		var err error
		*link, err = openLink(ctx, endpoint, handlers)
		return err
	}
	opened, err := client.OpenJsonLineLink(ctx, endpoint, handlers)
	if err == nil {
		*link = opened
	}
	return err
}

func (d *daemonLink) scheduleReconnect(ctx context.Context, closeCh <-chan struct{}) {
	d.scheduleRetry(ctx, closeCh, func() { go d.dial(ctx, closeCh) })
}

func (d *daemonLink) scheduleRetry(ctx context.Context, closeCh <-chan struct{}, retry func()) {
	d.mu.Lock()
	if !d.attachWanted || d.closed || d.retrying {
		d.mu.Unlock()
		return
	}
	d.retrying = true
	wait := d.waitRetry
	d.mu.Unlock()
	settings := d.settings.Effective().Daemon.BridgeReconnectMs
	go func() {
		var err error
		if wait != nil {
			err = wait(ctx, settings)
		} else {
			timer := time.NewTimer(time.Duration(settings) * time.Millisecond)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				err = ctx.Err()
			case <-timer.C:
			}
		}
		d.mu.Lock()
		d.retrying = false
		active := d.attachWanted && !d.closed && d.closeCh == closeCh
		d.mu.Unlock()
		if err == nil && active {
			retry()
		}
	}()
}

func (d *daemonLink) sendAttach(ctx context.Context, connected client.JsonLineLink, params json.RawMessage) {
	answer, err := d.requestOnLink(ctx, "attach", params)
	if err != nil {
		if d.isCurrentLink(connected) {
			d.scheduleRetry(ctx, d.closeCh, func() { go d.sendAttach(ctx, connected, params) })
		}
		return
	}
	if answer.refused.Set {
		d.mu.Lock()
		unknownKey := d.unknownKey
		d.mu.Unlock()
		if answer.refused.Value == orchd.ErrorCode("UNKNOWN_AGENT") && unknownKey != nil {
			unknownKey()
			return
		}
		d.scheduleRetry(ctx, d.closeCh, func() { go d.sendAttach(ctx, connected, params) })
		return
	}
	if len(answer.result) == 0 {
		d.scheduleRetry(ctx, d.closeCh, func() { go d.sendAttach(ctx, connected, params) })
		return
	}
	d.mu.Lock()
	if d.link != connected || !d.attachWanted {
		d.mu.Unlock()
		return
	}
	d.attached = true
	claim := d.launchClaim
	d.mu.Unlock()
	if claim != nil {
		d.sendLaunchClaim(ctx, connected, *claim)
	}
}

func (d *daemonLink) isCurrentLink(connected client.JsonLineLink) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.link == connected && d.attachWanted
}

func (d *daemonLink) sendLaunchClaim(ctx context.Context, connected client.JsonLineLink, claim json.RawMessage) {
	d.mu.Lock()
	if d.link != connected || !d.attachWanted {
		d.mu.Unlock()
		return
	}
	d.mu.Unlock()
	answer, err := d.requestOnLink(ctx, "claim-identity", claim)
	if err != nil {
		if d.isCurrentLink(connected) {
			d.scheduleRetry(ctx, d.closeCh, func() { go d.sendLaunchClaim(ctx, connected, claim) })
		}
		return
	}
	if answer.refused.Set {
		d.Detach()
		return
	}
	var expected struct {
		ID types.AgentId `json:"id"`
	}
	var actual struct {
		ID types.AgentId `json:"id"`
	}
	if json.Unmarshal(claim, &expected) != nil || json.Unmarshal(answer.result, &actual) != nil || actual.ID != expected.ID {
		d.Detach()
	}
}

func (d *daemonLink) readLines(closeCh <-chan struct{}) {
	for {
		select {
		case <-closeCh:
			return
		case line := <-d.lines:
			d.handleLine(line)
		}
	}
}

func (d *daemonLink) handleLine(value wire.Line) {
	switch line := value.(type) {
	case wire.ReplyLine:
		if !line.Id.Set {
			return
		}
		d.resolve(line.Id.Value, bridgeAnswer{result: line.Result})
	case wire.ErrorLine:
		if !line.Id.Set {
			return
		}
		code := line.Error.Code
		d.resolve(line.Id.Value, bridgeAnswer{refused: orchd.Some(code)})
	case wire.DeliveryLine:
		d.mu.Lock()
		delivery := d.onDelivery
		d.mu.Unlock()
		if delivery != nil {
			delivery(line.Delivery)
		}
	case wire.EventLine, wire.MonitorLine, wire.ScreenLine, wire.SnapshotRequiredLine:
		d.logger.Warn("daemon-link.unexpected-line", orchlog.Text("type", fmt.Sprintf("%T", line)))
	}
}

func (d *daemonLink) resolve(id int64, answer bridgeAnswer) {
	d.mu.Lock()
	request, ok := d.pending[id]
	delete(d.pending, id)
	d.mu.Unlock()
	if ok {
		request.result <- answer
	}
}

func (d *daemonLink) requestOnLink(ctx context.Context, method string, params json.RawMessage) (bridgeAnswer, error) {
	d.mu.Lock()
	link := d.link
	id := d.nextID
	d.nextID++
	request := pendingBridgeRequest{result: make(chan bridgeAnswer, 1)}
	if link != nil {
		d.pending[id] = request
	}
	d.mu.Unlock()
	if link == nil {
		return bridgeAnswer{}, client.ErrNoAnswer
	}
	if err := link.Request(ctx, id, method, params); err != nil {
		d.mu.Lock()
		delete(d.pending, id)
		d.mu.Unlock()
		return bridgeAnswer{}, errors.Join(client.ErrNoAnswer, err)
	}
	select {
	case answer := <-request.result:
		if len(answer.result) == 0 && !answer.refused.Set {
			return bridgeAnswer{}, client.ErrNoAnswer
		}
		return answer, nil
	case <-ctx.Done():
		d.mu.Lock()
		delete(d.pending, id)
		d.mu.Unlock()
		return bridgeAnswer{}, ctx.Err()
	}
}

func (d *daemonLink) disconnected() {
	d.mu.Lock()
	wasAttached := d.attachWanted && !d.closed
	d.link = nil
	d.attached = false
	ctx := d.attachCtx
	closeCh := d.closeCh
	pending := d.pending
	d.pending = make(map[int64]pendingBridgeRequest)
	d.mu.Unlock()
	for _, request := range pending {
		request.result <- bridgeAnswer{}
	}
	if wasAttached && ctx != nil {
		d.scheduleReconnect(ctx, closeCh)
	}
}

// Detach closes the link and stops reconnecting.
func (d *daemonLink) Detach() {
	d.mu.Lock()
	d.attachWanted = false
	d.attachedKey = orchd.Optional[string]{}
	d.unknownKey = nil
	d.onDelivery = nil
	d.attached = false
	link := d.link
	d.link = nil
	closeCh := d.closeCh
	cancel := d.cancel
	d.cancel = nil
	d.attachCtx = nil
	d.retrying = false
	d.closed = true
	pending := d.pending
	d.pending = make(map[int64]pendingBridgeRequest)
	if closeCh != nil {
		close(closeCh)
		d.closeCh = nil
	}
	d.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	for _, request := range pending {
		request.result <- bridgeAnswer{}
	}
	if link != nil {
		if err := link.Close(); err != nil {
			d.logger.Debug("daemon-link.close-failed", orchlog.Err(err))
		}
	}
}

// Attached reports whether the persistent link has attached successfully.
func (d *daemonLink) Attached() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.attached
}

func (d *daemonLink) post(ctx context.Context, method types.RpcMethod, params json.RawMessage) (bool, error) {
	result, err := d.Ask(ctx, method, params)
	return len(result) != 0, err
}

// send sends method's params on the persistent link, and over a fresh request when the link does
// not answer. It reports whether orchd answered.
func (d *daemonLink) send(ctx context.Context, method types.RpcMethod, params json.RawMessage) (bool, error) {
	if _, err := d.requestOnLink(ctx, string(method), params); err == nil {
		return true, nil
	}
	return d.post(ctx, method, params)
}

// PostAck posts an acknowledgement to orchd.
func (d *daemonLink) PostAck(ctx context.Context, id types.DeliveryId) (bool, error) {
	params, err := json.Marshal(struct {
		ID types.DeliveryId `json:"id"`
	}{ID: id})
	if err != nil {
		return false, err
	}
	return d.send(ctx, "ack", params)
}

// PostQuestion publishes a question to orchd.
func (d *daemonLink) PostQuestion(ctx context.Context, notice types.AgentNotice) error {
	params, err := json.Marshal(notice)
	if err != nil {
		return err
	}
	_, err = d.send(ctx, "question", params)
	return err
}

// PostControlOutcome reports a control outcome to orchd.
func (d *daemonLink) PostControlOutcome(ctx context.Context, report types.ControlOutcomeReport) (bool, error) {
	params, err := json.Marshal(report)
	if err != nil {
		return false, err
	}
	return d.post(ctx, "control-outcome", params)
}

// ReportStatus reports the agent's current status to orchd.
func (d *daemonLink) ReportStatus(ctx context.Context, key string, patch orchd.StatusPatch) (bool, error) {
	params, err := json.Marshal(struct {
		Key    string            `json:"key"`
		Status types.StatusPatch `json:"status"`
	}{Key: key, Status: patch})
	if err != nil {
		return false, err
	}
	return d.send(ctx, "report-status", params)
}

// ReportResult reports the agent's settled result to orchd.
func (d *daemonLink) ReportResult(ctx context.Context, key string, result orchd.ResultReport) (bool, error) {
	params, err := json.Marshal(struct {
		Key    string             `json:"key"`
		Result types.ResultReport `json:"result"`
	}{Key: key, Result: result})
	if err != nil {
		return false, err
	}
	return d.send(ctx, "report-result", params)
}

var (
	_ types.DaemonLink       = (*daemonLink)(nil)
	_ types.AgentToolsDaemon = (*daemonLink)(nil)
)
