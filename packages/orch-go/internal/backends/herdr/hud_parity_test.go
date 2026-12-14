package herdr

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHerdrHudParity(t *testing.T) {
	hud := createHerdrHud(nil, herdrHudDeps{Now: time.Now, Request: func(context.Context, string, any, int64) (string, error) { return "", nil }})
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/hud.ts") {
		t.Run(call.Fn+"/"+string(call.Args[0]), func(t *testing.T) {
			var id *string
			if err := json.Unmarshal(call.Args[0], &id); err != nil {
				t.Fatalf("decode agent id: %v", err)
			}
			switch call.Fn {
			case "paneHandle":
				parity.Same(t, call, hud.PaneHandle(context.Background(), nil, id))
			case "hudActive":
				parity.Same(t, call, hud.HudActive(context.Background(), nil, id))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
