package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestIsRepeatTransitionParity(t *testing.T) {
	eventPublishMu.Lock()
	published = map[string]int64{}
	lastPublished = map[string]string{}
	eventPublishMu.Unlock()
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/events.ts") {
		switch call.Fn {
		case "isRepeatTransition":
			parity.Same(t, call, IsRepeatTransition(parity.Arg[types.NotifyEvent](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestDeliverEventPostsTheEventToAConfiguredWebhook(t *testing.T) {
	posted := make(chan string, 1)
	hook := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		posted <- string(body)
	}))
	defer hook.Close()
	event, err := orchd.NewNotifyEventTransition(orchd.NotifyEventTransition{
		Key: "claude:webhook-delivery", Ts: "2026-01-01T00:00:00.000Z", OldState: orchd.AgentStateWorking, NewState: orchd.TransitionStateDone,
	})
	if err != nil {
		t.Fatal(err)
	}
	orchDir := types.OrchDir(t.TempDir())
	deliverEvent(nil, []types.NotifyEntry{{ID: "webhook", URL: &hook.URL}}, event, &orchDir, timeoutSettings{}, nil)
	select {
	case body := <-posted:
		if !strings.Contains(body, "claude:webhook-delivery") {
			t.Fatalf("the webhook got %q", body)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the configured webhook got no event")
	}
}
