package adapters_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Typed decoding of each response replaces the untyped record lookup.

func TestServerIdentityReleasesBorrowedServer(t *testing.T) {
	owner := &identityOwner{server: adapters.XlendServer(identityServer{response: `{"version":" 2.2.7 "}`})}
	got, err := adapters.XserverIdentity(context.Background(), owner, types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }})
	if err != nil {
		t.Fatal(err)
	}
	if got != (types.DriverIdentity{Name: "opencode", Version: "2.2.7"}) {
		t.Fatalf("identity = %#v", got)
	}
	if !owner.released {
		t.Fatal("borrow was not released")
	}
}

type identityOwner struct {
	server   adapters.XopencodeServer
	released bool
}

func (owner *identityOwner) Borrow(context.Context, types.SessionOpenContext) (adapters.XopencodeServer, func(), error) {
	return owner.server, func() { owner.released = true }, nil
}

// identityServer is a server whose every call answers response.
type identityServer struct {
	response string
}

func (server identityServer) URL() string                            { return "http://example.test" }
func (server identityServer) Pid() int                               { return 1 }
func (server identityServer) ClientEnv() map[string]string           { return map[string]string{} }
func (server identityServer) Exited() <-chan struct{}                { return make(chan struct{}) }
func (server identityServer) OnStderr(func(string))                  {}
func (server identityServer) Listen(adapters.XserverListener) func() { return func() {} }
func (server identityServer) Call(context.Context, string, string, adapters.XrequestBody) (json.RawMessage, error) {
	return json.RawMessage(server.response), nil
}

func TestOpencodeListenStreamsEventsAndStops(t *testing.T) {
	events := make(chan adapters.XserverEvent, 1)
	closed := make(chan struct{})
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Basic "+base64.StdEncoding.EncodeToString([]byte("opencode:secret")) {
			t.Errorf("authorization = %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"session.text.ended\",\"data\":{\"text\":\"hi\"}}\n\n")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("flush: %v", err)
		}
		<-r.Context().Done()
		close(closed)
	}))
	defer httpServer.Close()
	s := adapters.NewRunningOpencodeServer(httpServer.URL, "Basic "+base64.StdEncoding.EncodeToString([]byte("opencode:secret")), time.Millisecond)
	listener := eventTestListener{events: events}
	stop := s.Listen(listener)
	select {
	case got := <-events:
		if got.Type != "session.text.ended" || string(got.Data) != `{"text":"hi"}` {
			t.Fatalf("event = %#v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("event was not delivered")
	}
	stop()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("event stream did not stop")
	}
}

type eventTestListener struct{ events chan<- adapters.XserverEvent }

func (l eventTestListener) Event(event adapters.XserverEvent) { l.events <- event }
func (eventTestListener) Resync()                             {}
func (eventTestListener) Lost(error)                          {}
