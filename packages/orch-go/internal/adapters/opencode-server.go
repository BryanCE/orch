// Package adapters ports the OpenCode server helpers and its identity check.
package adapters

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// passwordEnv is the variable an OpenCode 2 client uses for its password.
const passwordEnv = "OPENCODE_PASSWORD"

const legacyPasswordEnv = "OPENCODE_SERVER_PASSWORD"

// serverEvent is one event of the server's stream.
type serverEvent struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// serverListener follows the server's event stream.
type serverListener interface {
	Event(event serverEvent)
	Resync()
	Lost(err error)
}

// serverOperations is what a running opencode server does.
type serverOperations interface {
	URL() string
	Pid() int
	ClientEnv() map[string]string
	Exited() <-chan struct{}
	OnStderr(listener func(text string))
	Call(ctx context.Context, method string, path string, body requestBody) (json.RawMessage, error)
	Listen(ctx context.Context, listener serverListener) func()
}

// opencodeServer is a running opencode server: each field is one of its operations.
type opencodeServer struct {
	URL       func() string
	Pid       func() int
	ClientEnv func() map[string]string
	Exited    func() <-chan struct{}
	OnStderr  func(listener func(text string))
	Call      func(ctx context.Context, method string, path string, body requestBody) (json.RawMessage, error)
	Listen    func(ctx context.Context, listener serverListener) func()
}

// lendServer lends a running server's operations as an opencodeServer.
func lendServer(server serverOperations) opencodeServer {
	return opencodeServer{URL: server.URL, Pid: server.Pid, ClientEnv: server.ClientEnv, Exited: server.Exited, OnStderr: server.OnStderr, Call: server.Call, Listen: server.Listen}
}

// serverBorrower lends the owner's running server and its release call.
type serverBorrower interface {
	Borrow(ctx context.Context, open types.SessionOpenContext) (opencodeServer, func(), error)
}

// opencodeServerOwner lends one running server to every borrower.
type opencodeServerOwner struct {
	mu        sync.Mutex
	password  string
	current   *runningOpencodeServer
	borrowers int
	idle      *time.Timer
}

// newOpencodeServerOwner makes an owner with a generated server credential.
func newOpencodeServerOwner() *opencodeServerOwner {
	return &opencodeServerOwner{password: rand.Text()}
}

// clientEnv returns the variables a client of this owner's server needs.
func (o *opencodeServerOwner) ClientEnv() map[string]string {
	return map[string]string{passwordEnv: o.password}
}

// decodeLoose decodes raw and keeps every field that fits: a field of the wrong JSON type stays zero.
func decodeLoose[T any](raw []byte) (T, error) {
	var decoded T
	err := json.Unmarshal(raw, &decoded)
	var mismatch *json.UnmarshalTypeError
	if errors.As(err, &mismatch) {
		return decoded, nil
	}
	return decoded, err
}

type responseEnvelope struct {
	Data json.RawMessage `json:"data"`
}

func envelopeData(response json.RawMessage) json.RawMessage {
	envelope, err := decodeLoose[responseEnvelope](response)
	if err != nil {
		return nil
	}
	return envelope.Data
}

// dataRecord decodes the record under a response's data; a response without one returns an error.
func dataRecord[T any](response json.RawMessage, what string) (T, error) {
	data := envelopeData(response)
	if len(data) == 0 || data[0] != '{' {
		var none T
		return none, fmt.Errorf("opencode answered %s without data", what)
	}
	return decodeLoose[T](data)
}

// dataRecords decodes the list under a response's data; anything else is an empty list.
func dataRecords[T any](response json.RawMessage) []T {
	data := envelopeData(response)
	if len(data) == 0 || data[0] != '[' {
		return nil
	}
	records, err := decodeLoose[[]T](data)
	if err != nil {
		return nil
	}
	return records
}

// serverIdentity asks the owner's server who it is: doctor's check of opencode's server.
// The server is borrowed and handed back like any agent's, so a check never ends a server agents run on.
func serverIdentity(ctx context.Context, owner serverBorrower, open types.SessionOpenContext) (types.DriverIdentity, error) {
	server, release, err := owner.Borrow(ctx, open)
	if err != nil {
		return types.DriverIdentity{}, err
	}
	defer release()
	info, err := server.Call(ctx, "GET", "/api/info", nil)
	if err != nil {
		return types.DriverIdentity{}, err
	}
	record, decodeErr := decodeLoose[struct {
		Version string `json:"version"`
	}](info)
	version := js.Trim(record.Version)
	if decodeErr != nil || version == "" {
		return types.DriverIdentity{}, errors.New("opencode answered /api/info without a version")
	}
	return types.DriverIdentity{Name: "opencode", Version: version}, nil
}

type runningOpencodeServer struct {
	url           string
	pid           int
	env           map[string]string
	exited        chan struct{}
	child         types.PipesProcess
	authorization string
	mu            sync.Mutex
	listeners     map[serverListener]struct{}
	closed        bool
	logger        types.Logger
	reconnect     time.Duration
}

func (s *runningOpencodeServer) URL() string                    { return s.url }
func (s *runningOpencodeServer) Pid() int                       { return s.pid }
func (s *runningOpencodeServer) ClientEnv() map[string]string   { return cloneEnv(s.env) }
func (s *runningOpencodeServer) Exited() <-chan struct{}        { return s.exited }
func (s *runningOpencodeServer) OnStderr(listener func(string)) { s.child.OnStderr(listener) }
func (s *runningOpencodeServer) Call(ctx context.Context, method, path string, body requestBody) (answer json.RawMessage, err error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = strings.NewReader(string(data))
	}
	req, err := http.NewRequestWithContext(ctx, method, s.url+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", s.authorization)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { err = shared.CloseWithError(err, response.Body) }()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("opencode %s %s answered %d: %s", method, path, response.StatusCode, truncate(string(data), 300))
	}
	if len(data) == 0 {
		return nil, nil
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("opencode %s %s answered text that is not JSON", method, path)
	}
	return data, nil
}
func (s *runningOpencodeServer) Listen(ctx context.Context, listener serverListener) func() {
	s.mu.Lock()
	s.listeners[listener] = struct{}{}
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	go s.follow(ctx, listener)
	var once sync.Once
	return func() { once.Do(func() { cancel(); s.mu.Lock(); delete(s.listeners, listener); s.mu.Unlock() }) }
}
func (s *runningOpencodeServer) follow(ctx context.Context, listener serverListener) {
	gap := false
	for ctx.Err() == nil {
		response, err := s.openEvents(ctx)
		if err == nil {
			if gap {
				listener.Resync()
			}
			gap = false
			scanEvents(ctx, response.Body, listener)
			if closeErr := response.Body.Close(); closeErr != nil {
				s.logger.Debug("opencode.event-stream-close-failed", orchlog.Err(closeErr))
			}
		}
		if ctx.Err() != nil {
			return
		}
		gap = true
		select {
		case <-ctx.Done():
			return
		case <-time.After(s.reconnect):
		}
	}
}

// openEvents opens the server's event stream, refusing an answer that is not a stream.
func (s *runningOpencodeServer) openEvents(ctx context.Context) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+"/api/event", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", s.authorization)
	req.Header.Set("Accept", "text/event-stream")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || response.Body == nil {
		return nil, fmt.Errorf("opencode GET /api/event answered %d", response.StatusCode)
	}
	return response, nil
}

func scanEvents(ctx context.Context, body io.Reader, listener serverListener) {
	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		if ctx.Err() != nil {
			return
		}
		line := js.Trim(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		event, err := decodeLoose[serverEvent]([]byte(js.Trim(strings.TrimPrefix(line, "data:"))))
		if err == nil && len(event.Data) > 0 && event.Data[0] == '{' {
			listener.Event(event)
		}
	}
}
func (s *runningOpencodeServer) close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	listeners := make([]serverListener, 0, len(s.listeners))
	for listener := range s.listeners {
		listeners = append(listeners, listener)
	}
	s.mu.Unlock()
	if err := s.child.Kill(); err != nil {
		s.logger.Warn("opencode.server-kill-failed", orchlog.Text("error", err.Error()))
	}
	for _, listener := range listeners {
		listener.Lost(errors.New("the opencode server exited"))
	}
}
func (o *opencodeServerOwner) Borrow(ctx context.Context, open types.SessionOpenContext) (opencodeServer, func(), error) {
	o.mu.Lock()
	if o.current == nil {
		server, err := o.start(ctx, open)
		if err != nil {
			o.mu.Unlock()
			return opencodeServer{}, nil, err
		}
		o.current = server
	}
	if o.idle != nil {
		o.idle.Stop()
		o.idle = nil
	}
	s := o.current
	o.borrowers++
	o.mu.Unlock()
	var once sync.Once
	release := func() {
		once.Do(func() {
			o.mu.Lock()
			o.borrowers--
			if o.borrowers == 0 {
				idle := time.Duration(open.Settings().Servers.IdleMS) * time.Millisecond
				o.idle = time.AfterFunc(idle, func() {
					o.mu.Lock()
					defer o.mu.Unlock()
					if o.current == s && o.borrowers == 0 {
						s.close()
						o.current = nil
					}
				})
			}
			o.mu.Unlock()
		})
	}
	select {
	case <-ctx.Done():
		release()
		return opencodeServer{}, nil, ctx.Err()
	case <-s.exited:
		release()
		return opencodeServer{}, nil, errors.New("the opencode server exited")
	default:
	}
	return lendServer(s), release, nil
}

// serverEnv is this process's environment for the server, with the server password in place of the
// legacy one.
func serverEnv(password string, environ []string) map[string]string {
	env := make(map[string]string)
	for _, pair := range environ {
		key, value, found := strings.Cut(pair, "=")
		if found && key != legacyPasswordEnv {
			env[key] = value
		}
	}
	env[passwordEnv] = password
	return env
}

// serverAnnouncement is the url the server says it listens on, or why it never said.
type serverAnnouncement struct {
	url string
	err error
}

// awaitAnnouncement reads the server's output to its end and sends the first url it announces, or
// why none came.
func awaitAnnouncement(output io.Reader, ready chan<- serverAnnouncement) {
	lines := bufio.NewScanner(output)
	announced := false
	for lines.Scan() {
		if announced {
			continue
		}
		message, err := decodeLoose[struct {
			URL string `json:"url"`
		}](lines.Bytes())
		if err == nil && message.URL != "" {
			announced = true
			ready <- serverAnnouncement{url: message.URL}
		}
	}
	if announced {
		return
	}
	if err := lines.Err(); err != nil {
		ready <- serverAnnouncement{err: err}
		return
	}
	ready <- serverAnnouncement{err: errors.New("opencode serve closed its output before it listened")}
}

func (o *opencodeServerOwner) start(ctx context.Context, open types.SessionOpenContext) (*runningOpencodeServer, error) {
	password := o.password
	if password == "" {
		return nil, errors.New("opencode server password is empty")
	}
	env := serverEnv(password, open.Environ())
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	child := open.Pipes.Spawn(types.PipesSpawn{Argv: []string{"opencode", "serve", "--stdio", "--hostname=" + orchd.NetworkLoopbackHost, "--port=0"}, Cwd: cwd, Env: env})
	ready := make(chan serverAnnouncement, 1)
	go awaitAnnouncement(child.Output, ready)
	settings := open.Settings()
	readyMs := settings.Timeouts.ServerReadyMS
	timer := time.NewTimer(time.Duration(readyMs) * time.Millisecond)
	defer timer.Stop()
	var url string
	select {
	case result := <-ready:
		if result.err != nil {
			return nil, errors.Join(result.err, child.Kill())
		}
		url = result.url
	case <-child.Exited:
		return nil, errors.Join(errors.New("opencode serve exited before it listened"), child.Kill())
	case <-timer.C:
		return nil, errors.Join(fmt.Errorf("opencode serve did not say it is listening within %d ms", readyMs), child.Kill())
	case <-ctx.Done():
		return nil, errors.Join(ctx.Err(), child.Kill())
	}
	passwordEncoded := base64.StdEncoding.EncodeToString([]byte("opencode:" + password))
	server := &runningOpencodeServer{
		url:           url,
		pid:           int(child.PID),
		env:           map[string]string{passwordEnv: password},
		exited:        make(chan struct{}),
		child:         child,
		logger:        open.Logger,
		authorization: "Basic " + passwordEncoded,
		listeners:     make(map[serverListener]struct{}),
		reconnect:     time.Duration(settings.Servers.ReconnectMS) * time.Millisecond,
	}
	go func() {
		<-child.Exited
		close(server.exited)
		server.mu.Lock()
		listeners := make([]serverListener, 0, len(server.listeners))
		for listener := range server.listeners {
			listeners = append(listeners, listener)
		}
		server.listeners = make(map[serverListener]struct{})
		server.mu.Unlock()
		for _, listener := range listeners {
			listener.Lost(errors.New("the opencode server exited"))
		}
	}()
	return server, nil
}
func cloneEnv(env map[string]string) map[string]string {
	result := make(map[string]string, len(env))
	for key, value := range env {
		result[key] = value
	}
	return result
}
func truncate(text string, max int) string {
	if len(text) > max {
		return text[:max]
	}
	return text
}
