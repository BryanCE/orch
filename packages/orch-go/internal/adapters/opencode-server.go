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
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PasswordEnv is the variable an OpenCode 2 client uses for its password.
const PasswordEnv = "OPENCODE_PASSWORD"

const legacyPasswordEnv = "OPENCODE_SERVER_PASSWORD"

// ServerEvent is one event of the server's stream.
type ServerEvent struct {
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

// ServerListener follows the server's event stream.
type ServerListener interface {
	Event(event ServerEvent)
	Resync()
	Lost(err error)
}

// OpencodeServer is a running opencode server.
type OpencodeServer interface {
	URL() string
	Pid() int
	ClientEnv() map[string]string
	Exited() <-chan struct{}
	OnStderr(listener func(text string))
	Call(ctx context.Context, method string, path string, body any) (any, error)
	Listen(listener ServerListener) func()
}

// ServerBorrower lends the owner's running server and its release call.
type ServerBorrower interface {
	Borrow(ctx context.Context, open types.SessionOpenContext) (OpencodeServer, func(), error)
}

// OpencodeServerOwner lends one running server to every borrower.
type OpencodeServerOwner struct {
	mu        sync.Mutex
	password  string
	current   *runningOpencodeServer
	borrowers int
	idle      *time.Timer
}

// NewOpencodeServerOwner makes an owner with a generated server credential.
func NewOpencodeServerOwner() *OpencodeServerOwner {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		panic(err)
	}
	return &OpencodeServerOwner{password: base64.RawURLEncoding.EncodeToString(secret[:])}
}

// ClientEnv returns the variables a client of this owner's server needs.
func (o *OpencodeServerOwner) ClientEnv() map[string]string {
	return map[string]string{PasswordEnv: o.password}
}

// Shutdown closes the owner's server, whoever borrows it.
func (o *OpencodeServerOwner) Shutdown() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.idle != nil {
		o.idle.Stop()
		o.idle = nil
	}
	if o.current != nil {
		o.current.close()
		o.current = nil
	}
}

// RecordAt returns the record under key, when value is a record holding one there.
func RecordAt(value any, key string) map[string]any {
	outer, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	inner, ok := outer[key].(map[string]any)
	if !ok {
		return nil
	}
	return inner
}

// DataOf returns the data record of a response; a response without one returns an error.
func DataOf(response any, what string) (map[string]any, error) {
	data := RecordAt(response, "data")
	if data == nil {
		return nil, fmt.Errorf("opencode answered %s without data", what)
	}
	return data, nil
}

// ServerIdentity asks the owner's server who it is: doctor's check of opencode's server.
// The server is borrowed and handed back like any agent's, so a check never ends a server agents run on.
func ServerIdentity(ctx context.Context, owner ServerBorrower, open types.SessionOpenContext) (types.DriverIdentity, error) {
	server, release, err := owner.Borrow(ctx, open)
	if err != nil {
		return types.DriverIdentity{}, err
	}
	defer release()
	info, err := server.Call(ctx, "GET", "/api/info", nil)
	if err != nil {
		return types.DriverIdentity{}, err
	}
	infoRecord, ok := info.(map[string]any)
	if !ok {
		return types.DriverIdentity{}, errors.New("opencode answered /api/info without a version")
	}
	versionValue, ok := infoRecord["version"]
	if !ok {
		return types.DriverIdentity{}, errors.New("opencode answered /api/info without a version")
	}
	version, ok := versionValue.(string)
	if !ok || js.Trim(version) == "" {
		return types.DriverIdentity{}, errors.New("opencode answered /api/info without a version")
	}
	return types.DriverIdentity{Name: "opencode", Version: js.Trim(version)}, nil
}

type runningOpencodeServer struct {
	url           string
	pid           int
	env           map[string]string
	exited        chan struct{}
	child         types.PipesProcess
	authorization string
	mu            sync.Mutex
	listeners     map[ServerListener]struct{}
	closed        bool
	reconnect     time.Duration
}

func (s *runningOpencodeServer) URL() string                    { return s.url }
func (s *runningOpencodeServer) Pid() int                       { return s.pid }
func (s *runningOpencodeServer) ClientEnv() map[string]string   { return cloneEnv(s.env) }
func (s *runningOpencodeServer) Exited() <-chan struct{}        { return s.exited }
func (s *runningOpencodeServer) OnStderr(listener func(string)) { s.child.OnStderr(listener) }
func (s *runningOpencodeServer) Call(ctx context.Context, method, path string, body any) (any, error) {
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
	defer response.Body.Close()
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
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return value, nil
}
func (s *runningOpencodeServer) Listen(listener ServerListener) func() {
	s.mu.Lock()
	s.listeners[listener] = struct{}{}
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	go s.follow(ctx, listener)
	var once sync.Once
	return func() { once.Do(func() { cancel(); s.mu.Lock(); delete(s.listeners, listener); s.mu.Unlock() }) }
}
func (s *runningOpencodeServer) follow(ctx context.Context, listener ServerListener) {
	gap := false
	for ctx.Err() == nil {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+"/api/event", nil)
		if err == nil {
			req.Header.Set("Authorization", s.authorization)
			req.Header.Set("Accept", "text/event-stream")
		}
		var response *http.Response
		if err == nil {
			response, err = http.DefaultClient.Do(req)
		}
		if err == nil && (response.StatusCode < 200 || response.StatusCode >= 300 || response.Body == nil) {
			err = fmt.Errorf("opencode GET /api/event answered %d", response.StatusCode)
		}
		if err == nil {
			if gap {
				listener.Resync()
			}
			gap = false
			scanEvents(ctx, response.Body, listener)
			response.Body.Close()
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
func scanEvents(ctx context.Context, body io.Reader, listener ServerListener) {
	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		if ctx.Err() != nil {
			return
		}
		line := js.Trim(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		var raw map[string]any
		if json.Unmarshal([]byte(js.Trim(strings.TrimPrefix(line, "data:"))), &raw) != nil {
			continue
		}
		typ, ok := raw["type"].(string)
		data, dataOK := raw["data"].(map[string]any)
		if ok && dataOK {
			listener.Event(ServerEvent{Type: typ, Data: data})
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
	listeners := make([]ServerListener, 0, len(s.listeners))
	for listener := range s.listeners {
		listeners = append(listeners, listener)
	}
	s.mu.Unlock()
	s.child.Kill()
	for _, listener := range listeners {
		listener.Lost(errors.New("the opencode server exited"))
	}
}
func (o *OpencodeServerOwner) Borrow(ctx context.Context, open types.SessionOpenContext) (OpencodeServer, func(), error) {
	o.mu.Lock()
	if o.current == nil {
		server, err := o.start(ctx, open)
		if err != nil {
			o.mu.Unlock()
			return nil, nil, err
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
		return nil, nil, ctx.Err()
	case <-s.exited:
		release()
		return nil, nil, errors.New("the opencode server exited")
	default:
	}
	return s, release, nil
}
func (o *OpencodeServerOwner) start(ctx context.Context, open types.SessionOpenContext) (*runningOpencodeServer, error) {
	password := o.password
	if password == "" {
		return nil, errors.New("opencode server password is empty")
	}
	env := make(map[string]string)
	for _, pair := range os.Environ() {
		key, value, found := strings.Cut(pair, "=")
		if found && key != legacyPasswordEnv {
			env[key] = value
		}
	}
	env[PasswordEnv] = password
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	child := open.Pipes.Spawn(types.PipesSpawn{Argv: []string{"opencode", "serve", "--stdio", "--hostname=" + orchd.NetworkLoopbackHost, "--port=0"}, Cwd: cwd, Env: env})
	type announcement struct {
		url string
		err error
	}
	ready := make(chan announcement, 1)
	go func() {
		lines := bufio.NewScanner(child.Output)
		announced := false
		for lines.Scan() {
			if announced {
				continue
			}
			var message map[string]any
			if json.Unmarshal(lines.Bytes(), &message) != nil {
				continue
			}
			if url, ok := message["url"].(string); ok && url != "" {
				announced = true
				ready <- announcement{url: url}
			}
		}
		if !announced {
			if err := lines.Err(); err != nil {
				ready <- announcement{err: err}
			} else {
				ready <- announcement{err: errors.New("opencode serve closed its output before it listened")}
			}
		}
	}()
	settings := open.Settings()
	readyMs := settings.Timeouts.ServerReadyMS
	timer := time.NewTimer(time.Duration(readyMs) * time.Millisecond)
	defer timer.Stop()
	var url string
	select {
	case result := <-ready:
		if result.err != nil {
			child.Kill()
			return nil, result.err
		}
		url = result.url
	case <-child.Exited:
		child.Kill()
		return nil, errors.New("opencode serve exited before it listened")
	case <-timer.C:
		child.Kill()
		return nil, fmt.Errorf("opencode serve did not say it is listening within %d ms", readyMs)
	case <-ctx.Done():
		child.Kill()
		return nil, ctx.Err()
	}
	passwordEncoded := base64.StdEncoding.EncodeToString([]byte("opencode:" + password))
	server := &runningOpencodeServer{
		url:           url,
		pid:           int(child.PID),
		env:           map[string]string{PasswordEnv: password},
		exited:        make(chan struct{}),
		child:         child,
		authorization: "Basic " + passwordEncoded,
		listeners:     make(map[ServerListener]struct{}),
		reconnect:     time.Duration(settings.Servers.ReconnectMS) * time.Millisecond,
	}
	go func() {
		<-child.Exited
		close(server.exited)
		server.mu.Lock()
		listeners := make([]ServerListener, 0, len(server.listeners))
		for listener := range server.listeners {
			listeners = append(listeners, listener)
		}
		server.listeners = make(map[ServerListener]struct{})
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
