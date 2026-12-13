package acp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
)

// Handler receives peer requests and notifications.
// HandleRequest returns a result or an error; HandleNotification applies an update.
type Handler interface {
	HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error)
	HandleNotification(ctx context.Context, method string, params json.RawMessage)
}

type options struct {
	maxMessageBytes     int
	logger              func(string, ...any)
	cancelRequestOnDone bool
}

// Option configures a Conn.
type Option func(*options)

// WithMaxMessageBytes sets the maximum accepted incoming line size.
func WithMaxMessageBytes(n int) Option {
	return func(o *options) {
		if n > 0 {
			o.maxMessageBytes = n
		}
	}
}

// WithLogger sets the logger for malformed input and unknown response ids.
func WithLogger(f func(format string, args ...any)) Option {
	return func(o *options) { o.logger = f }
}

// WithCancelRequestOnContextDone enables sending $/cancel_request when a call's context ends.
func WithCancelRequestOnContextDone(enabled bool) Option {
	return func(o *options) { o.cancelRequestOnDone = enabled }
}

// Conn is a bidirectional JSON-RPC peer with ordered inbound dispatch.
type Conn struct {
	reader   *lineReader
	writer   *lineWriter
	handler  Handler
	logger   func(string, ...any)
	cancelOn bool

	ids      atomic.Int64
	mu       sync.Mutex
	closed   bool
	closeErr error
	pending  map[string]chan callResult
	inbound  map[string]context.CancelFunc
	done     chan struct{}
	queue    *eventQueue
}

type callResult struct {
	msg message
	err error
}

type inboundEvent struct {
	msg  message
	kind messageKind
}

type eventQueue struct {
	mu     sync.Mutex
	cond   *sync.Cond
	items  []inboundEvent
	closed bool
}

func newEventQueue() *eventQueue {
	q := &eventQueue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *eventQueue) push(event inboundEvent) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return false
	}
	q.items = append(q.items, event)
	q.cond.Signal()
	return true
}

func (q *eventQueue) pop() (inboundEvent, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 && !q.closed {
		q.cond.Wait()
	}
	if len(q.items) == 0 {
		return inboundEvent{}, false
	}
	event := q.items[0]
	q.items[0] = inboundEvent{}
	q.items = q.items[1:]
	return event, true
}

func (q *eventQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.cond.Broadcast()
	q.mu.Unlock()
}

type callContextKey struct{}

// NewConn starts a reader and ordered dispatcher. Close closes r and w when possible.
func NewConn(r io.Reader, w io.Writer, h Handler, opts ...Option) *Conn {
	settings := options{maxMessageBytes: DefaultMaxMessageBytes, cancelRequestOnDone: true}
	for _, option := range opts {
		option(&settings)
	}
	c := &Conn{
		reader: newLineReader(r, settings.maxMessageBytes), writer: newLineWriter(w),
		handler: h, logger: settings.logger, cancelOn: settings.cancelRequestOnDone,
		pending: make(map[string]chan callResult),
		inbound: make(map[string]context.CancelFunc), done: make(chan struct{}), queue: newEventQueue(),
	}
	go c.dispatch()
	go c.readLoop()
	return c
}

// Call sends a request and decodes its result. Calls from a notification handler
// must be launched in a goroutine to avoid blocking ordered dispatch.
func (c *Conn) Call(ctx context.Context, method string, params, result any) error {
	if ctx.Value(callContextKey{}) != nil {
		return errors.New("acp: Call from a notification handler would deadlock; use a goroutine")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	id := IntID(c.ids.Add(1) - 1)
	key := id.String()
	paramsJSON, err := marshalParams(params)
	if err != nil {
		return err
	}
	response := make(chan callResult, 1)
	c.mu.Lock()
	if c.closed {
		err := c.closedErrorLocked()
		c.mu.Unlock()
		return err
	}
	c.pending[key] = response
	c.mu.Unlock()
	if err := c.writer.write(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": paramsJSON}); err != nil {
		c.CloseWithError(err)
		return c.Err()
	}
	select {
	case received := <-response:
		if received.err != nil {
			return received.err
		}
		if received.msg.Error != nil {
			return received.msg.Error
		}
		if result == nil || string(received.msg.Result) == "null" {
			return nil
		}
		return json.Unmarshal(received.msg.Result, result)
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, key)
		c.mu.Unlock()
		if c.cancelOn {
			_ = c.Notify(context.Background(), MethodCancelRequest, map[string]any{"requestId": id})
		}
		return ctx.Err()
	case <-c.done:
		return c.Err()
	}
}

func marshalParams(params any) (json.RawMessage, error) {
	if params == nil {
		return json.RawMessage("{}"), nil
	}
	encoded, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

// Notify sends a notification and returns after its line is written.
func (c *Conn) Notify(ctx context.Context, method string, params any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	paramsJSON, err := marshalParams(params)
	if err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed {
		err := c.closedErrorLocked()
		c.mu.Unlock()
		return err
	}
	c.mu.Unlock()
	if err := c.writer.write(map[string]any{"jsonrpc": "2.0", "method": method, "params": paramsJSON}); err != nil {
		c.CloseWithError(err)
		return c.Err()
	}
	return nil
}

func (c *Conn) readLoop() {
	for {
		line, readErr := c.reader.readLine()
		msg, kind, blank, parseErr := parseLine(line)
		if !blank {
			if parseErr != nil {
				if c.logger != nil {
					c.logger("malformed ACP input: %v", parseErr)
				}
				if writeErr := writeReadError(c.writer, parseErr, line); writeErr != nil {
					c.CloseWithError(writeErr)
					return
				}
			} else if !c.queue.push(inboundEvent{msg: msg, kind: kind}) {
				return
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				c.CloseWithError(fmt.Errorf("%w: %w", ErrClosed, io.EOF))
			} else {
				c.CloseWithError(readErr)
			}
			return
		}
	}
}

func (c *Conn) dispatch() {
	for {
		event, ok := c.queue.pop()
		if !ok {
			return
		}
		switch event.kind {
		case messageSuccess, messageFailure:
			c.deliver(event.msg)
		case messageNotification:
			c.dispatchNotification(event.msg)
		case messageRequest:
			c.dispatchRequest(event.msg)
		default:
			_ = c.writer.write(invalidLineResponse(CodeInvalidRequest, "Invalid request", nil))
		}
	}
}

func (c *Conn) dispatchNotification(msg message) {
	ctx := context.WithValue(context.Background(), callContextKey{}, true)
	if msg.Method == MethodCancelRequest {
		var params struct {
			RequestID ID `json:"requestId"`
		}
		if json.Unmarshal(msg.Params, &params) == nil {
			c.mu.Lock()
			cancel := c.inbound[params.RequestID.String()]
			c.mu.Unlock()
			if cancel != nil {
				cancel()
			}
		}
	}
	if c.handler != nil {
		defer func() {
			if recovered := recover(); recovered != nil && c.logger != nil {
				c.logger("notification handler panic: %v", recovered)
			}
		}()
		c.handler.HandleNotification(ctx, msg.Method, msg.Params)
	}
}

func (c *Conn) dispatchRequest(msg message) {
	if msg.ID == nil || msg.ID.String() == "null" {
		_ = c.writer.write(invalidLineResponse(CodeInvalidRequest, "Invalid request", nil))
		return
	}
	key := msg.ID.String()
	ctx, cancel := context.WithCancel(context.Background())
	c.mu.Lock()
	c.inbound[key] = cancel
	c.mu.Unlock()
	go func() {
		defer func() {
			cancel()
			c.mu.Lock()
			delete(c.inbound, key)
			c.mu.Unlock()
			if recovered := recover(); recovered != nil {
				c.sendResponse(msg, nil, NewError(CodeInternalError, "Internal error", map[string]string{"details": fmt.Sprint(recovered)}))
			}
		}()
		if c.handler == nil {
			c.sendResponse(msg, nil, ErrMethodNotFound(msg.Method))
			return
		}
		value, err := c.handler.HandleRequest(ctx, msg.Method, msg.Params)
		var protocolErr *Error
		if err != nil {
			if errors.As(err, &protocolErr) {
				c.sendResponse(msg, nil, protocolErr)
			} else {
				c.sendResponse(msg, nil, NewError(CodeInternalError, "Internal error", map[string]string{"details": err.Error()}))
			}
			return
		}
		c.sendResponse(msg, value, nil)
	}()
}

func (c *Conn) sendResponse(request message, result any, protocolErr *Error) {
	response := map[string]any{"jsonrpc": "2.0", "id": request.ID}
	if protocolErr != nil {
		response["error"] = protocolErr
	} else {
		response["result"] = result
	}
	if err := c.writer.write(response); err != nil {
		c.CloseWithError(err)
	}
}

func (c *Conn) deliver(msg message) {
	if msg.ID == nil {
		return
	}
	key := msg.ID.String()
	c.mu.Lock()
	result, ok := c.pending[key]
	if ok {
		delete(c.pending, key)
	}
	c.mu.Unlock()
	if !ok {
		if c.logger != nil {
			c.logger("response for unknown request id %s", key)
		}
		return
	}
	result <- callResult{msg: msg}
}

// Close stops the connection and closes the streams when they implement io.Closer.
func (c *Conn) Close() error { return c.CloseWithError(nil) }

// CloseWithError closes the connection with the supplied cause.
func (c *Conn) CloseWithError(err error) error {
	c.mu.Lock()
	if c.closed {
		result := c.closedErrorLocked()
		c.mu.Unlock()
		return result
	}
	c.closed = true
	if err == nil {
		err = ErrClosed
	}
	c.closeErr = err
	pending := c.pending
	c.pending = make(map[string]chan callResult)
	for _, cancel := range c.inbound {
		cancel()
	}
	c.inbound = make(map[string]context.CancelFunc)
	close(c.done)
	c.mu.Unlock()
	c.queue.close()
	for _, response := range pending {
		response <- callResult{err: fmt.Errorf("%w: %w", ErrClosed, err)}
	}
	if closer, ok := c.reader.r.Reader.(io.Closer); ok {
		_ = closer.Close()
	}
	if closer, ok := c.writer.w.(io.Closer); ok {
		_ = closer.Close()
	}
	return nil
}

func (c *Conn) closedErrorLocked() error {
	if c.closeErr == nil {
		return ErrClosed
	}
	if errors.Is(c.closeErr, ErrClosed) {
		return c.closeErr
	}
	return fmt.Errorf("%w: %w", ErrClosed, c.closeErr)
}

// Done is closed when the connection ends.
func (c *Conn) Done() <-chan struct{} { return c.done }

// Err reports the connection's close cause, or nil while open.
func (c *Conn) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		return nil
	}
	return c.closeErr
}
