package handlers_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type parityScreenHolder struct {
	data   string
	input  []string
	sizes  []map[string]int64
	onData func(string)
	onExit func(types.PtyExit)
}

func (h *parityScreenHolder) Start(context.Context, string, types.HeldStartRequest) (int64, error) {
	return 0, nil
}
func (h *parityScreenHolder) Has(types.HeldTerminal) bool { return true }
func (h *parityScreenHolder) Snapshot(types.HeldTerminal) (string, error) {
	return h.data, nil
}
func (h *parityScreenHolder) Text(types.HeldTerminal, int64) (string, error) { return h.data, nil }
func (h *parityScreenHolder) Write(_ types.HeldTerminal, data string) error {
	h.input = append(h.input, data)
	return nil
}
func (h *parityScreenHolder) Resize(_ types.HeldTerminal, cols, rows int64) error {
	h.sizes = append(h.sizes, map[string]int64{"cols": cols, "rows": rows})
	return nil
}
func (h *parityScreenHolder) Kill(string) error { return nil }
func (h *parityScreenHolder) Count() int64      { return 0 }
func (h *parityScreenHolder) Ids() []string     { return nil }
func (h *parityScreenHolder) KillAll()          {}
func (h *parityScreenHolder) Subscribe(_ types.HeldTerminal, onData func(string), onExit func(types.PtyExit)) (func(), error) {
	h.onData = onData
	h.onExit = onExit
	return func() { h.onData = nil; h.onExit = nil }, nil
}

type parityScreenConnection struct {
	key        string
	queueBytes int64
	source     types.ScreenSource
	chunks     []map[string]any
	// failed is the first chunk that would not reshape; the test fails on it.
	failed error
}

func (s *parityScreenConnection) Open(key string, source types.ScreenSource, queueBytes int64) {
	s.key, s.source, s.queueBytes = key, source, queueBytes
}
func (s *parityScreenConnection) Push(key string, chunk orchd.ScreenChunk) {
	value, err := chunkValue(chunk)
	if err != nil {
		if s.failed == nil {
			s.failed = err
		}
		return
	}
	s.chunks = append(s.chunks, map[string]any{"key": key, "chunk": value})
}

// chunkValue is chunk as the JSON object the TypeScript side recorded.
func chunkValue(chunk orchd.ScreenChunk) (map[string]any, error) {
	raw, err := json.Marshal(chunk)
	if err != nil {
		return nil, err
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return value, nil
}
func (*parityScreenConnection) Source(string) (types.ScreenSource, error) { return nil, nil }
func (*parityScreenConnection) Attached(string) bool                      { return false }
func (*parityScreenConnection) Close(string)                              {}
func (*parityScreenConnection) CloseAll()                                 {}

func parityScreenOutcome(t *testing.T) map[string]any {
	t.Helper()
	holder := &parityScreenHolder{data: "first"}
	screens := &parityScreenConnection{}
	terminal := types.LoginHeldTerminal{ID: "screen-parity"}
	if err := handlers.AttachHeld(holder, screens, terminal, handlers.XScreenSize{Cols: 80, Rows: 24}, 4096, nil, logtest.NewRecorder()); err != nil {
		t.Fatal(err)
	}
	holder.data += "second"
	holder.onData("second")
	if err := handlers.XAwaitScreen(context.Background(), screens.source.Input("keys")); err != nil {
		t.Fatal(err)
	}
	if err := handlers.XAwaitScreen(context.Background(), screens.source.Resize(90, 30)); err != nil {
		t.Fatal(err)
	}
	screens.source.Refresh()
	sizes := holder.sizes
	input := holder.input
	if holder.onExit == nil {
		t.Fatal("holder has no exit subscriber")
	}
	holder.onExit(types.PtyExit{ExitCode: 3})
	screens.source.Release()
	if screens.failed != nil {
		t.Fatal(screens.failed)
	}
	return map[string]any{
		"opened":    map[string]any{"key": screens.key, "queueBytes": screens.queueBytes},
		"sizes":     sizes,
		"input":     input,
		"snapshots": 2,
		"chunks":    screens.chunks,
	}
}

func TestScreenAttachHeldParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/server/handlers/screen.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			if call.Fn != "attachHeld" {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			parity.Same(t, call, parityScreenOutcome(t))
		})
	}
}
