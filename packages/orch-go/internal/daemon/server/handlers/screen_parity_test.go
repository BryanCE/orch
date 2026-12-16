package handlers_test

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
