package adapters_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOpenSessionOnCreatesAndConfiguresSession(t *testing.T) {
	server := &fakeOpencodeSessionServer{responses: []any{
		map[string]any{"data": []any{map[string]any{"providerID": "vendor", "id": "model", "variants": []any{map[string]any{"id": "high"}}}}},
		map[string]any{"data": map[string]any{"id": "session 1"}},
		nil,
	}}
	level := types.ThinkingLevelHigh
	model := "vendor/model"
	got, err := adapters.XopenSessionOn(context.Background(), adapters.XlendServer(server), types.SessionOpenNew{Cwd: "/work"}, adapters.XsessionLaunch{
		Model: orchd.Some(model), Thinking: orchd.Some(level), Env: map[string]string{"TOKEN": "secret"},
	}, types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }, Now: func() time.Time { return time.Unix(0, 0) }, Environ: func() []string { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if got != "session 1" {
		t.Fatalf("session id = %q", got)
	}
	if len(server.calls) != 3 {
		t.Fatalf("calls = %#v", server.calls)
	}
	want := []fakeOpencodeSessionCall{
		{method: "GET", path: "/api/model"},
		{method: "POST", path: "/api/session", body: adapters.XsessionCreateBody{
			Location: adapters.XsessionLocation{Directory: "/work"},
			Model:    &adapters.XmodelRef{ProviderID: "vendor", ID: "model", Variant: "high"},
		}},
		{method: "PUT", path: "/api/session/session%201/environment", body: adapters.XenvironmentBody{Variables: map[string]string{"TOKEN": "secret"}}},
	}
	if !reflect.DeepEqual(server.calls, want) {
		t.Fatalf("calls = %#v, want %#v", server.calls, want)
	}
}

func TestOpenSessionOnExistingAppliesModelAndEnvironment(t *testing.T) {
	server := &fakeOpencodeSessionServer{responses: []any{
		map[string]any{"data": []any{map[string]any{"providerID": "vendor", "id": "model"}}},
		map[string]any{}, nil, nil,
	}}
	model := "vendor/model"
	got, err := adapters.XopenSessionOn(context.Background(), adapters.XlendServer(server), types.SessionOpenExisting{SessionId: "abc/def"}, adapters.XsessionLaunch{
		Model: orchd.Some(model), Env: map[string]string{},
	}, types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }, Now: func() time.Time { return time.Unix(0, 0) }, Environ: func() []string { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if got != "abc/def" {
		t.Fatalf("session id = %q", got)
	}
	want := []fakeOpencodeSessionCall{
		{method: "GET", path: "/api/model"},
		{method: "GET", path: "/api/session/abc%2Fdef"},
		{method: "POST", path: "/api/session/abc%2Fdef/model", body: adapters.XmodelBody{Model: &adapters.XmodelRef{ProviderID: "vendor", ID: "model"}}},
		{method: "PUT", path: "/api/session/abc%2Fdef/environment", body: adapters.XenvironmentBody{Variables: map[string]string{}}},
	}
	if !reflect.DeepEqual(server.calls, want) {
		t.Fatalf("calls = %#v, want %#v", server.calls, want)
	}
}

func TestDriveSessionReadsEventsAndClosesStreamReader(t *testing.T) {
	server := &fakeOpencodeSessionServer{responses: []any{map[string]any{"data": map[string]any{"id": "inbox-1"}}}}
	events := &fakeSessionLinkEvents{started: make(chan string, 1), applied: make(chan string, 1), entries: make(chan []orchd.SessionViewEntry, 1)}
	held := adapters.XdriveSession(context.Background(), adapters.XlendServer(server), "session", "/work", adapters.XsessionLaunch{Env: map[string]string{}}, nil, events, types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }})
	server.listener.Event(adapters.XserverEvent{Type: "session.execution.started", Data: json.RawMessage(`{"sessionID":"session"}`)})
	select {
	case <-events.started:
	case <-time.After(time.Second):
		t.Fatal("event stream did not deliver turn start")
	}
	var message orchd.BridgeMessage
	if err := message.FromBridgeMessageDispatch(orchd.BridgeMessageDispatch{Action: orchd.BridgeMessageDispatchAction("dispatch"), Text: "hello"}); err != nil {
		t.Fatal(err)
	}
	held.Link.Push(orchd.BridgeDelivery{Id: "delivery", Message: message})
	select {
	case id := <-events.applied:
		if id != "delivery" {
			t.Fatalf("applied id = %q", id)
		}
	case <-time.After(time.Second):
		t.Fatal("prompt was not applied")
	}
	select {
	case entries := <-events.entries:
		if len(entries) != 1 || entries[0].Role != orchd.SessionViewEntryRole("user") {
			t.Fatalf("entries = %#v", entries)
		}
	case <-time.After(time.Second):
		t.Fatal("prompt transcript was not emitted")
	}
	if err := held.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestOpenSessionOnPropagatesServerError(t *testing.T) {
	server := &fakeOpencodeSessionServer{responses: []any{errors.New("server unavailable")}}
	_, err := adapters.XopenSessionOn(context.Background(), adapters.XlendServer(server), types.SessionOpenNew{Cwd: "/work"}, adapters.XsessionLaunch{Env: map[string]string{}}, types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }})
	if err == nil || err.Error() != "server unavailable" {
		t.Fatalf("error = %v", err)
	}
}

type fakeOpencodeSessionCall struct {
	method string
	path   string
	body   adapters.XrequestBody
}

type fakeOpencodeSessionServer struct {
	calls     []fakeOpencodeSessionCall
	responses []any
	listener  adapters.XserverListener
}

func (server *fakeOpencodeSessionServer) URL() string                  { return "http://fake" }
func (server *fakeOpencodeSessionServer) Pid() int                     { return 1 }
func (server *fakeOpencodeSessionServer) ClientEnv() map[string]string { return map[string]string{} }
func (server *fakeOpencodeSessionServer) Exited() <-chan struct{}      { return make(chan struct{}) }
func (server *fakeOpencodeSessionServer) OnStderr(func(string))        {}
func (server *fakeOpencodeSessionServer) Listen(_ context.Context, listener adapters.XserverListener) func() {
	server.listener = listener
	return func() {}
}

type fakeSessionLinkEvents struct {
	started chan string
	applied chan string
	entries chan []orchd.SessionViewEntry
}

func (e *fakeSessionLinkEvents) OnTurnStarted(id types.DeliveryId)          { e.started <- string(id) }
func (e *fakeSessionLinkEvents) OnEntries(entries []orchd.SessionViewEntry) { e.entries <- entries }
func (*fakeSessionLinkEvents) OnTurnEnded(types.TurnOutcome, string)        {}
func (*fakeSessionLinkEvents) OnAsk(types.SessionAsk) string                { return "question" }
func (*fakeSessionLinkEvents) OnAsksSettled()                               {}
func (*fakeSessionLinkEvents) OnAskDropped(types.QuestionId)                {}
func (e *fakeSessionLinkEvents) OnApplied(id types.DeliveryId)              { e.applied <- string(id) }
func (*fakeSessionLinkEvents) OnOutcome(orchd.ControlOutcomeBody)           {}
func (*fakeSessionLinkEvents) OnError(error)                                {}
func (*fakeSessionLinkEvents) OnLoad()                                      {}
func (*fakeSessionLinkEvents) OnReset(types.SessionId)                      {}

func (server *fakeOpencodeSessionServer) Call(_ context.Context, method, path string, body adapters.XrequestBody) (json.RawMessage, error) {
	server.calls = append(server.calls, fakeOpencodeSessionCall{method: method, path: path, body: body})
	if len(server.responses) == 0 {
		return nil, nil
	}
	response := server.responses[0]
	server.responses = server.responses[1:]
	switch held := response.(type) {
	case error:
		return nil, held
	case nil:
		return nil, nil
	default:
		return json.Marshal(held)
	}
}
