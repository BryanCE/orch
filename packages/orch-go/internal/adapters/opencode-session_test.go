package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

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
	got, err := OpenSessionOn(context.Background(), server, types.SessionOpenNew{Cwd: "/work"}, SessionLaunch{
		Model: &model, Thinking: &level, Env: map[string]string{"TOKEN": "secret"},
	}, types.SessionOpenContext{})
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
		{method: "POST", path: "/api/session", body: map[string]any{
			"location": map[string]string{"directory": "/work"},
			"model":    map[string]any{"providerID": "vendor", "id": "model", "variant": "high"},
		}},
		{method: "PUT", path: "/api/session/session%201/environment", body: map[string]any{"variables": map[string]string{"TOKEN": "secret"}}},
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
	got, err := OpenSessionOn(context.Background(), server, types.SessionOpenExisting{SessionId: "abc/def"}, SessionLaunch{
		Model: &model, Env: map[string]string{},
	}, types.SessionOpenContext{})
	if err != nil {
		t.Fatal(err)
	}
	if got != "abc/def" {
		t.Fatalf("session id = %q", got)
	}
	want := []fakeOpencodeSessionCall{
		{method: "GET", path: "/api/model"},
		{method: "GET", path: "/api/session/abc%2Fdef"},
		{method: "POST", path: "/api/session/abc%2Fdef/model", body: map[string]any{"model": map[string]any{"providerID": "vendor", "id": "model"}}},
		{method: "PUT", path: "/api/session/abc%2Fdef/environment", body: map[string]any{"variables": map[string]string{}}},
	}
	if !reflect.DeepEqual(server.calls, want) {
		t.Fatalf("calls = %#v, want %#v", server.calls, want)
	}
}

func TestOpenSessionOnPropagatesServerError(t *testing.T) {
	server := &fakeOpencodeSessionServer{responses: []any{errors.New("server unavailable")}}
	_, err := OpenSessionOn(context.Background(), server, types.SessionOpenNew{Cwd: "/work"}, SessionLaunch{Env: map[string]string{}}, types.SessionOpenContext{})
	if err == nil || err.Error() != "server unavailable" {
		t.Fatalf("error = %v", err)
	}
}

type fakeOpencodeSessionCall struct {
	method string
	path   string
	body   any
}

type fakeOpencodeSessionServer struct {
	calls     []fakeOpencodeSessionCall
	responses []any
}

func (server *fakeOpencodeSessionServer) URL() string                  { return "http://fake" }
func (server *fakeOpencodeSessionServer) Pid() int                     { return 1 }
func (server *fakeOpencodeSessionServer) ClientEnv() map[string]string { return map[string]string{} }
func (server *fakeOpencodeSessionServer) Exited() <-chan struct{}      { return make(chan struct{}) }
func (server *fakeOpencodeSessionServer) OnStderr(func(string))        {}
func (server *fakeOpencodeSessionServer) Listen(ServerListener) func() { return func() {} }
func (server *fakeOpencodeSessionServer) Call(_ context.Context, method, path string, body any) (any, error) {
	server.calls = append(server.calls, fakeOpencodeSessionCall{method: method, path: path, body: body})
	if len(server.responses) == 0 {
		return nil, nil
	}
	response := server.responses[0]
	server.responses = server.responses[1:]
	if err, ok := response.(error); ok {
		return nil, err
	}
	if response == nil {
		return nil, nil
	}
	// Round-trip fake responses so their dynamic shape matches encoding/json's server responses.
	encoded, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		return nil, err
	}
	return decoded, nil
}
