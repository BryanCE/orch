package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type bridgeAnswer struct {
	result  json.RawMessage
	refused *orchd.ErrorCode
}

type pendingBridgeRequest struct {
	result chan bridgeAnswer
}

// DaemonLink is the running agent's connection to orchd. It knows no plexer and no store.
type DaemonLink struct {
	mu           sync.Mutex
	orchDir      types.OrchDir
	settings     types.SettingsManager
	acked        map[string]struct{}
	pending      map[int64]pendingBridgeRequest
	nextID       int64
	link         client.JsonLineLink
	attachWanted bool
	attachedKey  *string
	unknownKey   func()
	onDelivery   func(orchd.BridgeDelivery)
	attached     bool
	launchClaim  *json.RawMessage
	closed       bool
	retrying     bool
	lines        chan any
	closeCh      chan struct{}
	cancel       context.CancelFunc
	attachCtx    context.Context
	endpoints    func() []client.Endpoint
	openLink     func(context.Context, client.Endpoint, client.LineHandlers) (client.JsonLineLink, error)
	waitRetry    func(context.Context, int64) error
}

// CreateDaemonLink creates the agent's link to orchd.
func CreateDaemonLink(orchDir types.OrchDir, settings types.SettingsManager) *DaemonLink {
	return &DaemonLink{
		orchDir:  orchDir,
		settings: settings,
		acked:    make(map[string]struct{}),
		pending:  make(map[int64]pendingBridgeRequest),
		nextID:   1,
		lines:    make(chan any),
		closeCh:  make(chan struct{}),
	}
}

// IsAcked reports whether the message id has already been acknowledged.
func (d *DaemonLink) IsAcked(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, ok := d.acked[id]
	return ok
}

// MarkAcked marks a message id as acknowledged.
func (d *DaemonLink) MarkAcked(id string) {
	d.mu.Lock()
	d.acked[id] = struct{}{}
	d.mu.Unlock()
}

// Ask sends one request and returns nil when orchd does not answer.
func (d *DaemonLink) Ask(ctx context.Context, method types.RpcMethod, params json.RawMessage) (json.RawMessage, error) {
	settings, err := d.settings.Current()
	if err != nil {
		return nil, err
	}
	result, err := client.RequestOnce(ctx, d.orchDir, string(method), params, settings.Daemon.RequestTimeoutMS)
	if errors.Is(err, client.ErrNoAnswer) {
		return nil, nil
	}
	return result, err
}

// Identify identifies the harness session to orchd.
func (d *DaemonLink) Identify(ctx context.Context, harness string, sessionToken *string) (*string, error) {
	token := client.NonEmpty(sessionToken)
	credential, err := launch.LaunchCredentialValue(os.Getenv)
	if err != nil {
		return nil, err
	}
	session := &client.HarnessSession{Harness: harness, SessionToken: token, Pid: os.Getpid()}
	if credential == nil {
		claim, err := client.SessionClaim(os.Getenv, d.orchDir, nil, session)
		if err != nil {
			return nil, err
		}
		params, err := json.Marshal(claim)
		if err != nil {
			return nil, err
		}
		result, err := d.Ask(ctx, types.RpcMethod("register-session"), params)
		if err != nil || len(result) == 0 {
			return nil, err
		}
		var registered struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(result, &registered); err != nil {
			return nil, err
		}
		return &registered.ID, nil
	}
	if token != nil {
		claim, err := client.SessionClaim(os.Getenv, d.orchDir, nil, session)
		if err != nil {
			return nil, err
		}
		data, err := json.Marshal(claim)
		if err != nil {
			return nil, err
		}
		d.mu.Lock()
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		fields["id"], _ = json.Marshal(*credential)
		fields["sessionToken"], _ = json.Marshal(token)
		data, err = json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		raw := json.RawMessage(data)
		d.launchClaim = &raw
		d.mu.Unlock()
	}
	return credential, nil
}

// Attach opens the persistent link and announces this agent. Deliveries arrive until Detach.
func (d *DaemonLink) Attach(key string, onDelivery func(orchd.BridgeDelivery), onUnknownKey func()) {
	d.Detach()
	ctx, cancel := context.WithCancel(context.Background())
	d.mu.Lock()
	d.attachWanted = true
	d.attachedKey = &key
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

func (d *DaemonLink) dial(ctx context.Context, closeCh <-chan struct{}) {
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
		handlers := client.LineHandlers{
			OnLine: func(line any) {
				select {
				case d.lines <- line:
				case <-closeCh:
				}
			},
			OnClose: func() {
				d.mu.Lock()
				current := d.link == link
				d.mu.Unlock()
				if current {
					d.disconnected()
				}
			},
		}
		var err error
		if openLink != nil {
			link, err = openLink(ctx, endpoint, handlers)
		} else {
			link, err = client.OpenJsonLineLink(ctx, endpoint, handlers)
		}
		if err != nil || link == nil {
			continue
		}
		d.mu.Lock()
		if !d.attachWanted || d.closed {
			d.mu.Unlock()
			link.Close()
			return
		}
		d.link = link
		key := d.attachedKey
		d.mu.Unlock()
		if key != nil {
			params, _ := json.Marshal(struct {
				Key string `json:"key"`
			}{Key: *key})
			go d.sendAttach(ctx, link, params)
		}
		return
	}
	d.scheduleReconnect(ctx, closeCh)
}

func (d *DaemonLink) scheduleReconnect(ctx context.Context, closeCh <-chan struct{}) {
	d.scheduleRetry(ctx, closeCh, func() { go d.dial(ctx, closeCh) })
}

func (d *DaemonLink) scheduleRetry(ctx context.Context, closeCh <-chan struct{}, retry func()) {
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

func (d *DaemonLink) sendAttach(ctx context.Context, connected client.JsonLineLink, params json.RawMessage) {
	answer, err := d.requestOnLink(ctx, "attach", params)
	if err != nil {
		if d.isCurrentLink(connected) {
			d.scheduleRetry(ctx, d.closeCh, func() { go d.sendAttach(ctx, connected, params) })
		}
		return
	}
	if answer.refused != nil {
		d.mu.Lock()
		unknownKey := d.unknownKey
		d.mu.Unlock()
		if *answer.refused == orchd.ErrorCode("UNKNOWN_AGENT") && unknownKey != nil {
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

func (d *DaemonLink) isCurrentLink(connected client.JsonLineLink) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.link == connected && d.attachWanted
}

func (d *DaemonLink) sendLaunchClaim(ctx context.Context, connected client.JsonLineLink, claim json.RawMessage) {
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
	if answer.refused != nil {
		d.Detach()
		return
	}
	var expected struct {
		ID string `json:"id"`
	}
	var actual struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(claim, &expected) != nil || json.Unmarshal(answer.result, &actual) != nil || actual.ID != expected.ID {
		d.Detach()
	}
}

func (d *DaemonLink) readLines(closeCh <-chan struct{}) {
	for {
		select {
		case <-closeCh:
			return
		case line := <-d.lines:
			d.handleLine(line)
		}
	}
}

func (d *DaemonLink) handleLine(value any) {
	switch line := value.(type) {
	case orchd.ReplyLine:
		if line.Id == nil {
			return
		}
		result, err := json.Marshal(line.Result)
		if err != nil {
			return
		}
		d.resolve(*line.Id, bridgeAnswer{result: result})
	case orchd.ErrorLine:
		if line.Id == nil {
			return
		}
		code := line.Error.Code
		d.resolve(*line.Id, bridgeAnswer{refused: &code})
	case orchd.DeliveryLine:
		d.mu.Lock()
		delivery := d.onDelivery
		d.mu.Unlock()
		if delivery != nil && line.Delivery != nil {
			delivery(*line.Delivery)
		}
	}
}

func (d *DaemonLink) resolve(id int64, answer bridgeAnswer) {
	d.mu.Lock()
	request, ok := d.pending[id]
	delete(d.pending, id)
	d.mu.Unlock()
	if ok {
		request.result <- answer
	}
}

func (d *DaemonLink) requestOnLink(ctx context.Context, method string, params json.RawMessage) (bridgeAnswer, error) {
	d.mu.Lock()
	link := d.link
	id := d.nextID
	d.nextID++
	request := pendingBridgeRequest{result: make(chan bridgeAnswer, 1)}
	if link != nil {
		d.pending[id] = request
	}
	d.mu.Unlock()
	if link == nil || !link.Request(ctx, id, method, params) {
		d.mu.Lock()
		delete(d.pending, id)
		d.mu.Unlock()
		return bridgeAnswer{}, client.ErrNoAnswer
	}
	select {
	case answer := <-request.result:
		if len(answer.result) == 0 && answer.refused == nil {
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

func (d *DaemonLink) disconnected() {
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
func (d *DaemonLink) Detach() {
	d.mu.Lock()
	d.attachWanted = false
	d.attachedKey = nil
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
		link.Close()
	}
}

// Attached reports whether the persistent link has attached successfully.
func (d *DaemonLink) Attached() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.attached
}

func (d *DaemonLink) post(ctx context.Context, method types.RpcMethod, params any) (bool, error) {
	data, err := json.Marshal(params)
	if err != nil {
		return false, err
	}
	result, err := d.Ask(ctx, method, data)
	return len(result) != 0, err
}

// PostAck posts an acknowledgement to orchd.
func (d *DaemonLink) PostAck(ctx context.Context, id string) (bool, error) {
	params, err := json.Marshal(struct {
		ID string `json:"id"`
	}{ID: id})
	if err != nil {
		return false, err
	}
	if _, err = d.requestOnLink(ctx, "ack", params); err == nil {
		return true, nil
	}
	return d.post(ctx, "ack", json.RawMessage(params))
}

// PostQuestion publishes a question to orchd.
func (d *DaemonLink) PostQuestion(ctx context.Context, notice types.AgentNotice) error {
	returnErr := error(nil)
	params, err := json.Marshal(notice)
	if err != nil {
		return err
	}
	if _, err = d.requestOnLink(ctx, "question", params); err == nil {
		return nil
	}
	_, returnErr = d.post(ctx, "question", json.RawMessage(params))
	return returnErr
}

// PostControlOutcome reports a control outcome to orchd.
func (d *DaemonLink) PostControlOutcome(ctx context.Context, report types.ControlOutcomeReport) (bool, error) {
	return d.post(ctx, "control-outcome", report)
}

// ReportStatus reports the agent's current status to orchd.
func (d *DaemonLink) ReportStatus(ctx context.Context, key string, patch orchd.StatusPatch) (bool, error) {
	params, err := json.Marshal(struct {
		Key    string            `json:"key"`
		Status types.StatusPatch `json:"status"`
	}{Key: key, Status: patch})
	if err != nil {
		return false, err
	}
	if _, err = d.requestOnLink(ctx, "report-status", params); err == nil {
		return true, nil
	}
	return d.post(ctx, "report-status", json.RawMessage(params))
}

// ReportResult reports the agent's settled result to orchd.
func (d *DaemonLink) ReportResult(ctx context.Context, key string, result orchd.ResultReport) (bool, error) {
	params, err := json.Marshal(struct {
		Key    string             `json:"key"`
		Result types.ResultReport `json:"result"`
	}{Key: key, Result: result})
	if err != nil {
		return false, err
	}
	if _, err = d.requestOnLink(ctx, "report-result", params); err == nil {
		return true, nil
	}
	return d.post(ctx, "report-result", json.RawMessage(params))
}

var _ types.DaemonLink = (*DaemonLink)(nil)
