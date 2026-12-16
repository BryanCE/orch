package herdr_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHerdrHudParity(t *testing.T) {
	runner := func(context.Context, run.Command) ([]byte, error) { return nil, nil }
	cli := herdr.CreateHerdrCli(context.Background(), runner, time.Now, func(types.ToolExecRecord) {})
	hud := herdr.CreateHerdrHud(cli, nil, time.Now, func(context.Context, string, json.RawMessage, int64) (string, error) { return "", nil }, func() float64 { return 0.5 }, logtest.Discard{})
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
