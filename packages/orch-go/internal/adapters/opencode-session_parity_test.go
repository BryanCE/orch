package adapters_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestOpenSessionOnParity checks session creation and reopening against TypeScript.
func TestOpenSessionOnParity(t *testing.T) {
	for index, call := range parity.Calls(t, "scripts/parity/adapters/opencode-session.ts") {
		var server *fakeOpencodeSessionServer
		var open types.SessionOpen
		var launch adapters.XsessionLaunch
		switch index {
		case 0:
			model := "vendor/model"
			thinking := types.ThinkingLevelHigh
			open = types.SessionOpenNew{Cwd: "/work"}
			launch = adapters.XsessionLaunch{Model: orchd.Some(model), Thinking: orchd.Some(thinking), Env: map[string]string{"TOKEN": "secret"}}
			server = &fakeOpencodeSessionServer{responses: []any{
				map[string]any{"data": []any{map[string]any{"providerID": "vendor", "id": "model", "variants": []any{map[string]any{"id": "high"}}}}},
				map[string]any{"data": map[string]any{"id": "session 1"}}, nil,
			}}
		case 1:
			open = types.SessionOpenExisting{Cwd: "/work", SessionId: "existing"}
			launch = adapters.XsessionLaunch{Env: map[string]string{}}
			server = &fakeOpencodeSessionServer{responses: []any{map[string]any{"data": map[string]any{"id": "existing"}}, nil}}
		case 2:
			model := "vendor/missing"
			open = types.SessionOpenNew{Cwd: "/work"}
			launch = adapters.XsessionLaunch{Model: orchd.Some(model), Env: map[string]string{}}
			server = &fakeOpencodeSessionServer{responses: []any{map[string]any{"data": []any{}}}}
		default:
			t.Fatalf("unexpected parity call %d: %q", index, call.Fn)
		}
		got, err := adapters.XopenSessionOn(context.Background(), adapters.XlendServer(server), open, launch, types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }})
		if err != nil {
			parity.Same(t, call, map[string]any{"error": err.Error(), "calls": sessionCalls(server.calls)})
			continue
		}
		parity.Same(t, call, map[string]any{"sessionId": got, "calls": sessionCalls(server.calls)})
	}
}

func sessionCalls(calls []fakeOpencodeSessionCall) []map[string]any {
	result := make([]map[string]any, 0, len(calls))
	for _, call := range calls {
		result = append(result, map[string]any{"method": call.method, "path": call.path, "body": call.body})
	}
	return result
}
